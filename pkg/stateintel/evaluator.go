// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package stateintel

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Environment is the evaluation context of an intent: the state snapshot the
// intent is checked against, and the authority evidence that has authorized it.
// Both values are supplied by the caller; this package never fetches either.
type Environment struct {
	// State is the channel state snapshot to evaluate against. Required.
	State *StateSnapshot
	// Signers is the authority evidence: the identities that have already
	// authorized the intent. It may be empty, in which case any authority
	// requirement is unmet.
	Signers []Signer
}

// Option configures an [Evaluator].
type Option func(*Evaluator)

// WithClock injects a clock used to stamp decisions with an evaluation time.
// The injected time is converted to UTC and recorded in
// [Decision.EvaluatedAt]. It is deliberately excluded from every digest, so a
// clock can never perturb reproducibility. Without WithClock no timestamp is
// recorded and evaluation is entirely clock-free.
func WithClock(now func() time.Time) Option {
	return func(e *Evaluator) {
		if now != nil {
			e.now = now
		}
	}
}

// Evaluator evaluates [Intent] values against an [Environment] under a fixed
// [Policy]. An Evaluator is immutable after construction and safe for
// concurrent use.
type Evaluator struct {
	policy Policy
	now    func() time.Time
}

// NewEvaluator returns an evaluator for policy. A zero policy is valid: zero
// thresholds and limits are replaced by their defaults (see [Policy]). The
// policy is validated and normalized once, up front, so that evaluation cannot
// fail because of configuration.
func NewEvaluator(policy Policy, options ...Option) (*Evaluator, error) {
	normalized, err := normalizePolicy(policy)
	if err != nil {
		return nil, err
	}
	evaluator := &Evaluator{policy: normalized}
	for _, option := range options {
		if option != nil {
			option(evaluator)
		}
	}
	return evaluator, nil
}

// NewDefaultEvaluator returns an evaluator configured with [DefaultPolicy].
// The default policy is always valid, so this constructor cannot fail.
func NewDefaultEvaluator(options ...Option) *Evaluator {
	evaluator, _ := NewEvaluator(DefaultPolicy(), options...)
	return evaluator
}

// Policy returns the effective, defaults-applied policy of the evaluator.
func (e *Evaluator) Policy() Policy {
	if e == nil {
		return Policy{}
	}
	return e.policy
}

