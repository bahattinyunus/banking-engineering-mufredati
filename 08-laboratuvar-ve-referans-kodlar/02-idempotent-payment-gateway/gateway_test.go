package gateway

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestIdempotentRetriesZeroDoubleCharge(t *testing.T) {
	gw := NewGateway(map[string]int64{"ACC_1": 100_000}) // 1,000.00 TRY

	req := PaymentRequest{
		FromAccount: "ACC_1",
		ToIBAN:      "TR330006100519786457841326",
		AmountMinor: 25_000, // 250.00 TRY
		Currency:    "TRY",
	}
	const key = "idem-9f8e7d6c-5b4a"

	// Fire 50 concurrent identical requests simulating aggressive network retries
	const concurrency = 50
	var wg sync.WaitGroup
	wg.Add(concurrency)
	start := make(chan struct{})

	paymentIDs := make(chan string, concurrency)
	for i := 0; i < concurrency; i++ {
		go func() {
			defer wg.Done()
			<-start
			resp, status, err := gw.ProcessPayment(key, req)
			if status == http.StatusOK && err == nil {
				paymentIDs <- resp.PaymentID
			} else if !errors.Is(err, ErrRequestInProgress) {
				t.Errorf("unexpected error: status=%d err=%v", status, err)
			}
		}()
	}
	close(start)
	wg.Wait()
	close(paymentIDs)

	// One final sequential retry must always succeed and return the exact same PaymentID
	finalResp, status, err := gw.ProcessPayment(key, req)
	if err != nil || status != http.StatusOK {
		t.Fatalf("final retry failed: status=%d err=%v", status, err)
	}

	for pid := range paymentIDs {
		if pid != finalResp.PaymentID {
			t.Fatalf("double charge detected! got different payment IDs: %s vs %s", pid, finalResp.PaymentID)
		}
	}

	// Balance must be debited EXACTLY ONCE: 100,000 - 25,000 = 75,000
	if got := gw.Balance("ACC_1"); got != 75_000 {
		t.Fatalf("expected balance 75000 (single debit), got %d", got)
	}
}

func TestIdempotencyKeyPayloadMismatchHTTP(t *testing.T) {
	gw := NewGateway(map[string]int64{"ACC_1": 100_000})

	send := func(key string, payload PaymentRequest) *httptest.ResponseRecorder {
		body, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/v1/payments", bytes.NewReader(body))
		req.Header.Set("Idempotency-Key", key)
		rec := httptest.NewRecorder()
		gw.ServeHTTP(rec, req)
		return rec
	}

	r1 := send("idem-mismatch-1", PaymentRequest{
		FromAccount: "ACC_1", ToIBAN: "TR11", AmountMinor: 10_000, Currency: "TRY",
	})
	if r1.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", r1.Code)
	}

	// Same key, tampered amount -> MUST return 422 Unprocessable Entity
	r2 := send("idem-mismatch-1", PaymentRequest{
		FromAccount: "ACC_1", ToIBAN: "TR11", AmountMinor: 90_000, Currency: "TRY",
	})
	if r2.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 on payload mismatch, got %d", r2.Code)
	}
}

// flakyBroker fails the first N calls, then succeeds and tracks deduplicated consumption.
type flakyBroker struct {
	failRemaining int
	delivered     []OutboxEvent
}

func (f *flakyBroker) Publish(ev OutboxEvent) error {
	if f.failRemaining > 0 {
		f.failRemaining--
		return errors.New("simulated kafka broker timeout")
	}
	f.delivered = append(f.delivered, ev)
	return nil
}

func TestTransactionalOutboxUnderFlakyNetwork(t *testing.T) {
	gw := NewGateway(map[string]int64{"ACC_1": 50_000})
	_, status, err := gw.ProcessPayment("idem-outbox-1", PaymentRequest{
		FromAccount: "ACC_1", ToIBAN: "TR99", AmountMinor: 15_000, Currency: "TRY",
	})
	if err != nil || status != http.StatusOK {
		t.Fatalf("payment failed: %d %v", status, err)
	}

	broker := &flakyBroker{failRemaining: 2}

	// Attempt 1 & 2: broker is down -> outbox preserves the event safely
	if pub, fail := gw.RelayOutbox(broker); pub != 0 || fail != 1 {
		t.Fatalf("attempt 1 expected (0,1), got (%d,%d)", pub, fail)
	}
	if pub, fail := gw.RelayOutbox(broker); pub != 0 || fail != 1 {
		t.Fatalf("attempt 2 expected (0,1), got (%d,%d)", pub, fail)
	}

	// Attempt 3: broker recovers -> event delivered!
	if pub, fail := gw.RelayOutbox(broker); pub != 1 || fail != 0 {
		t.Fatalf("attempt 3 expected (1,0), got (%d,%d)", pub, fail)
	}

	// Attempt 4: nothing left pending
	if pub, fail := gw.RelayOutbox(broker); pub != 0 || fail != 0 {
		t.Fatalf("attempt 4 expected (0,0), got (%d,%d)", pub, fail)
	}

	if len(broker.delivered) != 1 || broker.delivered[0].EventType != "PaymentCompleted" {
		t.Fatalf("unexpected delivered events: %+v", broker.delivered)
	}
}
