package gateway

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

var (
	ErrMissingIdempotencyKey      = errors.New("missing Idempotency-Key header")
	ErrIdempotencyPayloadMismatch = errors.New("idempotency key reused with different request payload")
	ErrRequestInProgress          = errors.New("request with this idempotency key is currently in progress")
	ErrInsufficientBalance        = errors.New("insufficient balance")
)

type IdempotencyState string

const (
	StateInProgress IdempotencyState = "IN_PROGRESS"
	StateCompleted  IdempotencyState = "COMPLETED"
	StateFailed     IdempotencyState = "FAILED"
)

type PaymentRequest struct {
	FromAccount string `json:"from_account"`
	ToIBAN      string `json:"to_iban"`
	AmountMinor int64  `json:"amount_minor"`
	Currency    string `json:"currency"`
}

func (r PaymentRequest) Hash() string {
	raw, _ := json.Marshal(r)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

type PaymentResponse struct {
	PaymentID   string    `json:"payment_id"`
	Status      string    `json:"status"`
	AmountMinor int64     `json:"amount_minor"`
	Currency    string    `json:"currency"`
	CreatedAt   time.Time `json:"created_at"`
}

type IdempotencyRecord struct {
	Key         string
	RequestHash string
	State       IdempotencyState
	HTTPStatus  int
	Response    *PaymentResponse
	ErrorMsg    string
	LockedUntil time.Time
}

type OutboxEvent struct {
	ID          string
	EventType   string
	AggregateID string
	Payload     []byte
	Published   bool
	Attempts    int
	CreatedAt   time.Time
}

// Broker simulates an external event bus (e.g., Kafka) that may fail transiently.
type Broker interface {
	Publish(event OutboxEvent) error
}

// Gateway combines Idempotency enforcement, balance debit, and Transactional Outbox.
type Gateway struct {
	mu           sync.Mutex
	balances     map[string]int64
	idempotency  map[string]*IdempotencyRecord
	outbox       []*OutboxEvent
	paymentSeq   atomic.Int64
	eventSeq     atomic.Int64
	leaseTimeout time.Duration
}

func NewGateway(initialBalances map[string]int64) *Gateway {
	b := make(map[string]int64, len(initialBalances))
	for k, v := range initialBalances {
		b[k] = v
	}
	return &Gateway{
		balances:     b,
		idempotency:  make(map[string]*IdempotencyRecord),
		leaseTimeout: 30 * time.Second,
	}
}

func (g *Gateway) Balance(account string) int64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.balances[account]
}

// ProcessPayment executes a payment with strict Idempotency and atomic Outbox insertion.
func (g *Gateway) ProcessPayment(idempotencyKey string, req PaymentRequest) (*PaymentResponse, int, error) {
	if idempotencyKey == "" {
		return nil, http.StatusBadRequest, ErrMissingIdempotencyKey
	}
	if req.AmountMinor <= 0 {
		return nil, http.StatusBadRequest, errors.New("amount_minor must be positive")
	}

	reqHash := req.Hash()
	now := time.Now().UTC()

	// Phase 1: Acquire or inspect Idempotency lock (simulating PostgreSQL UNIQUE constraint)
	g.mu.Lock()
	if rec, exists := g.idempotency[idempotencyKey]; exists {
		if rec.RequestHash != reqHash {
			g.mu.Unlock()
			return nil, http.StatusUnprocessableEntity, ErrIdempotencyPayloadMismatch
		}
		switch rec.State {
		case StateCompleted:
			respCopy := *rec.Response
			status := rec.HTTPStatus
			g.mu.Unlock()
			return &respCopy, status, nil
		case StateFailed:
			status := rec.HTTPStatus
			errMsg := rec.ErrorMsg
			g.mu.Unlock()
			return nil, status, errors.New(errMsg)
		case StateInProgress:
			if now.Before(rec.LockedUntil) {
				g.mu.Unlock()
				return nil, http.StatusConflict, ErrRequestInProgress
			}
			// Lease expired (previous worker crashed); take over the lock
			rec.LockedUntil = now.Add(g.leaseTimeout)
		}
	} else {
		g.idempotency[idempotencyKey] = &IdempotencyRecord{
			Key:         idempotencyKey,
			RequestHash: reqHash,
			State:       StateInProgress,
			LockedUntil: now.Add(g.leaseTimeout),
		}
	}
	g.mu.Unlock()

	// Phase 2: Atomic commit of debit + outbox event + idempotency completion
	g.mu.Lock()
	defer g.mu.Unlock()

	rec := g.idempotency[idempotencyKey]
	bal := g.balances[req.FromAccount]
	if bal < req.AmountMinor {
		rec.State = StateFailed
		rec.HTTPStatus = http.StatusPaymentRequired
		rec.ErrorMsg = ErrInsufficientBalance.Error()
		return nil, http.StatusPaymentRequired, ErrInsufficientBalance
	}

	// Debit balance
	g.balances[req.FromAccount] = bal - req.AmountMinor

	// Build response
	payID := fmt.Sprintf("PAY-%08d", g.paymentSeq.Add(1))
	resp := &PaymentResponse{
		PaymentID:   payID,
		Status:      "COMPLETED",
		AmountMinor: req.AmountMinor,
		Currency:    req.Currency,
		CreatedAt:   time.Now().UTC(),
	}

	// Append Transactional Outbox event inside the SAME atomic critical section
	payload, _ := json.Marshal(resp)
	g.outbox = append(g.outbox, &OutboxEvent{
		ID:          fmt.Sprintf("EVT-%08d", g.eventSeq.Add(1)),
		EventType:   "PaymentCompleted",
		AggregateID: payID,
		Payload:     payload,
		Published:   false,
		CreatedAt:   resp.CreatedAt,
	})

	// Mark idempotency record COMPLETED
	rec.State = StateCompleted
	rec.HTTPStatus = http.StatusOK
	rec.Response = resp

	respCopy := *resp
	return &respCopy, http.StatusOK, nil
}

// RelayOutbox publishes pending outbox events to the broker (at-least-once delivery).
func (g *Gateway) RelayOutbox(broker Broker) (published int, failed int) {
	g.mu.Lock()
	pending := make([]*OutboxEvent, 0)
	for _, ev := range g.outbox {
		if !ev.Published {
			pending = append(pending, ev)
		}
	}
	g.mu.Unlock()

	for _, ev := range pending {
		g.mu.Lock()
		ev.Attempts++
		evCopy := *ev
		g.mu.Unlock()

		if err := broker.Publish(evCopy); err != nil {
			failed++
			continue
		}

		g.mu.Lock()
		ev.Published = true
		g.mu.Unlock()
		published++
	}
	return published, failed
}

// ServeHTTP exposes POST /v1/payments with Idempotency-Key header support.
func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req PaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	key := r.Header.Get("Idempotency-Key")
	resp, status, err := g.ProcessPayment(key, req)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err != nil {
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	_ = json.NewEncoder(w).Encode(resp)
}
