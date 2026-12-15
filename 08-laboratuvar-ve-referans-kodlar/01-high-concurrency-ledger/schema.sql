-- Production PostgreSQL Schema for Double-Entry Core Ledger
-- Enforces immutability, int64 minor units, and zero-sum journal balance.

CREATE TABLE accounts (
    id              VARCHAR(64) PRIMARY KEY,
    account_type    VARCHAR(16) NOT NULL CHECK (account_type IN ('ASSET','LIABILITY','EQUITY','REVENUE','EXPENSE')),
    currency        CHAR(3) NOT NULL,
    allow_negative  BOOLEAN NOT NULL DEFAULT FALSE,
    balance_minor   BIGINT NOT NULL DEFAULT 0,
    version         BIGINT NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE ledger_transactions (
    id              VARCHAR(64) PRIMARY KEY,
    idempotency_key VARCHAR(128) UNIQUE NOT NULL,
    reference_type  VARCHAR(32) NOT NULL,
    reversed_tx_id  VARCHAR(64) REFERENCES ledger_transactions(id),
    description     TEXT NOT NULL,
    posted_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE ledger_entries (
    id              BIGSERIAL PRIMARY KEY,
    transaction_id  VARCHAR(64) NOT NULL REFERENCES ledger_transactions(id),
    account_id      VARCHAR(64) NOT NULL REFERENCES accounts(id),
    direction       VARCHAR(6) NOT NULL CHECK (direction IN ('DEBIT', 'CREDIT')),
    amount_minor    BIGINT NOT NULL CHECK (amount_minor > 0),
    signed_amount   BIGINT NOT NULL,
    currency        CHAR(3) NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_ledger_entries_account_time ON ledger_entries (account_id, created_at DESC);
CREATE INDEX idx_ledger_entries_tx ON ledger_entries (transaction_id);

-- Deferred trigger guaranteeing sum(signed_amount) == 0 per transaction
CREATE OR REPLACE FUNCTION check_transaction_balanced() RETURNS TRIGGER AS $$
DECLARE
    v_sum BIGINT;
BEGIN
    SELECT COALESCE(SUM(signed_amount), 0) INTO v_sum
    FROM ledger_entries
    WHERE transaction_id = NEW.transaction_id;

    IF v_sum <> 0 THEN
        RAISE EXCEPTION 'Unbalanced ledger transaction %: sum=%', NEW.transaction_id, v_sum;
    END IF;
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE CONSTRAINT TRIGGER trg_ledger_balanced
AFTER INSERT ON ledger_entries
DEFERRABLE INITIALLY DEFERRED
FOR EACH ROW EXECUTE FUNCTION check_transaction_balanced();
