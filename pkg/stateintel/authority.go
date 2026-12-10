// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package stateintel

import (
	"fmt"
	"slices"
)

// Authority declares which identities must have authorized an intent before it
// may be applied. The model is intentionally simple and auditable:
//
//   - every MSP ID listed in RequiredMSPs must be represented by at least one
//     supplied [Signer];
//   - every role listed in RequiredRoles must be held by at least one supplied
//     signer;
//   - Quorum, when non-zero, is the minimum number of distinct eligible signers
//     that must have authorized the intent. A signer is eligible when it
//     belongs to a required MSP or holds a required role; when no MSPs and no
//     roles are required, every supplied signer is eligible.
//
// An intent that declares no authority requirements at all is denied by
// default; see [Policy.AllowUnauthorized].
type Authority struct {
	// RequiredMSPs lists MSP IDs that all must be represented among the signers.
	RequiredMSPs []string `json:"requiredMSPs,omitempty" yaml:"requiredMSPs,omitempty"`
	// RequiredRoles lists roles that all must be represented among the signers.
	RequiredRoles []string `json:"requiredRoles,omitempty" yaml:"requiredRoles,omitempty"`
	// Quorum is the minimum number of distinct eligible signers, or 0 for no
	// quorum requirement.
	Quorum int `json:"quorum,omitempty" yaml:"quorum,omitempty"`
}

// IsZero reports whether the authority declares no requirements at all.
func (a Authority) IsZero() bool {
	return len(a.RequiredMSPs) == 0 && len(a.RequiredRoles) == 0 && a.Quorum == 0
}

// Validate reports structural problems with the authority declaration as a
// [*ValidationError].
func (a Authority) Validate() error {
	probs := make([]Problem, 0, 4)
	for _, msp := range a.RequiredMSPs {
		if !isToken(msp) {
			probs = append(probs, fatalProblem(fmt.Sprintf("authority.requiredMSPs[%s]", msp),
				"required MSP ID must be a non-empty printable UTF-8 string without whitespace"))
		}
	}
	for _, role := range a.RequiredRoles {
		if !isToken(role) {
			probs = append(probs, fatalProblem(fmt.Sprintf("authority.requiredRoles[%s]", role),
				"required role must be a non-empty printable UTF-8 string without whitespace"))
		}
	}
	if a.Quorum < 0 {
		probs = append(probs, fatalProblem("authority.quorum",
			fmt.Sprintf("authority quorum %d must not be negative", a.Quorum)))
	}
	if len(probs) > 0 {
		return &ValidationError{Problems: probs}
	}
	return nil
}

// authorityEvaluation is the internal outcome of the authority phase.
type authorityEvaluation struct {
	// declared reports whether the intent declared any authority requirements.
	declared bool
	// reasons are the findings of the authority phase, in canonical order.
	reasons []Reason
	// fatal reports whether at least one authority finding is fatal.
	fatal bool
}

// evaluateAuthority checks the declared authority against the canonical signer
// evidence. The findings are ordered deterministically: missing MSP IDs (in
// canonical order), then missing roles (in canonical order), then the quorum
// result, then a single satisfaction summary when nothing was fatal.
func (e *Evaluator) evaluateAuthority(declared Authority, signers []Signer) authorityEvaluation {
	out := authorityEvaluation{declared: !declared.IsZero()}
	if !out.declared {
		if e.policy.AllowUnauthorized {
			out.reasons = append(out.reasons, Reason{
				Code:     CodeAuthorityNoneDeclared,
				Severity: SeverityWarning,
				Message:  "intent declares no authority requirements; the policy allows unauthenticated intents",
			})
			return out
		}
		out.fatal = true
		out.reasons = append(out.reasons, Reason{
			Code:     CodeAuthorityNoneDeclared,
			Severity: SeverityFatal,
			Message:  "intent declares no authority requirements; the policy requires at least one required MSP ID, role or quorum",
		})
		return out
	}

	// eligible collects the distinct signer identities that satisfy at least one
	// declared requirement. When no MSPs and no roles are required, every signer
	// is eligible and the quorum applies to the whole evidence set.
	eligible := make(map[string]bool, len(signers))
	for _, signer := range signers {
		if len(declared.RequiredMSPs) == 0 && len(declared.RequiredRoles) == 0 {
			eligible[signer.identity()] = true
			continue
		}
		if slices.Contains(declared.RequiredMSPs, signer.MSPID) {
			eligible[signer.identity()] = true
		}
		if slices.ContainsFunc(declared.RequiredRoles, signer.hasRole) {
			eligible[signer.identity()] = true
		}
	}

	for _, msp := range declared.RequiredMSPs {
		represented := false
		for _, signer := range signers {
			if signer.MSPID == msp {
				represented = true
				break
			}
		}
		if !represented {
			out.fatal = true
			out.reasons = append(out.reasons, Reason{
				Code:     CodeAuthorityMSPMissing,
				Severity: SeverityFatal,
				Message:  fmt.Sprintf("required MSP ID %q is not represented among the supplied signers", msp),
				Subject:  msp,
			})
		}
	}
	for _, role := range declared.RequiredRoles {
		held := false
		for _, signer := range signers {
			if signer.hasRole(role) {
				held = true
				break
			}
		}
		if !held {
			out.fatal = true
			out.reasons = append(out.reasons, Reason{
				Code:     CodeAuthorityRoleMissing,
				Severity: SeverityFatal,
				Message:  fmt.Sprintf("required role %q is not held by any supplied signer", role),
				Subject:  role,
			})
		}
	}

	if declared.Quorum > 0 && len(eligible) < declared.Quorum {
		out.fatal = true
		out.reasons = append(out.reasons, Reason{
			Code:     CodeAuthorityQuorumUnmet,
			Severity: SeverityFatal,
			Message: fmt.Sprintf("authority quorum requires %d distinct eligible signers but only %d satisfied the declared requirements",
				declared.Quorum, len(eligible)),
			Subject: "quorum",
		})
	}

	if !out.fatal {
		out.reasons = append(out.reasons, Reason{
			Code:     CodeAuthoritySatisfied,
			Severity: SeverityInfo,
			Message:  "authority requirements satisfied by " + formatSignerCount(len(eligible)),
		})
	}
	return out
}
