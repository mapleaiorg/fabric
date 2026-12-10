// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package stateintel

import (
	"fmt"
)

// StateSnapshot is an immutable, in-memory view of a channel's world state at a
// single point in time. It is supplied by the caller: this package never
// queries a peer or a ledger.
//
// The snapshot channel must match the intent channel; a mismatch is a fatal
// finding. Keys and values are treated as opaque strings, matching the byte
// semantics of a Fabric key/value world state.
type StateSnapshot struct {
	// Channel is the channel the snapshot was taken from.
	Channel string `json:"channel" yaml:"channel"`
	// Keys maps ledger keys to their (opaque) values.
	Keys map[string]string `json:"keys" yaml:"keys"`
}

// NewState returns a snapshot of channel with a copy of keys. Passing a nil
// keys map yields an empty snapshot.
func NewState(channel string, keys map[string]string) *StateSnapshot {
	return &StateSnapshot{Channel: channel, Keys: copyStringMap(keys)}
}

// Lookup returns the value stored under key and whether the key is present. A
// nil snapshot behaves like an empty snapshot.
func (s *StateSnapshot) Lookup(key string) (string, bool) {
	if s == nil {
		return "", false
	}
	value, ok := s.Keys[key]
	return value, ok
}

// KeyNames returns the snapshot's keys in ascending order.
func (s *StateSnapshot) KeyNames() []string {
	if s == nil {
		return nil
	}
	return sortedMapKeys(s.Keys)
}

// Validate checks that the snapshot is structurally usable: a non-empty,
// printable channel name and printable UTF-8 keys. The empty snapshot (no
// keys) is valid.
func (s *StateSnapshot) Validate() error {
	if s == nil {
		return &ValidationError{Problems: []Problem{
			fatalProblem("state", "state snapshot must not be nil"),
		}}
	}
	probs := make([]Problem, 0, 2)
	if !isToken(s.Channel) {
		probs = append(probs, fatalProblem("channel",
			"state snapshot channel is required and must be a printable UTF-8 string without whitespace"))
	}
	for _, key := range sortedMapKeys(s.Keys) {
		if !isStateKey(key) {
			probs = append(probs, fatalProblem("keys", fmt.Sprintf(
				"state key %q must be a non-empty printable UTF-8 string", key)))
		}
	}
	if len(probs) > 0 {
		return &ValidationError{Problems: probs}
	}
	return nil
}
