// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package stateintel

import (
	"fmt"
	"sort"
)

// APIVersion is the schema version of the intent document understood by this
// package. An intent may omit apiVersion, in which case [Intent.Normalize]
// supplies this value; an intent that names a different version is rejected.
const APIVersion = "stateintel.mapleai.io/v1"

// maxIntentIDLength bounds the identifier length so that decision artifacts and
// log lines stay bounded.
const maxIntentIDLength = 256

// Intent is a declarative proposal to invoke a chaincode function and mutate
// permissioned shared state under explicit authority.
//
// An intent is deliberately data, not code: it can be serialized, reviewed,
// hashed, approved and archived before anybody applies it. It declares what the
// proposal reads ([Intent.Reads]), what must hold ([Intent.Preconditions]),
// who must have authorized it ([Intent.Authority]) and what it proposes to
// write ([Intent.Effects]). Validation and evaluation live in [Intent.Validate]
// and [Evaluator.Evaluate].
type Intent struct {
	// APIVersion is the intent schema version. Empty defaults to [APIVersion].
	APIVersion string `json:"apiVersion,omitempty" yaml:"apiVersion,omitempty"`
	// ID is the stable identifier of the intent. Required.
	ID string `json:"id" yaml:"id"`
	// Channel is the channel this intent targets. Required.
	Channel string `json:"channel" yaml:"channel"`
	// Chaincode is the chaincode to invoke. Required.
	Chaincode string `json:"chaincode" yaml:"chaincode"`
	// Function is the chaincode function to invoke. Required.
	Function string `json:"function" yaml:"function"`
	// Args are the function arguments, in invocation order.
	Args []string `json:"args,omitempty" yaml:"args,omitempty"`
	// Description is an optional human-readable summary of the proposal.
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
	// Reads is the declared read-set: the ledger keys this intent reasons
	// about. Every precondition key and every effect key should appear here so
	// that the intent's data dependencies are explicit and reviewable.
	Reads []string `json:"reads,omitempty" yaml:"reads,omitempty"`
	// Authority declares the identities that must have authorized the intent.
	Authority Authority `json:"authority" yaml:"authority"`
	// Preconditions are predicates over the current state that must all hold.
	// Preconditions are semantically unordered: the canonical digest sorts them.
	Preconditions []Predicate `json:"preconditions,omitempty" yaml:"preconditions,omitempty"`
	// Effects are the proposed state mutations, in application order.
	Effects []Effect `json:"effects,omitempty" yaml:"effects,omitempty"`
	// Metadata is free-form, review-relevant annotation (ticket IDs, proposing
	// agent, model identifiers, ...). It is covered by the intent digest.
	Metadata map[string]string `json:"metadata,omitempty" yaml:"metadata,omitempty"`
}

// IsReadOnly reports whether the intent proposes no state effects.
func (i *Intent) IsReadOnly() bool { return i == nil || len(i.Effects) == 0 }

// ReadSet returns the declared read-set as a sorted, de-duplicated copy.
func (i *Intent) ReadSet() []string {
	if i == nil {
		return nil
	}
	return normalizeStrings(i.Reads)
}

// Normalize returns a deep copy of the intent with the semantically unordered
// fields canonicalized: apiVersion defaulted, reads and preconditions sorted
// and de-duplicated, and required MSP IDs and roles sorted and de-duplicated.
// Effects and function arguments keep their order because it is significant.
//
// Normalize never mutates the receiver and returns nil for a nil intent.
func (i *Intent) Normalize() *Intent {
	if i == nil {
		return nil
	}
	normalized := &Intent{
		APIVersion:  i.APIVersion,
		ID:          i.ID,
		Channel:     i.Channel,
		Chaincode:   i.Chaincode,
		Function:    i.Function,
		Args:        append([]string(nil), i.Args...),
		Description: i.Description,
		Reads:       normalizeStrings(i.Reads),
		Authority: Authority{
			RequiredMSPs:  normalizeStrings(i.Authority.RequiredMSPs),
			RequiredRoles: normalizeStrings(i.Authority.RequiredRoles),
			Quorum:        i.Authority.Quorum,
		},
		Preconditions: normalizePredicates(i.Preconditions),
		Effects:       append([]Effect(nil), i.Effects...),
		Metadata:      copyStringMap(i.Metadata),
	}
	if normalized.APIVersion == "" {
		normalized.APIVersion = APIVersion
	}
	return normalized
}

