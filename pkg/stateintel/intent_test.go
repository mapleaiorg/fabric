// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package stateintel

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// validIntent returns a minimal valid intent. Callers mutate the copy they get.
func validIntent() *Intent {
	return &Intent{
		ID:        "intent-1",
		Channel:   "supplychain",
		Chaincode: "assetcc",
		Function:  "TransferAsset",
		Reads:     []string{"asset:A.owner"},
		Authority: Authority{RequiredMSPs: []string{"Org1MSP"}},
		Preconditions: []Predicate{
			{Key: "asset:A.owner", Op: OpEquals, Value: "alice"},
		},
		Effects: []Effect{
			{Op: EffectSet, Key: "asset:A.owner", Value: "bob"},
		},
	}
}

func TestIntentNormalize(t *testing.T) {
	original := &Intent{
		ID:        "intent-1",
		Channel:   "supplychain",
		Chaincode: "assetcc",
		Function:  "TransferAsset",
		Args:      []string{"asset:A", "alice", "bob"},
		Reads:     []string{"b", "a", "a"},
		Authority: Authority{
			RequiredMSPs:  []string{"Org2MSP", "Org1MSP", "Org1MSP"},
			RequiredRoles: []string{"z", "a"},
			Quorum:        2,
		},
		Preconditions: []Predicate{
			{Key: "b", Op: OpEquals, Value: "2"},
			{Key: "a", Op: OpEquals, Value: "1"},
			{Key: "a", Op: OpEquals, Value: "1"},
		},
		Effects:  []Effect{{Op: EffectSet, Key: "a", Value: "1"}, {Op: EffectSet, Key: "a", Value: "2"}},
		Metadata: map[string]string{"z": "1", "a": "2"},
	}

	normalized := original.Normalize()
	require.Equal(t, APIVersion, normalized.APIVersion)
	require.Equal(t, []string{"a", "b"}, normalized.Reads)
	require.Equal(t, []string{"Org1MSP", "Org2MSP"}, normalized.Authority.RequiredMSPs)
	require.Equal(t, []string{"a", "z"}, normalized.Authority.RequiredRoles)
	require.Equal(t, 2, normalized.Authority.Quorum)
	require.Equal(t, []Predicate{
		{Key: "a", Op: OpEquals, Value: "1"},
		{Key: "b", Op: OpEquals, Value: "2"},
	}, normalized.Preconditions)
	require.Equal(t, original.Effects, normalized.Effects, "effect order is significant and must be preserved")
	require.Equal(t, original.Args, normalized.Args)

	// Normalize must deep-copy: mutating the normalized intent must not touch
	// the receiver.
	normalized.Reads[0] = "mutated"
	normalized.Args[0] = "mutated"
	normalized.Metadata["a"] = "mutated"
	normalized.Effects[0].Value = "mutated"
	require.Equal(t, []string{"b", "a", "a"}, original.Reads)
	require.Equal(t, "asset:A", original.Args[0])
	require.Equal(t, "2", original.Metadata["a"])
	require.Equal(t, "1", original.Effects[0].Value)

	require.Nil(t, (*Intent)(nil).Normalize())
}

func TestIntentReadSetAndReadOnly(t *testing.T) {
	intent := validIntent()
	require.Equal(t, []string{"asset:A.owner"}, intent.ReadSet())
	require.False(t, intent.IsReadOnly())

	intent.Effects = nil
	require.True(t, intent.IsReadOnly())

	var nilIntent *Intent
	require.True(t, nilIntent.IsReadOnly())
	require.Nil(t, nilIntent.ReadSet())
}

func TestIntentValidate(t *testing.T) {
	testCases := []struct {
		name      string
		mutate    func(*Intent)
		wantField string
		wantErr   bool
	}{
		{"valid", func(*Intent) {}, "", false},
		{"valid explicit api version", func(i *Intent) { i.APIVersion = APIVersion }, "", false},
		{"nil intent", nil, "intent", true},
		{"unsupported api version", func(i *Intent) { i.APIVersion = "v2" }, "apiVersion", true},
		{"missing id", func(i *Intent) { i.ID = "" }, "id", true},
		{"id with whitespace", func(i *Intent) { i.ID = "intent 1" }, "id", true},
		{"id too long", func(i *Intent) { i.ID = strings.Repeat("a", maxIntentIDLength+1) }, "id", true},
		{"missing channel", func(i *Intent) { i.Channel = "" }, "channel", true},
		{"missing chaincode", func(i *Intent) { i.Chaincode = "" }, "chaincode", true},
		{"missing function", func(i *Intent) { i.Function = "" }, "function", true},
		{"invalid read key", func(i *Intent) { i.Reads = []string{"bad\x00key"} }, "reads[0]", true},
		{"invalid precondition", func(i *Intent) {
			i.Preconditions = []Predicate{{Key: "k", Op: "~="}}
		}, "preconditions[0].op", true},
		{"invalid effect", func(i *Intent) { i.Effects = []Effect{{Op: EffectDelete, Key: "k", Value: "v"}} }, "effects[0].value", true},
		{"invalid authority quorum", func(i *Intent) { i.Authority.Quorum = -1 }, "authority.quorum", true},
		{"invalid authority msp", func(i *Intent) { i.Authority.RequiredMSPs = []string{"Org 1 MSP"} }, "authority.requiredMSPs[Org 1 MSP]", true},
		{"invalid metadata key", func(i *Intent) { i.Metadata = map[string]string{"bad key": "v"} }, `metadata["bad key"]`, true},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var intent *Intent
			if tc.mutate == nil {
				intent = nil
			} else {
				intent = validIntent()
				tc.mutate(intent)
			}
			err := intent.Validate()
			if !tc.wantErr {
				require.NoError(t, err)
				return
			}
			var validationErr *ValidationError
			require.ErrorAs(t, err, &validationErr)
			require.True(t, validationErr.HasFatal())
			found := false
			for _, problem := range validationErr.Problems {
				if problem.Field == tc.wantField {
					found = true
				}
			}
			require.True(t, found, "expected a problem on field %q, got %v", tc.wantField, validationErr.Problems)
		})
	}
}

