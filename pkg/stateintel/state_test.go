// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package stateintel

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewStateCopiesMap(t *testing.T) {
	keys := map[string]string{"a": "1"}
	state := NewState("supplychain", keys)
	keys["a"] = "mutated"
	value, ok := state.Lookup("a")
	require.True(t, ok)
	require.Equal(t, "1", value)

	empty := NewState("supplychain", nil)
	require.Nil(t, empty.Keys)
	require.Empty(t, empty.KeyNames())
}

func TestStateLookupAndKeyNames(t *testing.T) {
	state := NewState("supplychain", map[string]string{"b": "2", "a": "1"})
	require.Equal(t, []string{"a", "b"}, state.KeyNames())
	value, ok := state.Lookup("a")
	require.True(t, ok)
	require.Equal(t, "1", value)
	_, ok = state.Lookup("missing")
	require.False(t, ok)

	var nilState *StateSnapshot
	_, ok = nilState.Lookup("a")
	require.False(t, ok)
	require.Nil(t, nilState.KeyNames())
}

func TestStateValidate(t *testing.T) {
	testCases := []struct {
		name      string
		state     *StateSnapshot
		wantField string
		wantErr   bool
	}{
		{"valid", NewState("supplychain", map[string]string{"a": "1"}), "", false},
		{"valid empty state", NewState("supplychain", nil), "", false},
		{"nil state", nil, "state", true},
		{"missing channel", &StateSnapshot{Keys: map[string]string{"a": "1"}}, "channel", true},
		{"channel with whitespace", NewState("supply chain", nil), "channel", true},
		{"invalid key", NewState("supplychain", map[string]string{"bad\x00key": "1"}), "keys", true},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.state.Validate()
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

func TestStateDigestStability(t *testing.T) {
	first := NewState("supplychain", map[string]string{"a": "1", "b": "2", "c": "3"})
	second := NewState("supplychain", map[string]string{"c": "3", "a": "1", "b": "2"})
	firstDigest, err := first.Digest()
	require.NoError(t, err)
	secondDigest, err := second.Digest()
	require.NoError(t, err)
	require.Equal(t, firstDigest, secondDigest)
	require.Len(t, firstDigest.Hex(), 64)
	require.False(t, firstDigest.IsZero())

	// A different channel or a different value changes the digest.
	otherChannel := NewState("otherchannel", map[string]string{"a": "1", "b": "2", "c": "3"})
	otherChannelDigest, err := otherChannel.Digest()
	require.NoError(t, err)
	require.NotEqual(t, firstDigest, otherChannelDigest)

	changedValue := NewState("supplychain", map[string]string{"a": "9", "b": "2", "c": "3"})
	changedValueDigest, err := changedValue.Digest()
	require.NoError(t, err)
	require.NotEqual(t, firstDigest, changedValueDigest)

	// nil and empty key maps canonicalize identically.
	nilKeys := &StateSnapshot{Channel: "supplychain"}
	emptyKeys := &StateSnapshot{Channel: "supplychain", Keys: map[string]string{}}
	nilDigest, err := nilKeys.Digest()
	require.NoError(t, err)
	emptyDigest, err := emptyKeys.Digest()
	require.NoError(t, err)
	require.Equal(t, nilDigest, emptyDigest)
}

func TestStateDigestKnownVector(t *testing.T) {
	state := NewState("ch", map[string]string{"b": "2", "a": "1"})
	canonical, err := state.CanonicalJSON()
	require.NoError(t, err)
	require.JSONEq(t, `{"channel":"ch","keys":{"a":"1","b":"2"}}`, string(canonical))
	digest, err := state.Digest()
	require.NoError(t, err)
	require.Equal(t, Digest("sha256:12de030851a63cbb5d2c8b1ffcbb54f800916e8851164632e68c525856a9d8b3"), digest)
}

func TestStateCanonicalJSONRequiresValidState(t *testing.T) {
	_, err := (&StateSnapshot{}).CanonicalJSON()
	require.Error(t, err)
	_, err = (*StateSnapshot)(nil).CanonicalJSON()
	require.Error(t, err)
}
