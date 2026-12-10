// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package stateintel

import (
	"errors"
	"fmt"
	"strings"
)

// Problem is a single structural or advisory finding about a document. Field
// is a dotted path into the document, for example "preconditions[2].value".
type Problem struct {
	// Severity is INFO, WARNING or FATAL.
	Severity Severity `json:"severity" yaml:"severity"`
	// Field is the dotted path of the offending document field.
	Field string `json:"field" yaml:"field"`
	// Message is the human-readable explanation.
	Message string `json:"message" yaml:"message"`
}

// String renders the problem as "SEVERITY field: message".
func (p Problem) String() string {
	return fmt.Sprintf("%s %s: %s", p.Severity, p.Field, p.Message)
}

// fatalProblem builds a FATAL problem.
func fatalProblem(field, message string) Problem {
	return Problem{Severity: SeverityFatal, Field: field, Message: message}
}

// warningProblem builds a WARNING problem.
func warningProblem(field, message string) Problem {
	return Problem{Severity: SeverityWarning, Field: field, Message: message}
}

// ValidationError aggregates one or more fatal problems about a document. It is
// returned by [Intent.Validate], [Predicate.Validate], [Effect.Validate],
// [Authority.Validate], [Signer.Validate], [StateSnapshot.Validate] and
// [NewEvaluator], and is therefore the single error type callers need to
// inspect for structured diagnostics.
type ValidationError struct {
	// Problems is the ordered list of fatal problems.
	Problems []Problem `json:"problems"`
}

// Error implements the error interface.
func (e *ValidationError) Error() string {
	if e == nil || len(e.Problems) == 0 {
		return "stateintel: validation failed"
	}
	parts := make([]string, len(e.Problems))
	for idx, problem := range e.Problems {
		parts[idx] = problem.String()
	}
	return fmt.Sprintf("stateintel: validation failed (%d problem(s)): %s",
		len(e.Problems), strings.Join(parts, "; "))
}

// HasFatal reports whether the error carries at least one fatal problem. It is
// always true for a non-empty ValidationError, but the method makes call sites
// that aggregate problems explicit.
func (e *ValidationError) HasFatal() bool {
	if e == nil {
		return false
	}
	for _, problem := range e.Problems {
		if problem.Severity == SeverityFatal {
			return true
		}
	}
	return false
}

// appendFieldProblems appends the problems carried by err to problems, prefixing
// every field with prefix. Errors that are not a [*ValidationError] are wrapped
// as a single fatal problem so that no diagnostic is silently dropped. An empty
// prefix keeps the problem fields unchanged.
func appendFieldProblems(problems []Problem, prefix string, err error) []Problem {
	if err == nil {
		return problems
	}
	validationErr, ok := errors.AsType[*ValidationError](err)
	if !ok {
		return append(problems, fatalProblem(prefix, err.Error()))
	}
	for _, problem := range validationErr.Problems {
		if prefix != "" {
			problem.Field = prefix + "." + problem.Field
		}
		problems = append(problems, problem)
	}
	return problems
}

// Lint returns every structural finding about the intent: the fatal schema
// problems reported by [Intent.Validate] followed by deterministic advisory
// warnings. It does not read state and therefore cannot compute risk; use
// [Evaluator.Evaluate] for a full decision.
//
// The result is empty for a clean intent. An intent with warnings but no fatal
// problems is structurally valid and can still be evaluated.
func Lint(i *Intent) []Problem {
	problems := i.validateProblems()
	if i == nil {
		return problems
	}
	problems = append(problems, lintWarnings(i)...)
	return problems
}

// lintWarnings returns the advisory problems of a structurally parseable
// intent in a deterministic order.
func lintWarnings(i *Intent) []Problem {
	warnings := make([]Problem, 0, 8)

	// Read-set hygiene: duplicated read declarations are redundant but not
	// dangerous, so they are warnings.
	seenReads := make(map[string]bool, len(i.Reads))
	for _, key := range i.Reads {
		if seenReads[key] {
			warnings = append(warnings, warningProblem("reads",
				fmt.Sprintf("duplicate read key %q", key)))
			continue
		}
		seenReads[key] = true
	}

	readSet := make(map[string]bool, len(i.Reads))
	for _, key := range i.Reads {
		readSet[key] = true
	}

	// Precondition hygiene: every precondition should be declared as a read so
	// that the intent's data dependencies are explicit; duplicates are
	// redundant because preconditions are a set.
	seenPredicates := make(map[Predicate]bool, len(i.Preconditions))
	for idx, predicate := range i.Preconditions {
		if !readSet[predicate.Key] {
			warnings = append(warnings, warningProblem(fmt.Sprintf("preconditions[%d].key", idx),
				fmt.Sprintf("precondition key %q is not part of the declared read-set", predicate.Key)))
		}
		if seenPredicates[predicate] {
			warnings = append(warnings, warningProblem(fmt.Sprintf("preconditions[%d]", idx),
				fmt.Sprintf("duplicate precondition on key %q is ignored by the canonical form", predicate.Key)))
			continue
		}
		seenPredicates[predicate] = true
	}

	// Effect hygiene: every effect should be inside the declared read-set, and
	// a key should be written once.
	seenEffects := make(map[string]bool, len(i.Effects))
	for idx, effect := range i.Effects {
		if !readSet[effect.Key] {
			warnings = append(warnings, warningProblem(fmt.Sprintf("effects[%d].key", idx),
				fmt.Sprintf("effect key %q is not part of the declared read-set", effect.Key)))
		}
		if seenEffects[effect.Key] {
			warnings = append(warnings, warningProblem(fmt.Sprintf("effects[%d].key", idx),
				fmt.Sprintf("effect key %q is written more than once; the last write wins", effect.Key)))
			continue
		}
		seenEffects[effect.Key] = true
	}

	// Authority hygiene: duplicate requirements are redundant.
	seenMSPs := make(map[string]bool, len(i.Authority.RequiredMSPs))
	for _, msp := range i.Authority.RequiredMSPs {
		if seenMSPs[msp] {
			warnings = append(warnings, warningProblem("authority.requiredMSPs",
				fmt.Sprintf("duplicate required MSP ID %q", msp)))
			continue
		}
		seenMSPs[msp] = true
	}
	seenRoles := make(map[string]bool, len(i.Authority.RequiredRoles))
	for _, role := range i.Authority.RequiredRoles {
		if seenRoles[role] {
			warnings = append(warnings, warningProblem("authority.requiredRoles",
				fmt.Sprintf("duplicate required role %q", role)))
			continue
		}
		seenRoles[role] = true
	}

	// Global hygiene for mutating intents.
	if len(i.Effects) > 0 {
		if len(i.Preconditions) == 0 {
			warnings = append(warnings, warningProblem("preconditions",
				"mutating intent declares no preconditions; its effects are unguarded"))
		}
		if i.Authority.IsZero() {
			warnings = append(warnings, warningProblem("authority",
				"mutating intent declares no authority requirements"))
		}
	}
	return warnings
}
