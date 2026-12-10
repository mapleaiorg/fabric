// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package stateintel

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEffectOpProperties(t *testing.T) {
	require.True(t, EffectSet.IsValid())
	require.True(t, EffectDelete.IsValid())
	require.False(t, EffectOp("write").IsValid())
	require.Equal(t, "set", EffectSet.String())
	require.Equal(t, "delete", EffectDelete.String())
}

func TestEffectValidate(t *testing.T) {
	testCases := []struct {
		name      string
		effect    Effect
		wantField string
		wantErr   bool
	}{
		{"valid set", Effect{Op: EffectSet, Key: "k", Value: "v"}, "", false},
		{"valid set empty value", Effect{Op: EffectSet, Key: "k"}, "", false},
		{"valid delete", Effect{Op: EffectDelete, Key: "k"}, "", false},
		{"unknown op", Effect{Op: "write", Key: "k"}, "op", true},
		{"missing key", Effect{Op: EffectSet}, "key", true},
		{"delete with value", Effect{Op: EffectDelete, Key: "k", Value: "v"}, "value", true},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.effect.Validate()
			if !tc.wantErr {
				require.NoError(t, err)
				return
			}
			var validationErr *ValidationError
			require.ErrorAs(t, err, &validationErr)
			require.Equal(t, tc.wantField, validationErr.Problems[0].Field)
		})
	}
}

func TestEffectValidateAggregates(t *testing.T) {
	err := (Effect{Op: "write"}).Validate()
	var validationErr *ValidationError
	require.ErrorAs(t, err, &validationErr)
	require.Len(t, validationErr.Problems, 2)
	require.Equal(t, "op", validationErr.Problems[0].Field)
	require.Equal(t, "key", validationErr.Problems[1].Field)
}
