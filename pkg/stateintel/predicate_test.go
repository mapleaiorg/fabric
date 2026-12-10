// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package stateintel

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOpProperties(t *testing.T) {
	testCases := []struct {
		op        Op
		valid     bool
		numeric   bool
		needsVal  bool
		wantToken string
	}{
		{OpEquals, true, false, true, "="},
		{OpNotEquals, true, false, true, "!="},
		{OpExists, true, false, false, "exists"},
		{OpAbsent, true, false, false, "absent"},
		{OpGreaterThan, true, true, true, ">"},
		{OpGreaterOrEqual, true, true, true, ">="},
		{OpLessThan, true, true, true, "<"},
		{OpLessOrEqual, true, true, true, "<="},
		{"~=", false, false, true, "~="},
		{"", false, false, true, ""},
	}
	for _, tc := range testCases {
		t.Run(tc.wantToken, func(t *testing.T) {
			require.Equal(t, tc.valid, tc.op.IsValid())
			require.Equal(t, tc.numeric, tc.op.IsNumeric())
			require.Equal(t, tc.needsVal, tc.op.requiresValue())
			require.Equal(t, tc.wantToken, tc.op.String())
		})
	}
}

func TestParseDecimal(t *testing.T) {
	valid := []string{"0", "1", "-1", "+3", "1.5", "-1.5", ".5", "3.", "1e3", "-2.5E-2"}
	for _, input := range valid {
		t.Run("valid/"+input, func(t *testing.T) {
			rat, ok := parseDecimal(input)
			require.True(t, ok)
			require.NotNil(t, rat)
		})
	}
	invalid := []string{"", " 1", "1 ", "1/2", "0x1p2", "1_000", "Inf", "NaN", "three", "1.2.3"}
	for _, input := range invalid {
		t.Run("invalid/"+input, func(t *testing.T) {
			_, ok := parseDecimal(input)
			require.False(t, ok)
		})
	}
}