// Evaluate evaluates intent against env and returns a decision. It returns an
// error only for unusable input: a nil evaluator, intent or snapshot, a
// structurally invalid intent or snapshot, or invalid authority evidence.
// Everything else, including unmet authority, failed preconditions and policy
// violations, is expressed as a DENY/REVIEW decision with reasons, because the
// decision itself is the audit artifact.
//
// Evaluate never mutates its inputs.
func (e *Evaluator) Evaluate(intent *Intent, env Environment) (*Decision, error) {
	if e == nil {
		return nil, errors.New("stateintel: evaluator must not be nil")
	}
	if intent == nil {
		return nil, errors.New("stateintel: intent must not be nil")
	}
	if err := intent.Validate(); err != nil {
		return nil, err
	}
	if env.State == nil {
		return nil, errors.New("stateintel: environment state must not be nil")
	}
	if err := env.State.Validate(); err != nil {
		return nil, err
	}
	signers, err := normalizeSigners(env.Signers)
	if err != nil {
		return nil, err
	}

	normalized := intent.Normalize()
	intentDigest, err := normalized.Digest()
	if err != nil {
		return nil, err
	}
	stateDigest, err := env.State.Digest()
	if err != nil {
		return nil, err
	}

	decision := &Decision{
		IntentID:     normalized.ID,
		Channel:      normalized.Channel,
		IntentDigest: intentDigest,
		StateDigest:  stateDigest,
		ReadSet:      normalized.Reads,
		Policy:       e.policy,
		Reasons:      make([]Reason, 0, 16),
	}
	if e.now != nil {
		evaluatedAt := e.now().UTC()
		decision.EvaluatedAt = &evaluatedAt
	}

	fatalCount := 0
	addReason := func(reason Reason) {
		decision.Reasons = append(decision.Reasons, reason)
		if reason.Severity == SeverityFatal {
			fatalCount++
		}
	}

	// ---------------------------------------------------------------------
	// Phase 1: state snapshot checks.
	// ---------------------------------------------------------------------
	if normalized.Channel != env.State.Channel {
		addReason(Reason{
			Code:     CodeStateChannelMismatch,
			Severity: SeverityFatal,
			Subject:  normalized.Channel,
			Message: fmt.Sprintf("state snapshot channel %q does not match intent channel %q",
				env.State.Channel, normalized.Channel),
		})
	}
	absentAsserted := make(map[string]bool, len(normalized.Preconditions))
	for _, predicate := range normalized.Preconditions {
		if predicate.Op == OpAbsent {
			absentAsserted[predicate.Key] = true
		}
	}
	for _, key := range normalized.Reads {
		if _, present := env.State.Lookup(key); present {
			continue
		}
		if absentAsserted[key] {
			continue
		}
		addReason(Reason{
			Code:     CodeStateReadMissing,
			Severity: SeverityFatal,
			Subject:  key,
			Message: fmt.Sprintf("declared read key %s is missing from the state snapshot and is not asserted absent",
				quoteValue(key)),
		})
	}

	// ---------------------------------------------------------------------
	// Phase 2: authority evidence.
	// ---------------------------------------------------------------------
	authorityResult := e.evaluateAuthority(normalized.Authority, signers)
	for _, reason := range authorityResult.reasons {
		addReason(reason)
	}

	// ---------------------------------------------------------------------
	// Phase 3: preconditions.
	// ---------------------------------------------------------------------
	readSet := make(map[string]bool, len(normalized.Reads))
	for _, key := range normalized.Reads {
		readSet[key] = true
	}
	unscopedPreconditions := 0
	for _, predicate := range normalized.Preconditions {
		if !readSet[predicate.Key] {
			unscopedPreconditions++
			addReason(Reason{
				Code:     CodePreconditionUnscoped,
				Severity: SeverityWarning,
				Subject:  predicate.Key,
				Message: fmt.Sprintf("precondition reads key %s that is not part of the declared read-set",
					quoteValue(predicate.Key)),
			})
		}
		result := evaluatePredicate(predicate, env.State)
		switch {
		case errors.Is(result.err, ErrMissingState):
			addReason(Reason{
				Code:     CodePreconditionMissingState,
				Severity: SeverityFatal,
				Subject:  predicate.Key,
				Message: fmt.Sprintf("precondition %s cannot be evaluated: state key is absent",
					formatPredicate(predicate)),
			})
		case errors.Is(result.err, ErrNotNumeric):
			addReason(Reason{
				Code:     CodePreconditionNotNumeric,
				Severity: SeverityFatal,
				Subject:  predicate.Key,
				Message: fmt.Sprintf("precondition %s cannot be evaluated: %s",
					formatPredicate(predicate), numericIssue(predicate, result)),
			})
		case result.err != nil:
			addReason(Reason{
				Code:     CodePreconditionFailed,
				Severity: SeverityFatal,
				Subject:  predicate.Key,
				Message: fmt.Sprintf("precondition %s cannot be evaluated: %s",
					formatPredicate(predicate), result.err),
			})
		case !result.matched:
			addReason(Reason{
				Code:     CodePreconditionFailed,
				Severity: SeverityFatal,
				Subject:  predicate.Key,
				Message: fmt.Sprintf("precondition %s does not hold: observed value is %s",
					formatPredicate(predicate), observedValue(result)),
			})
		default:
			addReason(Reason{
				Code:     CodePreconditionSatisfied,
				Severity: SeverityInfo,
				Subject:  predicate.Key,
				Message: fmt.Sprintf("precondition %s satisfied: observed value is %s",
					formatPredicate(predicate), observedValue(result)),
			})
		}
	}

	// ---------------------------------------------------------------------
	// Phase 4: effects.
	// ---------------------------------------------------------------------
	unscopedEffects := 0
	duplicateEffects := 0
	deletes := 0
	writes := make(map[string]int, len(normalized.Effects))
	for idx, effect := range normalized.Effects {
		if effect.Op == EffectDelete {
			deletes++
		}
		if !readSet[effect.Key] {
			unscopedEffects++
			addReason(Reason{
				Code:     CodeEffectUnscoped,
				Severity: SeverityWarning,
				Subject:  effect.Key,
				Message: fmt.Sprintf("effect on key %s is not part of the declared read-set",
					quoteValue(effect.Key)),
			})
		}
		writes[effect.Key]++
		if writes[effect.Key] > 1 {
			duplicateEffects++
			addReason(Reason{
				Code:     CodeEffectDuplicate,
				Severity: SeverityWarning,
				Subject:  effect.Key,
				Message: fmt.Sprintf("effect key %s is written more than once; the last write wins",
					quoteValue(effect.Key)),
			})
		}
		if prefix, protected := e.policy.protectedPrefix(effect.Key); protected {
			addReason(Reason{
				Code:     CodePolicyProtectedKey,
				Severity: SeverityFatal,
				Subject:  effect.Key,
				Message: fmt.Sprintf("effect %d on key %s targets policy-protected prefix %s",
					idx, quoteValue(effect.Key), quoteValue(prefix)),
			})
		}
	}
	if len(normalized.Effects) > e.policy.MaxEffects {
		addReason(Reason{
			Code:     CodePolicyEffectsLimit,
			Severity: SeverityFatal,
			Subject:  "effects",
			Message: fmt.Sprintf("intent proposes %d effects, exceeding the policy limit of %d",
				len(normalized.Effects), e.policy.MaxEffects),
		})
	}
	if len(normalized.Effects) == 0 {
		addReason(Reason{
			Code:     CodeIntentReadOnly,
			Severity: SeverityInfo,
			Message:  "intent proposes no state effects; evaluation is read-only",
		})
	}

	// ---------------------------------------------------------------------
	// Phase 5: residual risk and verdict.
	// ---------------------------------------------------------------------
	assessment := e.assessRisk(normalized, deletes, unscopedEffects, duplicateEffects,
		unscopedPreconditions, authorityResult.declared)
	risk := assessment.score
	addReason(Reason{
		Code:     CodePolicyRiskFactors,
		Severity: SeverityInfo,
		Subject:  "policy",
		Message:  assessment.explain(risk),
	})

	verdict := VerdictAllow
	switch {
	case fatalCount > 0:
		verdict = VerdictDeny
	case risk >= e.policy.DenyRiskThreshold:
		verdict = VerdictDeny
		addReason(Reason{
			Code:     CodePolicyRiskDeny,
			Severity: SeverityFatal,
			Subject:  "policy",
			Message: fmt.Sprintf("residual risk %d reaches the policy deny threshold %d",
				risk, e.policy.DenyRiskThreshold),
		})
	case risk >= e.policy.ReviewRiskThreshold:
		verdict = VerdictReview
		addReason(Reason{
			Code:     CodePolicyRiskReview,
			Severity: SeverityWarning,
			Subject:  "policy",
			Message: fmt.Sprintf("residual risk %d reaches the policy review threshold %d",
				risk, e.policy.ReviewRiskThreshold),
		})
	}

	fatalTotal, warningCount, infoCount := 0, 0, 0
	for _, reason := range decision.Reasons {
		switch reason.Severity {
		case SeverityFatal:
			fatalTotal++
		case SeverityWarning:
			warningCount++
		default:
			infoCount++
		}
	}
	summarySeverity := SeverityInfo
	switch verdict {
	case VerdictDeny:
		summarySeverity = SeverityFatal
	case VerdictReview:
		summarySeverity = SeverityWarning
	}
	addReason(Reason{
		Code:     CodeVerdictSummary,
		Severity: summarySeverity,
		Subject:  "verdict",
		Message: fmt.Sprintf("%s: %d fatal, %d warning, %d info finding(s); risk %d/%d (review >= %d, deny >= %d)",
			verdict, fatalTotal, warningCount, infoCount, risk, MaxRiskScore,
			e.policy.ReviewRiskThreshold, e.policy.DenyRiskThreshold),
	})

	decision.Verdict = verdict
	decision.RiskScore = risk
	return decision, nil
}

