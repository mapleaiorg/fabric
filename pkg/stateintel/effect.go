// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package stateintel

import (
	"fmt"
)

// EffectOp identifies the kind of mutation an [Effect] proposes.
type EffectOp string

// Supported effect operations.
const (
	// EffectSet proposes writing Value to the effect key.
	EffectSet EffectOp = "set"
	// EffectDelete proposes deleting the effect key.
	EffectDelete EffectOp = "delete"
)

// IsValid reports whether o is a supported effect operation.
func (o EffectOp) IsValid() bool {
	return o == EffectSet || o == EffectDelete
}

// String returns the operation token, for example "delete".
func (o EffectOp) String() string { return string(o) }

// Effect is a single proposed mutation of the shared state. Effects are
// declarative: this package validates and explains them but never applies them.
// Effect order is significant because it is the order in which a caller should
// apply them; the last write to a key wins.
type Effect struct {
	// Op is "set" or "delete".
	Op EffectOp `json:"op" yaml:"op"`
	// Key is the ledger key to mutate.
	Key string `json:"key" yaml:"key"`
	// Value is the value to write for a "set" effect. It must be empty for a
	// "delete" effect. An empty value is a legitimate value to write.
	Value string `json:"value,omitempty" yaml:"value,omitempty"`
}

// Validate reports structural problems with the effect as a
// [*ValidationError]. It does not apply the effect.
func (e Effect) Validate() error {
	probs := make([]Problem, 0, 2)
	if !e.Op.IsValid() {
		probs = append(probs, fatalProblem("op", fmt.Sprintf(
			"unsupported effect operation %q (supported: set, delete)", string(e.Op))))
	}
	if !isStateKey(e.Key) {
		probs = append(probs, fatalProblem("key", "effect key is required and must be a printable UTF-8 string"))
	}
	if e.Op == EffectDelete && e.Value != "" {
		probs = append(probs, fatalProblem("value", fmt.Sprintf(
			"delete effect on key %q must not carry a value", e.Key)))
	}
	if len(probs) > 0 {
		return &ValidationError{Problems: probs}
	}
	return nil
}