// Validate reports fatal structural problems with the intent as a
// [*ValidationError]. It checks the document schema only: it does not read any
// state, verify authority or compute risk. Use [Lint] for a full report that
// also includes advisory warnings.
func (i *Intent) Validate() error {
	problems := i.validateProblems()
	if len(problems) == 0 {
		return nil
	}
	return &ValidationError{Problems: problems}
}

// validateProblems returns the fatal structural problems of the intent in a
// deterministic order.
func (i *Intent) validateProblems() []Problem {
	if i == nil {
		return []Problem{fatalProblem("intent", "intent must not be nil")}
	}
	problems := make([]Problem, 0, 8)
	if i.APIVersion != "" && i.APIVersion != APIVersion {
		problems = append(problems, fatalProblem("apiVersion",
			fmt.Sprintf("unsupported apiVersion %q (want %q)", i.APIVersion, APIVersion)))
	}
	if !isToken(i.ID) {
		problems = append(problems, fatalProblem("id",
			"intent id is required and must be a printable UTF-8 string without whitespace"))
	} else if len(i.ID) > maxIntentIDLength {
		problems = append(problems, fatalProblem("id",
			fmt.Sprintf("intent id is %d bytes long, exceeding the %d byte limit", len(i.ID), maxIntentIDLength)))
	}
	if !isToken(i.Channel) {
		problems = append(problems, fatalProblem("channel",
			"intent channel is required and must be a printable UTF-8 string without whitespace"))
	}
	if !isToken(i.Chaincode) {
		problems = append(problems, fatalProblem("chaincode",
			"intent chaincode is required and must be a printable UTF-8 string without whitespace"))
	}
	if !isToken(i.Function) {
		problems = append(problems, fatalProblem("function",
			"intent function is required and must be a printable UTF-8 string without whitespace"))
	}
	for idx, key := range i.Reads {
		if !isStateKey(key) {
			problems = append(problems, fatalProblem(fmt.Sprintf("reads[%d]", idx),
				"read key must be a non-empty printable UTF-8 string"))
		}
	}
	for idx, predicate := range i.Preconditions {
		problems = appendFieldProblems(problems, fmt.Sprintf("preconditions[%d]", idx), predicate.Validate())
	}
	for idx, effect := range i.Effects {
		problems = appendFieldProblems(problems, fmt.Sprintf("effects[%d]", idx), effect.Validate())
	}
	problems = appendFieldProblems(problems, "", i.Authority.Validate())
	for _, key := range sortedMapKeys(i.Metadata) {
		if !isToken(key) {
			problems = append(problems, fatalProblem(fmt.Sprintf("metadata[%q]", key),
				"metadata key must be a printable UTF-8 string without whitespace"))
		}
	}
	return problems
}

// normalizePredicates returns a sorted, de-duplicated copy of in.
func normalizePredicates(in []Predicate) []Predicate {
	if len(in) == 0 {
		return nil
	}
	out := make([]Predicate, len(in))
	copy(out, in)
	sort.Slice(out, func(a, b int) bool {
		if out[a].Key != out[b].Key {
			return out[a].Key < out[b].Key
		}
		if out[a].Op != out[b].Op {
			return out[a].Op < out[b].Op
		}
		return out[a].Value < out[b].Value
	})
	deduped := out[:0]
	for idx, predicate := range out {
		if idx == 0 || predicate != out[idx-1] {
			deduped = append(deduped, predicate)
		}
	}
	if len(deduped) == 0 {
		return nil
	}
	return deduped
}
