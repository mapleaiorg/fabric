// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package stateintel

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
)

// DigestPrefix is prepended to every hexadecimal SHA-256 digest produced by
// this package. A digest is rendered as "sha256:<64 lowercase hex characters>".
const DigestPrefix = "sha256:"

// Domain separation labels. They are versioned so that a change to the
// canonical form of a document cannot silently collide with an older digest.
const (
	intentDigestDomain   = "mapleai.stateintel.intent.v1"
	stateDigestDomain    = "mapleai.stateintel.state.v1"
	decisionDigestDomain = "mapleai.stateintel.decision.v1"
)

// Digest is a domain-separated SHA-256 digest of a stateintel document,
// rendered as "sha256:<hex>". The zero value is the empty digest and compares
// unequal to every computed digest.
type Digest string

// String returns the digest in "sha256:<hex>" form.
func (d Digest) String() string { return string(d) }

// IsZero reports whether d is the empty, unset digest.
func (d Digest) IsZero() bool { return d == "" }

// Hex returns the hexadecimal portion of the digest, or "" when d is not a
// well-formed digest produced by this package.
func (d Digest) Hex() string {
	s := string(d)
	if !strings.HasPrefix(s, DigestPrefix) {
		return ""
	}
	return strings.TrimPrefix(s, DigestPrefix)
}

// Short returns a display-friendly form of the digest: the prefix and the
// first 12 hexadecimal characters, followed by an ellipsis. It is suitable for
// tables and logs, never for verification.
func (d Digest) Short() string {
	hexPart := d.Hex()
	if hexPart == "" {
		return string(d)
	}
	const keep = 12
	if len(hexPart) > keep {
		hexPart = hexPart[:keep]
	}
	return DigestPrefix + hexPart + "…"
}

// newDigest computes the domain-separated SHA-256 digest of payload. The domain
// and the payload are separated by a NUL byte, which cannot occur in the
// canonical JSON payload because encoding/json escapes control characters.
func newDigest(domain string, payload []byte) Digest {
	h := sha256.New()
	h.Write([]byte(domain))
	h.Write([]byte{0})
	h.Write(payload)
	return Digest(DigestPrefix + hex.EncodeToString(h.Sum(nil)))
}

// canonicalJSON renders v as canonical JSON: compact, UTF-8, HTML escaping
// disabled, struct fields in declaration order and map keys sorted
// lexicographically (encoding/json sorts map keys). The trailing newline added
// by json.Encoder is removed so that the output is a pure JSON value.
func canonicalJSON(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte{'\n'}), nil
}

// stateCanonical is the canonical form of a state snapshot. It exists so that
// nil and empty key maps render identically.
type stateCanonical struct {
	Channel string            `json:"channel"`
	Keys    map[string]string `json:"keys"`
}

// CanonicalJSON returns the canonical JSON encoding of the snapshot. The
// snapshot must be valid.
func (s *StateSnapshot) CanonicalJSON() ([]byte, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}
	keys := s.Keys
	if keys == nil {
		keys = map[string]string{}
	}
	return canonicalJSON(stateCanonical{Channel: s.Channel, Keys: keys})
}

// Digest returns the domain-separated SHA-256 digest of the snapshot. The
// digest covers the channel name and the full key/value state, and is
// independent of the order in which keys appear in the input document.
func (s *StateSnapshot) Digest() (Digest, error) {
	payload, err := s.CanonicalJSON()
	if err != nil {
		return "", err
	}
	return newDigest(stateDigestDomain, payload), nil
}

// CanonicalJSON returns the canonical JSON encoding of the normalized intent.
// Two intents that differ only in the order of their reads, preconditions,
// required MSP IDs or required roles produce identical canonical JSON. The
// intent must be valid and must not be nil.
func (i *Intent) CanonicalJSON() ([]byte, error) {
	if i == nil {
		return nil, &ValidationError{Problems: []Problem{
			fatalProblem("intent", "intent must not be nil"),
		}}
	}
	if err := i.Validate(); err != nil {
		return nil, err
	}
	return canonicalJSON(i.Normalize())
}

// Digest returns the domain-separated SHA-256 digest of the normalized intent.
// This is the audit address of the intent: it is stable across JSON/YAML
// formatting and across reordering of the semantically unordered fields. The
// digest deliberately excludes any evaluation context, so it can be computed
// before, during and after evaluation. The intent must be valid.
func (i *Intent) Digest() (Digest, error) {
	payload, err := i.CanonicalJSON()
	if err != nil {
		return "", err
	}
	return newDigest(intentDigestDomain, payload), nil
}

// decisionCanonical is the canonical form of a decision. EvaluatedAt is
// deliberately absent: a timestamp is not part of a decision's identity and
// must never perturb the digest.
type decisionCanonical struct {
	IntentID     string   `json:"intentId"`
	Channel      string   `json:"channel"`
	Verdict      Verdict  `json:"verdict"`
	RiskScore    int      `json:"riskScore"`
	Reasons      []Reason `json:"reasons"`
	IntentDigest Digest   `json:"intentDigest"`
	StateDigest  Digest   `json:"stateDigest"`
	ReadSet      []string `json:"readSet,omitempty"`
	Policy       Policy   `json:"policy"`
}

// CanonicalJSON returns the canonical JSON encoding of the decision. It
// includes the ordered reasons and the effective policy, and excludes the
// optional evaluation timestamp.
func (d *Decision) CanonicalJSON() ([]byte, error) {
	if d == nil {
		return nil, errNilDecision
	}
	reasons := d.Reasons
	if reasons == nil {
		reasons = []Reason{}
	}
	return canonicalJSON(decisionCanonical{
		IntentID:     d.IntentID,
		Channel:      d.Channel,
		Verdict:      d.Verdict,
		RiskScore:    d.RiskScore,
		Reasons:      reasons,
		IntentDigest: d.IntentDigest,
		StateDigest:  d.StateDigest,
		ReadSet:      d.ReadSet,
		Policy:       d.Policy,
	})
}

// Digest returns the domain-separated SHA-256 digest of the decision. It is a
// stable fingerprint of the verdict, the risk score, the ordered reasons and
// the effective policy, and is independent of the evaluation timestamp.
func (d *Decision) Digest() (Digest, error) {
	payload, err := d.CanonicalJSON()
	if err != nil {
		return "", err
	}
	return newDigest(decisionDigestDomain, payload), nil
}
