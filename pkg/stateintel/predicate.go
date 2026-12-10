// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package stateintel

import (
	"errors"
	"fmt"
	"math/big"
	"regexp"
)

// Op identifies the comparison performed by a [Predicate] over a ledger value.
//
// Values in the state snapshot are opaque byte strings. The string operators
// "=" and "!=" compare them byte for byte; the numeric operators compare them
// as exact decimal numbers; "exists" and "absent" test for key presence. There
// is no floating-point arithmetic anywhere in the comparison path, so results
// are exact and platform independent.
type Op string

// Supported predicate operators.
const (
	// OpEquals tests byte-for-byte equality with Predicate.Value.
	OpEquals Op = "="
	// OpNotEquals tests byte-for-byte inequality with Predicate.Value.
	OpNotEquals Op = "!="
	// OpExists tests that the key is present in the snapshot.
	OpExists Op = "exists"
	// OpAbsent tests that the key is absent from the snapshot.
	OpAbsent Op = "absent"
	// OpGreaterThan tests that the state value is numerically greater than
	// Predicate.Value.
	OpGreaterThan Op = ">"
	// OpGreaterOrEqual tests that the state value is numerically greater than
	// or equal to Predicate.Value.
	OpGreaterOrEqual Op = ">="
	// OpLessThan tests that the state value is numerically less than
	// Predicate.Value.
	OpLessThan Op = "<"
	// OpLessOrEqual tests that the state value is numerically less than or
	// equal to Predicate.Value.
	OpLessOrEqual Op = "<="
)

// Sentinel errors returned (wrapped) by [Predicate.Evaluate].
var (
	// ErrMissingState indicates that a predicate references a key that is not
	// present in the state snapshot.
	ErrMissingState = errors.New("stateintel: state key is missing")
	// ErrNotNumeric indicates that a numeric comparison operand is not a
	// decimal number.
	ErrNotNumeric = errors.New("stateintel: comparison operand is not a decimal number")
)

// IsValid reports whether o is one of the supported operators.
func (o Op) IsValid() bool {
	switch o {
	case OpEquals, OpNotEquals, OpExists, OpAbsent,
		OpGreaterThan, OpGreaterOrEqual, OpLessThan, OpLessOrEqual:
		return true
	}
	return false
}

// IsNumeric reports whether o compares its operands as numbers.
func (o Op) IsNumeric() bool {
	switch o {
	case OpGreaterThan, OpGreaterOrEqual, OpLessThan, OpLessOrEqual:
		return true
	}
	return false
}

// requiresValue reports whether o needs a non-empty Predicate.Value. All
// operators except "exists" and "absent" do.
func (o Op) requiresValue() bool {
	return o != OpExists && o != OpAbsent
}

// String returns the operator token, for example ">=".
func (o Op) String() string { return string(o) }

// decimalPattern matches the decimal literals accepted by numeric predicates:
// an optional sign, an integer part with an optional fraction (or a bare
// fraction), and an optional power-of-ten exponent. Fractions, hexadecimal
// floats and digit separators are rejected so that evaluation semantics do not
// depend on the exact numeric syntax accepted by big.Rat.
var decimalPattern = regexp.MustCompile(`^[+-]?(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][+-]?\d+)?$`)

// parseDecimal parses a decimal literal into an exact rational number. It
// reports false for anything that is not a plain decimal literal.
func parseDecimal(s string) (*big.Rat, bool) {
	if !decimalPattern.MatchString(s) {
		return nil, false
	}
	rat, ok := new(big.Rat).SetString(s)
	if !ok {
		return nil, false
	}
	return rat, true
}

// Predicate is a precondition over a single ledger key. It is evaluated against
// a state snapshot before any effect of an intent is considered.
type Predicate struct {
	// Key is the ledger key the predicate reads.
	Key string `json:"key" yaml:"key"`
	// Op is the comparison operator.
	Op Op `json:"op" yaml:"op"`
	// Value is the right-hand operand. It must be empty for "exists" and
	// "absent", and must be a decimal literal for numeric operators.
	Value string `json:"value,omitempty" yaml:"value,omitempty"`
}