func TestIntentValidateProblemOrder(t *testing.T) {
	intent := &Intent{
		Chaincode: "",
		Function:  "",
		Preconditions: []Predicate{
			{Key: "k", Op: "~="},
		},
	}
	var validationErr *ValidationError
	require.ErrorAs(t, intent.Validate(), &validationErr)
	var fields []string
	for _, problem := range validationErr.Problems {
		fields = append(fields, problem.Field)
	}
	require.Equal(t, []string{
		"id",
		"channel",
		"chaincode",
		"function",
		"preconditions[0].op",
	}, fields)
}

func TestIntentValidateAggregatesPreconditionProblems(t *testing.T) {
	intent := validIntent()
	intent.Preconditions = []Predicate{{Op: "~="}}
	var validationErr *ValidationError
	require.ErrorAs(t, intent.Validate(), &validationErr)
	// Both predicate problems are prefixed with the declaration index.
	require.Equal(t, "preconditions[0].key", validationErr.Problems[0].Field)
	require.Equal(t, "preconditions[0].op", validationErr.Problems[1].Field)
}

func TestLint(t *testing.T) {
	t.Run("clean intent has no problems", func(t *testing.T) {
		require.Empty(t, Lint(validIntent()))
	})

	t.Run("nil intent", func(t *testing.T) {
		problems := Lint(nil)
		require.Len(t, problems, 1)
		require.Equal(t, SeverityFatal, problems[0].Severity)
		require.Equal(t, "intent", problems[0].Field)
	})

	t.Run("missing preconditions and authority", func(t *testing.T) {
		intent := validIntent()
		intent.Preconditions = nil
		intent.Authority = Authority{}
		problems := Lint(intent)
		require.Len(t, problems, 2)
		require.Equal(t, "preconditions", problems[0].Field)
		require.Equal(t, "authority", problems[1].Field)
		require.Equal(t, SeverityWarning, problems[0].Severity)
	})

	t.Run("unscoped and duplicate declarations", func(t *testing.T) {
		intent := validIntent()
		intent.Reads = []string{"asset:A.owner", "asset:A.owner"}
		intent.Preconditions = []Predicate{
			{Key: "asset:A.owner", Op: OpEquals, Value: "alice"},
			{Key: "asset:A.owner", Op: OpEquals, Value: "alice"},
			{Key: "not.declared", Op: OpEquals, Value: "x"},
		}
		intent.Effects = []Effect{
			{Op: EffectSet, Key: "asset:A.owner", Value: "bob"},
			{Op: EffectSet, Key: "asset:A.owner", Value: "carol"},
			{Op: EffectSet, Key: "not.declared", Value: "x"},
		}
		intent.Authority = Authority{
			RequiredMSPs:  []string{"Org1MSP", "Org1MSP"},
			RequiredRoles: []string{"endorser", "endorser"},
		}
		problems := Lint(intent)
		var fields []string
		for _, problem := range problems {
			fields = append(fields, problem.Field)
		}
		require.Equal(t, []string{
			"reads",
			"preconditions[1]",
			"preconditions[2].key",
			"effects[1].key",
			"effects[2].key",
			"authority.requiredMSPs",
			"authority.requiredRoles",
		}, fields)
		for _, problem := range problems {
			require.Equal(t, SeverityWarning, problem.Severity)
		}
	})

	t.Run("fatal problems come before warnings", func(t *testing.T) {
		intent := validIntent()
		intent.ID = ""
		intent.Preconditions = nil
		problems := Lint(intent)
		require.GreaterOrEqual(t, len(problems), 2)
		require.Equal(t, SeverityFatal, problems[0].Severity)
		require.Equal(t, "id", problems[0].Field)
	})
}

func TestIntentCanonicalJSONRequiresValidIntent(t *testing.T) {
	_, err := (*Intent)(nil).CanonicalJSON()
	require.Error(t, err)
	var validationErr *ValidationError
	require.ErrorAs(t, err, &validationErr)

	invalid := validIntent()
	invalid.ID = ""
	_, err = invalid.CanonicalJSON()
	require.Error(t, err)
	require.ErrorAs(t, err, &validationErr)
}
