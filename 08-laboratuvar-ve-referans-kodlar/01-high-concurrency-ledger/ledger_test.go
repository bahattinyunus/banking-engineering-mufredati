package ledger

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
)

func TestConcurrentWithdrawals5000(t *testing.T) {
	eng := NewEngine()
	// Bank cash pool (allows negative as funding source) & Customer account (never negative!)
	_ = eng.CreateAccount("GL_CASH_POOL", AccountAsset, "TRY", true)
	_ = eng.CreateAccount("ACC_CUSTOMER_1", AccountLiability, "TRY", false)
	_ = eng.CreateAccount("GL_MERCHANT_POOL", AccountLiability, "TRY", true)

	// Fund customer with 10,000.00 TRY (1,000,000 kuruş)
	_, err := eng.Post("fund-1", "DEPOSIT", "TRY", "Initial funding", []PostingLeg{
		{AccountID: "GL_CASH_POOL", Direction: Debit, AmountMinor: 1_000_000},
		{AccountID: "ACC_CUSTOMER_1", Direction: Credit, AmountMinor: 1_000_000},
	})
	if err != nil {
		t.Fatalf("initial funding failed: %v", err)
	}

	// Launch 5,000 concurrent goroutines each trying to withdraw 100.00 TRY (10,000 kuruş)
	const workers = 5000
	const withdrawAmount = int64(10_000)

	var succeeded atomic.Int64
	var insufficient atomic.Int64
	var otherErrors atomic.Int64

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)

	for i := 0; i < workers; i++ {
		i := i
		go func() {
			defer wg.Done()
			<-start
			_, err := eng.Post(
				fmt.Sprintf("wd-%d", i),
				"WITHDRAWAL",
				"TRY",
				"Concurrent stress withdrawal",
				[]PostingLeg{
					{AccountID: "ACC_CUSTOMER_1", Direction: Debit, AmountMinor: withdrawAmount},
					{AccountID: "GL_MERCHANT_POOL", Direction: Credit, AmountMinor: withdrawAmount},
				},
			)
			if err == nil {
				succeeded.Add(1)
			} else if errors.Is(err, ErrInsufficientFunds) {
				insufficient.Add(1)
			} else {
				otherErrors.Add(1)
			}
		}()
	}

	close(start) // Unleash all 5,000 goroutines simultaneously
	wg.Wait()

	if otherErrors.Load() != 0 {
		t.Fatalf("unexpected errors: %d", otherErrors.Load())
	}
	if succeeded.Load() != 100 {
		t.Fatalf("expected exactly 100 successful withdrawals, got %d", succeeded.Load())
	}
	if insufficient.Load() != 4900 {
		t.Fatalf("expected 4900 insufficient funds rejections, got %d", insufficient.Load())
	}

	bal, _ := eng.Balance("ACC_CUSTOMER_1")
	if bal != 0 {
		t.Fatalf("expected final customer balance 0, got %d", bal)
	}
	merchantBal, _ := eng.Balance("GL_MERCHANT_POOL")
	if merchantBal != 1_000_000 {
		t.Fatalf("expected merchant pool balance 1000000, got %d", merchantBal)
	}
	if err := eng.VerifyInvariants(); err != nil {
		t.Fatalf("ledger invariant violated: %v", err)
	}
}

