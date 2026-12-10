// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

// Package stateintel implements deterministic evaluation of programmable state
// intents for permissioned shared state.
//
// The package is the application-layer substrate for agent- or automation-
// proposed state transitions on a MapleAI Fabric channel. An [Intent] is a
// declarative, reviewable proposal to invoke a chaincode function: it pins the
// target channel and chaincode, the functions arguments, the exact read-set it
// reasons about, the preconditions that must hold over the current state, the
// effects it proposes to write, and the authority that must have signed off on
// it. The [Evaluator] checks that proposal against a caller-supplied state
// snapshot and an explicit set of signers, then returns a [Decision] of ALLOW,
// DENY, or REVIEW together with a risk score and ordered human-readable
// reasons.
//
// # Design goals
//
//   - Deterministic. Evaluating the same intent against the same snapshot and
//     signers always yields the same decision, byte for byte, on every machine.
//     There is no randomness, no map-iteration-order leakage, and no wall-clock
//     dependency: a clock is only consulted when the caller injects one with
//     [WithClock], and its value is excluded from every digest.
//   - Explainable. Every decision carries an ordered list of [Reason] values
//     with stable [ReasonCode] constants, so the "why" of a decision can be
//     asserted in tests, rendered by tooling, or attached to an audit trail.
//   - Addressable. Every intent, state snapshot and decision has a canonical,
//     domain-separated SHA-256 [Digest]. Digests are stable across reordering
//     of the semantically unordered fields (reads, preconditions, required MSPs
//     and roles) and across JSON/YAML formatting, which makes them safe to
//     reference from external audit systems.
//   - Composable. Nothing in this package mutates state or submits
//     transactions. It is a pure evaluation layer that can sit in front of an
//     existing chaincode invocation path, an approval workflow, or a simulator.
//
// # Evaluation model
//
// A decision is computed in a fixed sequence of phases so that the sequence of
// [Reason] values is itself deterministic:
//
//  1. State phase. The snapshot channel must match the intent channel, and
//     every key declared in [Intent.Reads] must be present in the snapshot,
//     unless a predicate explicitly asserts that the key is absent.
//  2. Authority phase. Every required MSP ID and every required role must be
//     represented among the supplied [Signer] evidence, and the declared
//     quorum of distinct signers must be met. When the policy demands authority
//     and the intent declares none, the intent is denied.
//  3. Precondition phase. Preconditions are evaluated in canonical order
//     against the snapshot. Missing keys and non-numeric operands are fatal;
//     a predicate that does not hold is fatal.
//  4. Effect phase. Proposed effects are checked for scope (every written key
//     should be part of the declared read-set), for duplicate writes and for
//     policy-protected key prefixes.
//  5. Risk phase. A bounded risk score in the range [0, [MaxRiskScore]] is
//     accumulated from deterministic factors; the [Policy] thresholds decide
//     whether the residual risk escalates the verdict to REVIEW or DENY.
//
// A single fatal finding forces DENY. Otherwise the policy thresholds decide
// between ALLOW, REVIEW and DENY. The final reason is always a summary with
// severity matched to the verdict.
//
// # Canonicalization and digests
//
// Canonical JSON, as implemented by this package, is compact UTF-8 JSON with
// HTML escaping disabled: struct fields appear in declaration order, map keys
// are sorted lexicographically by encoding/json, and no insignificant
// whitespace is emitted. A digest is sha256("domain\x00" + canonical JSON)
// rendered as "sha256:<lowercase hex>". The domains are versioned
// ("mapleai.stateintel.intent.v1", "...state.v1", "...decision.v1") so that a
// schema change cannot be confused with a hash collision. Because a digest is
// the address of a decision artifact, the security of any external audit trail
// built on top of it is only as strong as this canonicalization contract.
//
// # Relationship to Fabric consensus
//
// This package does not change chaincode execution, endorsement policy
// evaluation, ordering, validation, or ledger contents. It is an
// application-layer pre-flight and audit tool: the caller is responsible for
// gathering the state snapshot and the signer evidence, and for deciding
// whether to honor an ALLOW decision by submitting the corresponding
// transaction. See docs/source/state-intelligence.md for the security model and
// limitations.
//
// # Example
//
//	intent, err := stateintel.DecodeIntent(intentYAML)
//	if err != nil {
//		return err
//	}
//	state, err := stateintel.DecodeState(stateJSON)
//	if err != nil {
//		return err
//	}
//	signers, err := stateintel.DecodeSigners(signersYAML)
//	if err != nil {
//		return err
//	}
//	evaluator, err := stateintel.NewEvaluator(stateintel.DefaultPolicy())
//	if err != nil {
//		return err
//	}
//	decision, err := evaluator.Evaluate(intent, stateintel.Environment{
//		State:   state,
//		Signers: signers,
//	})
//	if err != nil {
//		return err
//	}
//	switch decision.Verdict {
//	case stateintel.VerdictAllow:
//		// Submit the corresponding transaction.
//	case stateintel.VerdictDeny:
//		// Refuse; decision.Reasons explains why.
//	case stateintel.VerdictReview:
//		// Escalate to a human or to a stricter policy.
//	}
package stateintel
