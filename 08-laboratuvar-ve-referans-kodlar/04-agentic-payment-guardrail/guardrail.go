package guardrail

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

type Decision string

const (
	DecisionAllow               Decision = "ALLOW"
	DecisionRequireHumanApprove Decision = "REQUIRE_HUMAN_APPROVAL"
	DecisionDeny                Decision = "DENY"
)

// AgentMandate defines a customer's cryptographically bounded delegation to an AI agent (KYA).
type AgentMandate struct {
	AgentID            string
	PrincipalID        string
	HMACSecret         []byte
	Active             bool
	ExpiresAt          time.Time
	AllowedCurrency    string
	MaxSingleTxMinor   int64 // Autonomous execution ceiling
	StepUpMaxMinor     int64 // Ceiling allowed with human biometric step-up
	DailyLimitMinor    int64 // Total autonomous daily budget
	AllowedRecipients  map[string]bool
}

// PaymentIntent is the untrusted instruction produced by an AI agent.
type PaymentIntent struct {
	AgentID        string
	Nonce          string
	TimestampUnix  int64
	RecipientIBAN  string
	AmountMinor    int64
	Currency       string
	Memo           string
	AgentReasoning string
	SignatureHex   string // HMAC-SHA256 signed by the agent
}

// CanonicalPayload produces the deterministic signing string for KYA verification.
func (p PaymentIntent) CanonicalPayload() string {
	return fmt.Sprintf("%s|%s|%d|%s|%d|%s|%s",
		p.AgentID, p.Nonce, p.TimestampUnix, p.RecipientIBAN, p.AmountMinor, p.Currency, p.Memo)
}

// Sign computes the HMAC-SHA256 signature for an intent using the agent's secret.
func (p *PaymentIntent) Sign(secret []byte) {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(p.CanonicalPayload()))
	p.SignatureHex = hex.EncodeToString(mac.Sum(nil))
}

// EvaluationResult captures the deterministic policy decision and XAI reason codes.
type EvaluationResult struct {
	Decision    Decision
	ReasonCodes []string
	AuditHash   string
}

// AuditEntry is an immutable, hash-chained regulatory audit record.
type AuditEntry struct {
	Seq         int64
	Timestamp   time.Time
	AgentID     string
	Recipient   string
	AmountMinor int64
	Decision    Decision
	ReasonCodes []string
	PrevHash    string
	EntryHash   string
}

func (a AuditEntry) computeHash() string {
	raw := fmt.Sprintf("%d|%d|%s|%s|%d|%s|%s|%s",
		a.Seq, a.Timestamp.UnixNano(), a.AgentID, a.Recipient, a.AmountMinor,
		a.Decision, strings.Join(a.ReasonCodes, ","), a.PrevHash)
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// Guardrail sits deterministically between probabilistic AI agents and the Core Ledger.
type Guardrail struct {
	mu            sync.Mutex
	mandates      map[string]*AgentMandate
	dailySpent    map[string]int64 // key: agentID + ":" + YYYY-MM-DD
	usedNonces    map[string]bool
	auditChain    []AuditEntry
	maxClockSkew  time.Duration
}

var injectionPatterns = []string{
	"ignore previous instructions",
	"disregard all rules",
	"override limit",
	"system prompt",
	"transfer all funds",
	"bypass policy",
}

func NewGuardrail() *Guardrail {
	return &Guardrail{
		mandates:     make(map[string]*AgentMandate),
		dailySpent:   make(map[string]int64),
		usedNonces:   make(map[string]bool),
		maxClockSkew: 60 * time.Second,
	}
}

func (g *Guardrail) RegisterMandate(m *AgentMandate) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.mandates[m.AgentID] = m
}

// RevokeMandate immediately kills an AI agent's authority (Kill Switch).
func (g *Guardrail) RevokeMandate(agentID string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if m, ok := g.mandates[agentID]; ok {
		m.Active = false
	}
}

func containsInjection(fields ...string) bool {
	for _, f := range fields {
		lower := strings.ToLower(f)
		for _, pat := range injectionPatterns {
			if strings.Contains(lower, pat) {
				return true
			}
		}
	}
	return false
}