func TestPredicateEvaluate(t *testing.T) {
	state := NewState("supplychain", map[string]string{
		"owner":    "alice",
		"version":  "3",
		"big":      "123456789012345678901234567890",
		"negative": "-2.5",
		"exponent": "1e3",
		"empty":    "",
	})

	testCases := []struct {
		name      string
		predicate Predicate
		wantMatch bool
		wantErr   error
	}{
		{"equals match", Predicate{Key: "owner", Op: OpEquals, Value: "alice"}, true, nil},
		{"equals mismatch", Predicate{Key: "owner", Op: OpEquals, Value: "bob"}, false, nil},
		{"equals empty value", Predicate{Key: "empty", Op: OpEquals, Value: ""}, true, nil},
		{"not equals match", Predicate{Key: "owner", Op: OpNotEquals, Value: "bob"}, true, nil},
		{"not equals mismatch", Predicate{Key: "owner", Op: OpNotEquals, Value: "alice"}, false, nil},
		{"exists present", Predicate{Key: "owner", Op: OpExists}, true, nil},
		{"exists absent", Predicate{Key: "missing", Op: OpExists}, false, nil},
		{"absent on missing", Predicate{Key: "missing", Op: OpAbsent}, true, nil},
		{"absent on present", Predicate{Key: "owner", Op: OpAbsent}, false, nil},
		{"equals missing state", Predicate{Key: "missing", Op: OpEquals, Value: "x"}, false, ErrMissingState},
		{"exists semantics ignore value", Predicate{Key: "owner", Op: OpExists}, true, nil},
		{"numeric greater", Predicate{Key: "version", Op: OpGreaterThan, Value: "2"}, true, nil},
		{"numeric greater false", Predicate{Key: "version", Op: OpGreaterThan, Value: "3"}, false, nil},
		{"numeric greater or equal", Predicate{Key: "version", Op: OpGreaterOrEqual, Value: "3"}, true, nil},
		{"numeric less", Predicate{Key: "version", Op: OpLessThan, Value: "4"}, true, nil},
		{"numeric less false", Predicate{Key: "version", Op: OpLessThan, Value: "3"}, false, nil},
		{"numeric less or equal", Predicate{Key: "version", Op: OpLessOrEqual, Value: "3"}, true, nil},
		{"numeric decimal", Predicate{Key: "negative", Op: OpGreaterThan, Value: "-3"}, true, nil},
		{"numeric exact big", Predicate{Key: "big", Op: OpGreaterThan, Value: "123456789012345678901234567889"}, true, nil},
		{"numeric exponent state", Predicate{Key: "exponent", Op: OpGreaterOrEqual, Value: "1000"}, true, nil},
		{"numeric non-numeric state", Predicate{Key: "owner", Op: OpGreaterThan, Value: "1"}, false, ErrNotNumeric},
		{"numeric non-numeric operand", Predicate{Key: "version", Op: OpLessThan, Value: "three"}, false, ErrNotNumeric},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			matched, err := tc.predicate.Evaluate(state)
			require.Equal(t, tc.wantMatch, matched)
			if tc.wantErr == nil {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestPredicateEvaluateNilState(t *testing.T) {
	var state *StateSnapshot
	matched, err := (Predicate{Key: "owner", Op: OpAbsent}).Evaluate(state)
	require.NoError(t, err)
	require.True(t, matched)

	matched, err = (Predicate{Key: "owner", Op: OpExists}).Evaluate(state)
	require.NoError(t, err)
	require.False(t, matched)

	_, err = (Predicate{Key: "owner", Op: OpEquals, Value: "alice"}).Evaluate(state)
	require.ErrorIs(t, err, ErrMissingState)
}

func TestPredicateValidate(t *testing.T) {
	testCases := []struct {
		name      string
		predicate Predicate
		wantField string
		wantErr   bool
	}{
		{"valid equals", Predicate{Key: "k", Op: OpEquals, Value: "v"}, "", false},
		{"valid equals empty value", Predicate{Key: "k", Op: OpEquals, Value: ""}, "", false},
		{"valid exists", Predicate{Key: "k", Op: OpExists}, "", false},
		{"valid absent", Predicate{Key: "k", Op: OpAbsent}, "", false},
		{"valid numeric", Predicate{Key: "k", Op: OpGreaterThan, Value: "1.5"}, "", false},
		{"missing key", Predicate{Op: OpEquals, Value: "v"}, "key", true},
		{"empty op", Predicate{Key: "k"}, "op", true},
		{"unknown op", Predicate{Key: "k", Op: "~=", Value: "v"}, "op", true},
		{"exists with value", Predicate{Key: "k", Op: OpExists, Value: "v"}, "value", true},
		{"absent with value", Predicate{Key: "k", Op: OpAbsent, Value: "v"}, "value", true},
		{"numeric missing value", Predicate{Key: "k", Op: OpGreaterThan}, "value", true},
		{"numeric non-numeric value", Predicate{Key: "k", Op: OpGreaterThan, Value: "x"}, "value", true},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.predicate.Validate()
			if !tc.wantErr {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			var validationErr *ValidationError
			require.ErrorAs(t, err, &validationErr)
			require.True(t, validationErr.HasFatal())
			require.Equal(t, tc.wantField, validationErr.Problems[0].Field)
		})
	}
}

func TestPredicateValidateAggregates(t *testing.T) {
	err := (Predicate{Op: "~="}).Validate()
	var validationErr *ValidationError
	require.ErrorAs(t, err, &validationErr)
	require.Len(t, validationErr.Problems, 2)
	require.Equal(t, "key", validationErr.Problems[0].Field)
	require.Equal(t, "op", validationErr.Problems[1].Field)
}

func TestPredicateStringHelpers(t *testing.T) {
	require.Equal(t, `"asset:A.version" >= "3"`, formatPredicate(
		Predicate{Key: "asset:A.version", Op: OpGreaterOrEqual, Value: "3"}))
	require.Equal(t, `"asset:A.escrow" absent`, formatPredicate(
		Predicate{Key: "asset:A.escrow", Op: OpAbsent}))
	require.Equal(t, "absent", observedValue(predicateResult{present: false}))
	require.Equal(t, `"alice"`, observedValue(predicateResult{present: true, actual: "alice"}))
	require.Equal(t, `expected operand "x" is not a decimal number`,
		numericIssue(Predicate{Key: "k", Op: OpGreaterThan, Value: "x"}, predicateResult{actual: "1"}))
	require.Equal(t, `state value "x" is not a decimal number`,
		numericIssue(Predicate{Key: "k", Op: OpGreaterThan, Value: "1"}, predicateResult{actual: "x"}))
}

func TestPackageErrorFormatting(t *testing.T) {
	require.Equal(t, "stateintel: validation failed", (*ValidationError)(nil).Error())
	require.Equal(t, "stateintel: validation failed", (&ValidationError{}).Error())
	require.False(t, (*ValidationError)(nil).HasFatal())
	require.True(t, (&ValidationError{Problems: []Problem{fatalProblem("f", "m")}}).HasFatal())
	require.False(t, (&ValidationError{Problems: []Problem{warningProblem("f", "m")}}).HasFatal())

	err := &ValidationError{Problems: []Problem{
		fatalProblem("id", "id is required"),
		fatalProblem("channel", "channel is required"),
	}}
	require.Equal(t,
		"stateintel: validation failed (2 problem(s)): FATAL id: id is required; FATAL channel: channel is required",
		err.Error())

	require.Equal(t, "FATAL preconditions[0].op: bad", Problem{
		Severity: SeverityFatal, Field: "preconditions[0].op", Message: "bad",
	}.String())

	// A non-ValidationError is surfaced as a fatal problem instead of being dropped.
	problems := appendFieldProblems(nil, "authority", errors.New("boom"))
	require.Len(t, problems, 1)
	require.Equal(t, "authority", problems[0].Field)
	require.Equal(t, "boom", problems[0].Message)
}