func TestBidirectionalDeadlockFree(t *testing.T) {
	eng := NewEngine()
	_ = eng.CreateAccount("GL_CASH", AccountAsset, "TRY", true)
	_ = eng.CreateAccount("ACC_A", AccountLiability, "TRY", false)
	_ = eng.CreateAccount("ACC_B", AccountLiability, "TRY", false)

	_, _ = eng.Post("init-a", "DEPOSIT", "TRY", "Fund A", []PostingLeg{
		{AccountID: "GL_CASH", Direction: Debit, AmountMinor: 10_000_000},
		{AccountID: "ACC_A", Direction: Credit, AmountMinor: 10_000_000},
	})
	_, _ = eng.Post("init-b", "DEPOSIT", "TRY", "Fund B", []PostingLeg{
		{AccountID: "GL_CASH", Direction: Debit, AmountMinor: 10_000_000},
		{AccountID: "ACC_B", Direction: Credit, AmountMinor: 10_000_000},
	})

	// 1,000 goroutines A -> B and 1,000 goroutines B -> A at the exact same instant
	const perSide = 1000
	var wg sync.WaitGroup
	wg.Add(perSide * 2)
	start := make(chan struct{})

	for i := 0; i < perSide; i++ {
		i := i
		go func() {
			defer wg.Done()
			<-start
			_, err := eng.Post(fmt.Sprintf("ab-%d", i), "TRANSFER", "TRY", "A to B", []PostingLeg{
				{AccountID: "ACC_A", Direction: Debit, AmountMinor: 100},
				{AccountID: "ACC_B", Direction: Credit, AmountMinor: 100},
			})
			if err != nil {
				t.Errorf("A->B failed: %v", err)
			}
		}()
		go func() {
			defer wg.Done()
			<-start
			_, err := eng.Post(fmt.Sprintf("ba-%d", i), "TRANSFER", "TRY", "B to A", []PostingLeg{
				{AccountID: "ACC_B", Direction: Debit, AmountMinor: 100},
				{AccountID: "ACC_A", Direction: Credit, AmountMinor: 100},
			})
			if err != nil {
				t.Errorf("B->A failed: %v", err)
			}
		}()
	}

	close(start)
	wg.Wait()

	balA, _ := eng.Balance("ACC_A")
	balB, _ := eng.Balance("ACC_B")
	if balA != 10_000_000 || balB != 10_000_000 {
		t.Fatalf("conservation of money failed: A=%d B=%d", balA, balB)
	}
	if err := eng.VerifyInvariants(); err != nil {
		t.Fatalf("invariant check failed: %v", err)
	}
}

func TestMultiLegFeeAndImmutableReversal(t *testing.T) {
	eng := NewEngine()
	_ = eng.CreateAccount("GL_CASH", AccountAsset, "TRY", true)
	_ = eng.CreateAccount("ACC_ALI", AccountLiability, "TRY", false)
	_ = eng.CreateAccount("ACC_AYSE", AccountLiability, "TRY", false)
	_ = eng.CreateAccount("GL_FAST_FEE", AccountRevenue, "TRY", false)

	_, _ = eng.Post("seed", "DEPOSIT", "TRY", "Seed Ali", []PostingLeg{
		{AccountID: "GL_CASH", Direction: Debit, AmountMinor: 500_000},
		{AccountID: "ACC_ALI", Direction: Credit, AmountMinor: 500_000},
	})

	// Ali sends 1,000.00 TRY + 4.50 TRY FAST fee
	tx, err := eng.Post("fast-1", "FAST_TRANSFER", "TRY", "FAST with fee", []PostingLeg{
		{AccountID: "ACC_ALI", Direction: Debit, AmountMinor: 100_450},
		{AccountID: "ACC_AYSE", Direction: Credit, AmountMinor: 100_000},
		{AccountID: "GL_FAST_FEE", Direction: Credit, AmountMinor: 450},
	})
	if err != nil {
		t.Fatalf("multi-leg post failed: %v", err)
	}

	// Idempotent replay must return the exact same TX without double-charging
	txReplay, err := eng.Post("fast-1", "FAST_TRANSFER", "TRY", "FAST with fee", []PostingLeg{
		{AccountID: "ACC_ALI", Direction: Debit, AmountMinor: 100_450},
		{AccountID: "ACC_AYSE", Direction: Credit, AmountMinor: 100_000},
		{AccountID: "GL_FAST_FEE", Direction: Credit, AmountMinor: 450},
	})
	if err != nil || txReplay.ID != tx.ID {
		t.Fatalf("idempotency failed: got %v, err=%v", txReplay, err)
	}

	// Reverse the transaction (immutable compensating journal)
	revTx, err := eng.Reverse(tx.ID, "rev-fast-1", "Customer dispute reversal")
	if err != nil {
		t.Fatalf("reversal failed: %v", err)
	}
	if revTx.ReversedTxID != tx.ID {
		t.Fatalf("expected reversed_tx_id=%s, got %s", tx.ID, revTx.ReversedTxID)
	}

	// Second reversal must be rejected
	if _, err := eng.Reverse(tx.ID, "rev-fast-2", "Duplicate reversal"); !errors.Is(err, ErrAlreadyReversed) {
		t.Fatalf("expected ErrAlreadyReversed, got %v", err)
	}

	aliBal, _ := eng.Balance("ACC_ALI")
	ayseBal, _ := eng.Balance("ACC_AYSE")
	feeBal, _ := eng.Balance("GL_FAST_FEE")
	if aliBal != 500_000 || ayseBal != 0 || feeBal != 0 {
		t.Fatalf("balances not restored after reversal: ali=%d ayse=%d fee=%d", aliBal, ayseBal, feeBal)
	}
	if err := eng.VerifyInvariants(); err != nil {
		t.Fatalf("invariant check failed: %v", err)
	}
}
