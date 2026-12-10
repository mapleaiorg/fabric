// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package stateintel

import (
	"errors"
	"fmt"
	"time"
)

// Verdict is the outcome of evaluating an intent.
type Verdict string

const (
	// VerdictAllow means the intent is authorized, its preconditions hold and
	// its residual risk is below the review threshold.
	VerdictAllow Verdict = "ALLOW"
	// VerdictDeny means the intent must not be applied. At least one fatal
	// finding was recorded, or the policy's deny risk threshold was reached.
	VerdictDeny Verdict = "DENY"
	// VerdictReview means the intent is structurally sound and authorized but
	// carries enough residual risk to require explicit human or workflow
	// review before it is applied.
	VerdictReview Verdict = "REVIEW"
)

// IsValid reports whether v is one of the three defined verdicts.
func (v Verdict) IsValid() bool {
	switch v {
	case VerdictAllow, VerdictDeny, VerdictReview:
		return true
	}
	return false
}

// String returns the verdict name, for example "ALLOW".
func (v Verdict) String() string { return string(v) }

// ExitCode maps the verdict onto the process exit-status convention used by
// the maple CLI: 0 for ALLOW, 1 for DENY, and 2 for REVIEW. Unknown verdicts
// map to 2 so that a malformed decision can never look like a success.
func (v Verdict) ExitCode() int {
	switch v {
	case VerdictAllow:
		return 0
	case VerdictDeny:
		return 1
	default:
		return 2
	}
}

// Severity classifies a Reason and, transitively, the importance of the
// finding it records.
type Severity string

const (
	// SeverityInfo records a check that passed or contextual information.
	SeverityInfo Severity = "INFO"
	// SeverityWarning records a finding that does not, by itself, change the
	// verdict but contributes to the risk score.
	SeverityWarning Severity = "WARNING"
	// SeverityFatal records a finding that forces a DENY verdict.
	SeverityFatal Severity = "FATAL"
)

// String returns the severity name, for example "FATAL".
func (s Severity) String() string { return string(s) }

// ReasonCode is a stable, machine-readable identifier for a decision finding.
// Codes are part of the public API: they may be asserted by tests and matched
// by external audit tooling, so they are never renamed without a version bump.
type ReasonCode = string

// Reason codes emitted by the evaluator.
const (
	// CodeAuthoritySatisfied reports that every declared authority requirement
	// was met by the supplied signer evidence.
	CodeAuthoritySatisfied ReasonCode = "authority.satisfied"
	// CodeAuthorityNoneDeclared reports that the intent declares no authority
	// requirements at all. Fatal by default; a warning when the policy allows
	// unauthorised intents.
	CodeAuthorityNoneDeclared ReasonCode = "authority.none_declared"
	// CodeAuthorityMSPMissing reports that a required MSP ID is not represented
	// among the signers.
	CodeAuthorityMSPMissing ReasonCode = "authority.msp_missing"
	// CodeAuthorityRoleMissing reports that a required role is not represented
	// among the signers.
	CodeAuthorityRoleMissing ReasonCode = "authority.role_missing"
	// CodeAuthorityQuorumUnmet reports that fewer distinct signers satisfied the
	// declared requirements than the declared quorum.
	CodeAuthorityQuorumUnmet ReasonCode = "authority.quorum_unmet"
	// CodeStateChannelMismatch reports that the state snapshot belongs to a
	// different channel than the intent.
	CodeStateChannelMismatch ReasonCode = "state.channel_mismatch"
	// CodeStateReadMissing reports that a key declared in the intent read-set is
	// absent from the snapshot and is not asserted absent by a precondition.
	CodeStateReadMissing ReasonCode = "state.read_missing"
	// CodePreconditionSatisfied reports that a precondition holds.
	CodePreconditionSatisfied ReasonCode = "precondition.satisfied"
	// CodePreconditionFailed reports that a precondition does not hold.
	CodePreconditionFailed ReasonCode = "precondition.failed"
	// CodePreconditionMissingState reports that a precondition references a key
	// that is absent from the state snapshot.
	CodePreconditionMissingState ReasonCode = "precondition.missing_state"
	// CodePreconditionNotNumeric reports that a numeric comparison could not be
	// performed because an operand is not a decimal number.
	CodePreconditionNotNumeric ReasonCode = "precondition.not_numeric"
	// CodePreconditionUnscoped reports that a precondition reads a key that is
	// not part of the declared read-set.
	CodePreconditionUnscoped ReasonCode = "precondition.unscoped"
	// CodeEffectUnscoped reports that an effect writes a key that is not part of
	// the declared read-set.
	CodeEffectUnscoped ReasonCode = "effect.unscoped"
	// CodeEffectDuplicate reports that the same key is written more than once.
	CodeEffectDuplicate ReasonCode = "effect.duplicate"
	// CodeIntentReadOnly reports that the intent proposes no state effects.
	CodeIntentReadOnly ReasonCode = "intent.read_only"
	// CodePolicyEffectsLimit reports that the intent proposes more effects than
	// the policy allows.
	CodePolicyEffectsLimit ReasonCode = "policy.effects_limit"
	// CodePolicyProtectedKey reports that an effect targets a key prefix that the
	// policy forbids intents to write.
	CodePolicyProtectedKey ReasonCode = "policy.protected_key"
	// CodePolicyRiskFactors reports the deterministic breakdown of the residual
	// risk score. It is emitted for every decision and is always INFO.
	CodePolicyRiskFactors ReasonCode = "policy.risk_factors"
	// CodePolicyRiskReview reports that the residual risk score reached the
	// policy review threshold.
	CodePolicyRiskReview ReasonCode = "policy.risk_review"
	// CodePolicyRiskDeny reports that the residual risk score reached the policy
	// deny threshold.
	CodePolicyRiskDeny ReasonCode = "policy.risk_deny"
	// CodeVerdictSummary is the code of the final summary reason, whose severity
	// matches the verdict.
	CodeVerdictSummary ReasonCode = "verdict.summary"
)