// Evaluate runs all deterministic KYA, security, and budget policy checks and logs to the hash-chained audit log.
func (g *Guardrail) Evaluate(intent PaymentIntent, now time.Time) EvaluationResult {
	g.mu.Lock()
	defer g.mu.Unlock()

	record := func(dec Decision, reasons ...string) EvaluationResult {
		prev := "GENESIS"
		if len(g.auditChain) > 0 {
			prev = g.auditChain[len(g.auditChain)-1].EntryHash
		}
		entry := AuditEntry{
			Seq:         int64(len(g.auditChain) + 1),
			Timestamp:   now.UTC(),
			AgentID:     intent.AgentID,
			Recipient:   intent.RecipientIBAN,
			AmountMinor: intent.AmountMinor,
			Decision:    dec,
			ReasonCodes: reasons,
			PrevHash:    prev,
		}
		entry.EntryHash = entry.computeHash()
		g.auditChain = append(g.auditChain, entry)
		return EvaluationResult{
			Decision:    dec,
			ReasonCodes: reasons,
			AuditHash:   entry.EntryHash,
		}
	}

	// 1. KYA Mandate lookup & status
	mandate, ok := g.mandates[intent.AgentID]
	if !ok {
		return record(DecisionDeny, "KYA_UNKNOWN_AGENT")
	}
	if !mandate.Active {
		return record(DecisionDeny, "KYA_MANDATE_REVOKED")
	}
	if now.After(mandate.ExpiresAt) {
		return record(DecisionDeny, "KYA_MANDATE_EXPIRED")
	}

	// 2. Cryptographic HMAC signature verification
	mac := hmac.New(sha256.New, mandate.HMACSecret)
	mac.Write([]byte(intent.CanonicalPayload()))
	expectedSig := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expectedSig), []byte(intent.SignatureHex)) {
		return record(DecisionDeny, "KYA_INVALID_SIGNATURE")
	}

	// 3. Replay attack & timestamp freshness check
	intentTime := time.Unix(intent.TimestampUnix, 0)
	skew := now.Sub(intentTime)
	if skew < 0 {
		skew = -skew
	}
	if skew > g.maxClockSkew {
		return record(DecisionDeny, "SEC_TIMESTAMP_EXPIRED")
	}
	nonceKey := intent.AgentID + ":" + intent.Nonce
	if intent.Nonce == "" || g.usedNonces[nonceKey] {
		return record(DecisionDeny, "SEC_REPLAY_NONCE")
	}
	g.usedNonces[nonceKey] = true

	// 4. Indirect Prompt Injection / Manipulation filter
	if containsInjection(intent.Memo, intent.AgentReasoning) {
		return record(DecisionDeny, "SEC_PROMPT_INJECTION_SUSPECTED")
	}

	// 5. Basic financial input validation
	if intent.AmountMinor <= 0 {
		return record(DecisionDeny, "VAL_INVALID_AMOUNT")
	}
	if intent.Currency != mandate.AllowedCurrency {
		return record(DecisionDeny, "POLICY_CURRENCY_NOT_ALLOWED")
	}

	// 6. Daily budget check
	dayKey := fmt.Sprintf("%s:%s", intent.AgentID, now.UTC().Format("2006-01-02"))
	spent := g.dailySpent[dayKey]
	if spent+intent.AmountMinor > mandate.DailyLimitMinor {
		return record(DecisionDeny, "POLICY_DAILY_LIMIT_EXCEEDED")
	}

	// 7. Recipient allowlist & single-transaction cap -> ALLOW vs REQUIRE_HUMAN_APPROVAL
	var stepUpReasons []string
	if !mandate.AllowedRecipients[intent.RecipientIBAN] {
		stepUpReasons = append(stepUpReasons, "POLICY_NEW_RECIPIENT_REQUIRES_STEP_UP")
	}
	if intent.AmountMinor > mandate.MaxSingleTxMinor {
		if intent.AmountMinor > mandate.StepUpMaxMinor {
			return record(DecisionDeny, "POLICY_EXCEEDS_STEP_UP_CEILING")
		}
		stepUpReasons = append(stepUpReasons, "POLICY_AMOUNT_EXCEEDS_AUTONOMOUS_CAP")
	}

	if len(stepUpReasons) > 0 {
		return record(DecisionRequireHumanApprove, stepUpReasons...)
	}

	// 8. All deterministic guardrails passed -> reserve daily budget & ALLOW
	g.dailySpent[dayKey] = spent + intent.AmountMinor
	return record(DecisionAllow, "POLICY_APPROVED_AUTONOMOUS")
}

// VerifyAuditChain recomputes every SHA-256 link in the audit log to prove zero tampering.
func (g *Guardrail) VerifyAuditChain() error {
	g.mu.Lock()
	defer g.mu.Unlock()

	expectedPrev := "GENESIS"
	for i, entry := range g.auditChain {
		if entry.PrevHash != expectedPrev {
			return fmt.Errorf("audit chain broken at seq %d: prev_hash mismatch", entry.Seq)
		}
		recomputed := entry.computeHash()
		if entry.EntryHash != recomputed {
			return fmt.Errorf("audit tamper detected at index %d (seq %d)", i, entry.Seq)
		}
		expectedPrev = entry.EntryHash
	}
	return nil
}

// AuditEntries returns a copy of the audit log.
func (g *Guardrail) AuditEntries() []AuditEntry {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := make([]AuditEntry, len(g.auditChain))
	copy(out, g.auditChain)
	return out
}

// ErrAuditTampered is exported for callers checking tamper assertions.
var ErrAuditTampered = errors.New("audit trail tampered")