// Validate reports structural problems with the predicate as a
// [*ValidationError]. It does not evaluate the predicate.
func (p Predicate) Validate() error {
	probs := make([]Problem, 0, 3)
	if !isStateKey(p.Key) {
		probs = append(probs, fatalProblem("key", "predicate key is required and must be a printable UTF-8 string"))
	}
	if !p.Op.IsValid() {
		probs = append(probs, fatalProblem("op", fmt.Sprintf(
			"unsupported predicate operator %q (supported: =, !=, exists, absent, >, >=, <, <=)", string(p.Op))))
	} else if p.Op.requiresValue() {
		if p.Op.IsNumeric() {
			if p.Value == "" {
				probs = append(probs, fatalProblem("value", fmt.Sprintf(
					"numeric predicate operator %q requires a decimal value", p.Op)))
			} else if _, ok := parseDecimal(p.Value); !ok {
				probs = append(probs, fatalProblem("value", fmt.Sprintf(
					"value %q is not a decimal number", p.Value)))
			}
		}
	} else if p.Value != "" {
		probs = append(probs, fatalProblem("value", fmt.Sprintf(
			"predicate operator %q must not carry a value", p.Op)))
	}
	if len(probs) > 0 {
		return &ValidationError{Problems: probs}
	}
	return nil
}

// Evaluate applies the predicate to state and reports whether it holds. It
// returns an error wrapping [ErrMissingState] when the key is absent (except
// for "absent", which matches an absent key), or [ErrNotNumeric] when a numeric
// comparison operand is not a decimal number. A nil state is treated as an
// empty state.
func (p Predicate) Evaluate(state *StateSnapshot) (bool, error) {
	result := evaluatePredicate(p, state)
	if result.err != nil {
		return false, result.err
	}
	return result.matched, nil
}

// predicateResult is the internal outcome of a predicate evaluation. It keeps
// the observed value so that reason messages can quote it without re-reading
// the snapshot.
type predicateResult struct {
	matched bool
	present bool
	actual  string
	err     error
}

// evaluatePredicate applies p to state and returns an unmatched result with an
// error for missing state and non-numeric operands. The caller distinguishes
// the two error cases with errors.Is.
func evaluatePredicate(p Predicate, state *StateSnapshot) predicateResult {
	var actual string
	var present bool
	if state != nil {
		actual, present = state.Lookup(p.Key)
	}
	switch p.Op {
	case OpExists:
		return predicateResult{matched: present, present: present, actual: actual}
	case OpAbsent:
		return predicateResult{matched: !present, present: present, actual: actual}
	}
	if !present {
		return predicateResult{err: fmt.Errorf("%w: key %q", ErrMissingState, p.Key)}
	}
	switch p.Op {
	case OpEquals:
		return predicateResult{matched: actual == p.Value, present: true, actual: actual}
	case OpNotEquals:
		return predicateResult{matched: actual != p.Value, present: true, actual: actual}
	}

	want, ok := parseDecimal(p.Value)
	if !ok {
		return predicateResult{err: fmt.Errorf("%w: predicate value %q for key %q",
			ErrNotNumeric, p.Value, p.Key)}
	}
	got, ok := parseDecimal(actual)
	if !ok {
		return predicateResult{err: fmt.Errorf("%w: state value %q for key %q",
			ErrNotNumeric, actual, p.Key)}
	}
	cmp := got.Cmp(want)
	var matched bool
	switch p.Op {
	case OpGreaterThan:
		matched = cmp > 0
	case OpGreaterOrEqual:
		matched = cmp >= 0
	case OpLessThan:
		matched = cmp < 0
	case OpLessOrEqual:
		matched = cmp <= 0
	default:
		return predicateResult{err: fmt.Errorf("stateintel: unsupported predicate operator %q", p.Op)}
	}
	return predicateResult{matched: matched, present: true, actual: actual}
}