// Reason is a single, human-readable finding produced during evaluation.
// Reasons are emitted in a deterministic order: findings are grouped by
// evaluation phase, and within a phase they follow declaration or canonical
// order. The final reason of a decision always has code [CodeVerdictSummary].
type Reason struct {
	// Code is a stable machine-readable identifier for the finding.
	Code ReasonCode `json:"code"`
	// Severity is INFO, WARNING or FATAL.
	Severity Severity `json:"severity"`
	// Message is the human-readable explanation.
	Message string `json:"message"`
	// Subject optionally names the entity the finding is about: a ledger key,
	// an MSP ID, a role, or a policy setting.
	Subject string `json:"subject,omitempty"`
}

// String renders the reason as "SEVERITY code: message [subject]".
func (r Reason) String() string {
	if r.Subject == "" {
		return fmt.Sprintf("%s %s: %s", r.Severity, r.Code, r.Message)
	}
	return fmt.Sprintf("%s %s: %s (subject: %s)", r.Severity, r.Code, r.Message, r.Subject)
}

// errNilDecision is returned when a decision method is called on a nil
// decision.
var errNilDecision = errors.New("stateintel: decision must not be nil")

// Decision is the immutable outcome of evaluating an intent. It is a complete
// audit artifact: it records the verdict, the residual risk score, the ordered
// reasons, the digests of the intent and of the state snapshot it was evaluated
// against, and the effective policy.
type Decision struct {
	// IntentID is the identifier of the evaluated intent.
	IntentID string `json:"intentId"`
	// Channel is the channel the intent targets.
	Channel string `json:"channel"`
	// Verdict is ALLOW, DENY or REVIEW.
	Verdict Verdict `json:"verdict"`
	// RiskScore is the residual risk in the range [0, MaxRiskScore].
	RiskScore int `json:"riskScore"`
	// Reasons is the ordered list of findings. It is never empty: the last
	// reason always summarizes the verdict.
	Reasons []Reason `json:"reasons"`
	// IntentDigest is the canonical digest of the normalized intent.
	IntentDigest Digest `json:"intentDigest"`
	// StateDigest is the canonical digest of the state snapshot the intent was
	// evaluated against.
	StateDigest Digest `json:"stateDigest"`
	// ReadSet is the canonical, sorted set of keys the intent declared as
	// relevant, copied from the normalized intent for audit convenience.
	ReadSet []string `json:"readSet,omitempty"`
	// Policy is the effective, defaults-applied policy that produced this
	// decision.
	Policy Policy `json:"policy"`
	// EvaluatedAt is the evaluation timestamp in UTC. It is nil unless a clock
	// was injected with [WithClock], and it is excluded from the decision
	// digest so that timestamps never perturb reproducibility.
	EvaluatedAt *time.Time `json:"evaluatedAt,omitempty"`
}

// Allowed reports whether the verdict is ALLOW.
func (d *Decision) Allowed() bool { return d != nil && d.Verdict == VerdictAllow }

// NeedsReview reports whether the verdict is REVIEW.
func (d *Decision) NeedsReview() bool { return d != nil && d.Verdict == VerdictReview }

// FatalReasons returns the fatal findings of the decision in order. The result
// is nil when no fatal finding was recorded.
func (d *Decision) FatalReasons() []Reason {
	if d == nil {
		return nil
	}
	var fatal []Reason
	for _, r := range d.Reasons {
		if r.Severity == SeverityFatal {
			fatal = append(fatal, r)
		}
	}
	return fatal
}

// Summary returns the message of the final summary reason, or "" when the
// decision has no reasons.
func (d *Decision) Summary() string {
	if d == nil || len(d.Reasons) == 0 {
		return ""
	}
	return d.Reasons[len(d.Reasons)-1].Message
}
