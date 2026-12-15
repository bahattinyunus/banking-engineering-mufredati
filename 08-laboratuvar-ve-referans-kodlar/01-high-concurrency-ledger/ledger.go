package ledger

import (
	"errors"
	"fmt"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

var (
	ErrAccountNotFound   = errors.New("account not found")
	ErrAccountExists     = errors.New("account already exists")
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrUnbalancedJournal = errors.New("unbalanced journal: sum of legs must be zero")
	ErrInvalidAmount     = errors.New("amount must be positive")
	ErrCurrencyMismatch  = errors.New("currency mismatch across legs or accounts")
	ErrEmptyJournal      = errors.New("journal must contain at least 2 legs")
	ErrTxNotFound        = errors.New("transaction not found")
	ErrAlreadyReversed   = errors.New("transaction already reversed")
)

type AccountType string

const (
	AccountAsset     AccountType = "ASSET"
	AccountLiability AccountType = "LIABILITY"
	AccountEquity    AccountType = "EQUITY"
	AccountRevenue   AccountType = "REVENUE"
	AccountExpense   AccountType = "EXPENSE"
)

type Direction string

const (
	Debit  Direction = "DEBIT"  // signed negative (-)
	Credit Direction = "CREDIT" // signed positive (+)
)

// Account represents a ledger account with its own fine-grained lock.
type Account struct {
	mu            sync.Mutex
	ID            string
	Type          AccountType
	Currency      string
	AllowNegative bool
	balanceMinor  int64 // Stored strictly in minor units (e.g., kuruş)
}

func (a *Account) Balance() int64 {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.balanceMinor
}

// PostingLeg is an input leg to a double-entry journal posting.
type PostingLeg struct {
	AccountID   string
	Direction   Direction
	AmountMinor int64 // Always > 0
}

// Entry is an immutable ledger line item.
type Entry struct {
	ID            int64
	TransactionID string
	AccountID     string
	Direction     Direction
	AmountMinor   int64
	SignedAmount  int64
	Currency      string
	CreatedAt     time.Time
}

// Transaction is an immutable double-entry journal header.
type Transaction struct {
	ID             string
	IdempotencyKey string
	ReferenceType  string
	ReversedTxID   string
	Description    string
	Currency       string
	Entries        []Entry
	PostedAt       time.Time
}

// Engine is a high-concurrency, deadlock-free, immutable Double-Entry Ledger.
type Engine struct {
	accountsMu sync.RWMutex
	accounts   map[string]*Account

	journalMu      sync.RWMutex
	transactions   map[string]*Transaction
	idempotencyIdx map[string]*Transaction
	reversedSet    map[string]bool
	entries        []Entry

	txSeq    atomic.Int64
	entrySeq atomic.Int64
}

func NewEngine() *Engine {
	return &Engine{
		accounts:       make(map[string]*Account),
		transactions:   make(map[string]*Transaction),
		idempotencyIdx: make(map[string]*Transaction),
		reversedSet:    make(map[string]bool),
	}
}

// CreateAccount registers a new account in the Chart of Accounts.
func (e *Engine) CreateAccount(id string, accType AccountType, currency string, allowNegative bool) error {
	e.accountsMu.Lock()
	defer e.accountsMu.Unlock()
	if _, exists := e.accounts[id]; exists {
		return ErrAccountExists
	}
	e.accounts[id] = &Account{
		ID:            id,
		Type:          accType,
		Currency:      currency,
		AllowNegative: allowNegative,
	}
	return nil
}

// Balance returns the current materialized balance in minor units.
func (e *Engine) Balance(accountID string) (int64, error) {
	e.accountsMu.RLock()
	acc, ok := e.accounts[accountID]
	e.accountsMu.RUnlock()
	if !ok {
		return 0, ErrAccountNotFound
	}
	return acc.Balance(), nil
}

// Post executes an atomic, double-entry transaction with canonical lock ordering
// (alphabetical by account ID) to guarantee zero deadlocks under heavy contention.
func (e *Engine) Post(idempotencyKey, refType, currency, description string, legs []PostingLeg) (*Transaction, error) {
	return e.postInternal(idempotencyKey, refType, "", currency, description, legs)
}

func (e *Engine) postInternal(idempotencyKey, refType, reversedTxID, currency, description string, legs []PostingLeg) (*Transaction, error) {
	if len(legs) < 2 {
		return nil, ErrEmptyJournal
	}

	// Fast-path idempotency check
	if idempotencyKey != "" {
		e.journalMu.RLock()
		if existing, ok := e.idempotencyIdx[idempotencyKey]; ok {
			e.journalMu.RUnlock()
			return existing, nil
		}
		e.journalMu.RUnlock()
	}

	// 1. Validate zero-sum mathematical invariant and aggregate net delta per account
	var totalSigned int64
	deltas := make(map[string]int64, len(legs))
	for _, leg := range legs {
		if leg.AmountMinor <= 0 {
			return nil, ErrInvalidAmount
		}
		var signed int64
		switch leg.Direction {
		case Debit:
			signed = -leg.AmountMinor
		case Credit:
			signed = leg.AmountMinor
		default:
			return nil, fmt.Errorf("invalid direction: %s", leg.Direction)
		}
		totalSigned += signed
		deltas[leg.AccountID] += signed
	}
	if totalSigned != 0 {
		return nil, fmt.Errorf("%w (net=%d)", ErrUnbalancedJournal, totalSigned)
	}

	// 2. Resolve accounts and sort IDs canonically to prevent circular-wait deadlocks
	accountIDs := make([]string, 0, len(deltas))
	for id := range deltas {
		accountIDs = append(accountIDs, id)
	}
	sort.Strings(accountIDs)

	e.accountsMu.RLock()
	lockedAccounts := make([]*Account, len(accountIDs))
	for i, id := range accountIDs {
		acc, ok := e.accounts[id]
		if !ok {
			e.accountsMu.RUnlock()
			return nil, fmt.Errorf("%w: %s", ErrAccountNotFound, id)
		}
		if acc.Currency != currency {
			e.accountsMu.RUnlock()
			return nil, fmt.Errorf("%w: account %s has %s, tx has %s", ErrCurrencyMismatch, id, acc.Currency, currency)
		}
		lockedAccounts[i] = acc
	}
	e.accountsMu.RUnlock()

	// 3. Acquire per-account locks in canonical ascending order
	for _, acc := range lockedAccounts {
		acc.mu.Lock()
	}
	defer func() {
		for i := len(lockedAccounts) - 1; i >= 0; i-- {
			lockedAccounts[i].mu.Unlock()
		}
	}()

	// Re-check idempotency & reversal status under journal lock before committing
	e.journalMu.Lock()
	defer e.journalMu.Unlock()

	if idempotencyKey != "" {
		if existing, ok := e.idempotencyIdx[idempotencyKey]; ok {
			return existing, nil
		}
	}
	if reversedTxID != "" && e.reversedSet[reversedTxID] {
		return nil, ErrAlreadyReversed
	}

	// 4. Verify non-negative balance constraints for all affected accounts
	for _, acc := range lockedAccounts {
		nextBalance := acc.balanceMinor + deltas[acc.ID]
		if !acc.AllowNegative && nextBalance < 0 {
			return nil, fmt.Errorf("%w: account=%s balance=%d delta=%d", ErrInsufficientFunds, acc.ID, acc.balanceMinor, deltas[acc.ID])
		}
	}

	// 5. Commit materialized balances and append immutable ledger entries
	now := time.Now().UTC()
	txID := fmt.Sprintf("TX-%08d", e.txSeq.Add(1))
	txEntries := make([]Entry, 0, len(legs))

	for _, leg := range legs {
		signed := leg.AmountMinor
		if leg.Direction == Debit {
			signed = -leg.AmountMinor
		}
		entry := Entry{
			ID:            e.entrySeq.Add(1),
			TransactionID: txID,
			AccountID:     leg.AccountID,
			Direction:     leg.Direction,
			AmountMinor:   leg.AmountMinor,
			SignedAmount:  signed,
			Currency:      currency,
			CreatedAt:     now,
		}
		txEntries = append(txEntries, entry)
		e.entries = append(e.entries, entry)
	}

	for _, acc := range lockedAccounts {
		acc.balanceMinor += deltas[acc.ID]
	}

	tx := &Transaction{
		ID:             txID,
		IdempotencyKey: idempotencyKey,
		ReferenceType:  refType,
		ReversedTxID:   reversedTxID,
		Description:    description,
		Currency:       currency,
		Entries:        txEntries,
		PostedAt:       now,
	}
	e.transactions[txID] = tx
	if idempotencyKey != "" {
		e.idempotencyIdx[idempotencyKey] = tx
	}
	if reversedTxID != "" {
		e.reversedSet[reversedTxID] = true
	}

	return tx, nil
}

// Reverse creates an immutable compensating transaction that flips every leg of the original transaction.
func (e *Engine) Reverse(origTxID, idempotencyKey, reason string) (*Transaction, error) {
	e.journalMu.RLock()
	orig, ok := e.transactions[origTxID]
	alreadyRev := e.reversedSet[origTxID]
	e.journalMu.RUnlock()

	if !ok {
		return nil, ErrTxNotFound
	}
	if alreadyRev {
		return nil, ErrAlreadyReversed
	}

	revLegs := make([]PostingLeg, len(orig.Entries))
	for i, entry := range orig.Entries {
		dir := Credit
		if entry.Direction == Credit {
			dir = Debit
		}
		revLegs[i] = PostingLeg{
			AccountID:   entry.AccountID,
			Direction:   dir,
			AmountMinor: entry.AmountMinor,
		}
	}

	return e.postInternal(idempotencyKey, "REVERSAL", origTxID, orig.Currency, reason, revLegs)
}

// VerifyInvariants proves:
// 1. Sum of all signed entries across the entire ledger per currency is strictly 0.
// 2. Every account's materialized balance equals the exact sum of its immutable entries.
func (e *Engine) VerifyInvariants() error {
	e.accountsMu.RLock()
	defer e.accountsMu.RUnlock()
	e.journalMu.RLock()
	defer e.journalMu.RUnlock()

	currencyTotals := make(map[string]int64)
	computedBalances := make(map[string]int64)

	for _, entry := range e.entries {
		currencyTotals[entry.Currency] += entry.SignedAmount
		computedBalances[entry.AccountID] += entry.SignedAmount
	}

	for ccy, sum := range currencyTotals {
		if sum != 0 {
			return fmt.Errorf("global zero-sum violation for %s: sum=%d", ccy, sum)
		}
	}

	for id, acc := range e.accounts {
		mat := acc.Balance()
		comp := computedBalances[id]
		if mat != comp {
			return fmt.Errorf("balance drift on %s: materialized=%d computed=%d", id, mat, comp)
		}
	}
	return nil
}