// Risk factor weights. They are exported through behaviour only; the constants
// are kept unexported because they are implementation details of the risk model
// and may be tuned in a future API version.
const (
	riskBaseMutation             = 10
	riskPerEffect                = 5
	riskMaxEffectBreadth         = 25
	riskPerDelete                = 15
	riskMaxDeletes               = 30
	riskNoPreconditions          = 10
	riskNoAuthority              = 40
	riskPerUnscopedEffect        = 5
	riskMaxUnscopedEffects       = 15
	riskPerDuplicateEffect       = 5
	riskMaxDuplicateEffects      = 10
	riskPerUnscopedPrecondition  = 5
	riskMaxUnscopedPreconditions = 10
)

// riskAssessment is the deterministic risk model output: a bounded score and
// the ordered list of factors that produced it.
type riskAssessment struct {
	score   int
	factors []string
}

// explain renders the risk assessment for a reason message.
func (a riskAssessment) explain(risk int) string {
	if len(a.factors) == 0 {
		return fmt.Sprintf("residual risk %d/%d: no risk factors", risk, MaxRiskScore)
	}
	return fmt.Sprintf("residual risk %d/%d: %s", risk, MaxRiskScore, strings.Join(a.factors, ", "))
}

// assessRisk computes the residual risk score of an intent from deterministic
// factors in a fixed order.
func (e *Evaluator) assessRisk(intent *Intent, deletes, unscopedEffects, duplicateEffects, unscopedPreconditions int, authorityDeclared bool) riskAssessment {
	assessment := riskAssessment{}
	add := func(points int, factor string) {
		if points <= 0 {
			return
		}
		assessment.score += points
		assessment.factors = append(assessment.factors, fmt.Sprintf("%s +%d", factor, points))
	}

	if len(intent.Effects) > 0 {
		add(riskBaseMutation, "mutating intent")
		add(min(len(intent.Effects)*riskPerEffect, riskMaxEffectBreadth),
			fmt.Sprintf("effect breadth (%d effects)", len(intent.Effects)))
		if deletes > 0 {
			add(min(deletes*riskPerDelete, riskMaxDeletes),
				fmt.Sprintf("delete effects (%d deletes)", deletes))
		}
		if len(intent.Preconditions) == 0 {
			add(riskNoPreconditions, "no preconditions")
		}
		if !authorityDeclared && e.policy.AllowUnauthorized {
			add(riskNoAuthority, "no authority requirements")
		}
		if unscopedEffects > 0 {
			add(min(unscopedEffects*riskPerUnscopedEffect, riskMaxUnscopedEffects),
				fmt.Sprintf("unscoped effects (%d)", unscopedEffects))
		}
		if duplicateEffects > 0 {
			add(min(duplicateEffects*riskPerDuplicateEffect, riskMaxDuplicateEffects),
				fmt.Sprintf("duplicate effects (%d)", duplicateEffects))
		}
	}
	if unscopedPreconditions > 0 {
		add(min(unscopedPreconditions*riskPerUnscopedPrecondition, riskMaxUnscopedPreconditions),
			fmt.Sprintf("unscoped preconditions (%d)", unscopedPreconditions))
	}
	if assessment.score > MaxRiskScore {
		assessment.score = MaxRiskScore
	}
	return assessment
}

// formatPredicate renders a predicate for a human-readable reason, for example
// `"asset:A.version" >= "3"`.
func formatPredicate(predicate Predicate) string {
	if predicate.Op.requiresValue() {
		return fmt.Sprintf("%s %s %s", quoteValue(predicate.Key), predicate.Op, quoteValue(predicate.Value))
	}
	return fmt.Sprintf("%s %s", quoteValue(predicate.Key), predicate.Op)
}

// observedValue renders the value observed by a predicate evaluation.
func observedValue(result predicateResult) string {
	if !result.present {
		return "absent"
	}
	return quoteValue(result.actual)
}

// numericIssue explains why a numeric predicate could not be evaluated.
func numericIssue(predicate Predicate, result predicateResult) string {
	if _, ok := parseDecimal(predicate.Value); !ok {
		return fmt.Sprintf("expected operand %s is not a decimal number", quoteValue(predicate.Value))
	}
	return fmt.Sprintf("state value %s is not a decimal number", quoteValue(result.actual))
}
