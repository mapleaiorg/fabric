// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package stateintel

import (
	"fmt"
)

// Policy is the configuration of a risk evaluation. The zero value is a valid
// policy: any zero threshold or limit is replaced by the corresponding default
// when the policy is normalized by [NewEvaluator].
//
// A policy is attacker-visible configuration: it is included in every decision
// and therefore in the decision digest. Treat changes to a deployed policy as
// audit-relevant events.
type Policy struct {
	// ReviewRiskThreshold is the inclusive residual risk score at which a
	// non-fatal intent is escalated to REVIEW. Defaults to
	// [DefaultReviewRiskThreshold].
	ReviewRiskThreshold int `json:"reviewRiskThreshold" yaml:"reviewRiskThreshold"`
	// DenyRiskThreshold is the inclusive residual risk score at which an
	// otherwise valid intent is denied by policy. Defaults to
	// [DefaultDenyRiskThreshold]. Must be greater than ReviewRiskThreshold.
	DenyRiskThreshold int `json:"denyRiskThreshold" yaml:"denyRiskThreshold"`
	// MaxEffects is the maximum number of effects a single intent may propose.
	// Intents above the limit are denied. Defaults to [DefaultMaxEffects].
	MaxEffects int `json:"maxEffects" yaml:"maxEffects"`
	// AllowUnauthorized permits intents that declare no authority requirements
	// at all. When false (the default, and the safe choice) such intents are
	// denied. When true they are scored with a large risk penalty instead.
	AllowUnauthorized bool `json:"allowUnauthorized" yaml:"allowUnauthorized"`
	// ProtectedKeyPrefixes lists key prefixes that intents must never write,
	// regardless of authority. An effect whose key starts with one of these
	// prefixes is a fatal policy finding.
	ProtectedKeyPrefixes []string `json:"protectedKeyPrefixes,omitempty" yaml:"protectedKeyPrefixes,omitempty"`
}

// Default thresholds and limits. See the fields of [Policy].
const (
	// DefaultReviewRiskThreshold is the default review band entry point.
	DefaultReviewRiskThreshold = 40
	// DefaultDenyRiskThreshold is the default policy deny threshold.
	DefaultDenyRiskThreshold = 80
	// DefaultMaxEffects is the default maximum number of proposed effects.
	DefaultMaxEffects = 32
	// MaxRiskScore is the maximum possible risk score.
	MaxRiskScore = 100
)

// DefaultPolicy returns the recommended starting policy: review at risk 40,
// deny at risk 80, at most 32 effects per intent, authority always required,
// and no protected key prefixes.
func DefaultPolicy() Policy {
	return Policy{
		ReviewRiskThreshold: DefaultReviewRiskThreshold,
		DenyRiskThreshold:   DefaultDenyRiskThreshold,
		MaxEffects:          DefaultMaxEffects,
	}
}

// Validate checks the policy and reports the first set of structural problems.
// The zero value is valid because its zeros select the defaults.
func (p Policy) Validate() error {
	_, err := normalizePolicy(p)
	return err
}

// normalizePolicy validates p and returns the effective policy with defaults
// applied and protected prefixes sorted and de-duplicated.
func normalizePolicy(p Policy) (Policy, error) {
	probs := make([]Problem, 0, 4)
	if p.ReviewRiskThreshold < 0 || p.ReviewRiskThreshold > MaxRiskScore {
		probs = append(probs, fatalProblem("policy.reviewRiskThreshold",
			fmt.Sprintf("review risk threshold %d is outside [0,%d]", p.ReviewRiskThreshold, MaxRiskScore)))
	}
	if p.DenyRiskThreshold < 0 || p.DenyRiskThreshold > MaxRiskScore {
		probs = append(probs, fatalProblem("policy.denyRiskThreshold",
			fmt.Sprintf("deny risk threshold %d is outside [0,%d]", p.DenyRiskThreshold, MaxRiskScore)))
	}
	if p.MaxEffects < 0 {
		probs = append(probs, fatalProblem("policy.maxEffects",
			fmt.Sprintf("max effects %d must not be negative", p.MaxEffects)))
	}
	for idx, prefix := range p.ProtectedKeyPrefixes {
		if !isStateKey(prefix) {
			probs = append(probs, fatalProblem(fmt.Sprintf("policy.protectedKeyPrefixes[%d]", idx),
				"protected key prefix must be a non-empty printable UTF-8 string"))
		}
	}
	if len(probs) > 0 {
		return Policy{}, &ValidationError{Problems: probs}
	}

	normalized := p
	if normalized.ReviewRiskThreshold == 0 {
		normalized.ReviewRiskThreshold = DefaultReviewRiskThreshold
	}
	if normalized.DenyRiskThreshold == 0 {
		normalized.DenyRiskThreshold = DefaultDenyRiskThreshold
	}
	if normalized.MaxEffects == 0 {
		normalized.MaxEffects = DefaultMaxEffects
	}
	if normalized.ReviewRiskThreshold >= normalized.DenyRiskThreshold {
		return Policy{}, &ValidationError{Problems: []Problem{
			fatalProblem("policy.reviewRiskThreshold",
				fmt.Sprintf("review risk threshold %d must be lower than deny risk threshold %d",
					normalized.ReviewRiskThreshold, normalized.DenyRiskThreshold)),
		}}
	}
	normalized.ProtectedKeyPrefixes = normalizeStrings(normalized.ProtectedKeyPrefixes)
	return normalized, nil
}

// protectedPrefix returns the first protected prefix that matches key, if any.
func (p Policy) protectedPrefix(key string) (string, bool) {
	for _, prefix := range p.ProtectedKeyPrefixes {
		if len(key) >= len(prefix) && key[:len(prefix)] == prefix {
			return prefix, true
		}
	}
	return "", false
}
