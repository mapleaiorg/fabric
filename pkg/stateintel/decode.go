// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package stateintel

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	yaml "go.yaml.in/yaml/v4"
)

// Format identifies the serialization format of a stateintel document.
type Format string

// Supported document formats.
const (
	// FormatJSON is JSON input, detected by a leading '{' or '['.
	FormatJSON Format = "json"
	// FormatYAML is YAML input, the fallback when the document is not JSON.
	FormatYAML Format = "yaml"
)

// String returns the format name.
func (f Format) String() string { return string(f) }

// DetectFormat reports the serialization format of data. Only the first
// non-whitespace byte is inspected: '{' and '[' indicate JSON, everything else
// is treated as YAML (which is a JSON superset, so JSON documents remain
// readable if detection ever changes).
func DetectFormat(data []byte) Format {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) > 0 && (trimmed[0] == '{' || trimmed[0] == '[') {
		return FormatJSON
	}
	return FormatYAML
}

// decodeStrict decodes data into out, rejecting unknown fields and trailing
// documents. JSON input uses encoding/json with DisallowUnknownFields; YAML
// input uses go.yaml.in/yaml/v4 with strict known-field checking.
func decodeStrict(data []byte, out any) error {
	if len(bytes.TrimSpace(data)) == 0 {
		return errors.New("stateintel: document is empty")
	}
	if DetectFormat(data) == FormatJSON {
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(out); err != nil {
			return fmt.Errorf("stateintel: decode json: %w", err)
		}
		var trailing json.RawMessage
		if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
			if err != nil {
				return fmt.Errorf("stateintel: decode json: %w", err)
			}
			return errors.New("stateintel: decode json: unexpected trailing document")
		}
		return nil
	}
	if err := yaml.Load(data, out, yaml.WithKnownFields(), yaml.WithSingleDocument()); err != nil {
		return fmt.Errorf("stateintel: decode yaml: %w", err)
	}
	return nil
}

// DecodeIntent decodes a JSON or YAML [Intent] document. Unknown fields are
// rejected so that a typo in a security-relevant field cannot be silently
// ignored. Decoding does not validate the intent; call [Intent.Validate] or
// [Lint] for a complete structural report, or [Evaluator.Evaluate], which
// validates on the way in.
func DecodeIntent(data []byte) (*Intent, error) {
	var intent Intent
	if err := decodeStrict(data, &intent); err != nil {
		return nil, err
	}
	return &intent, nil
}

// DecodeState decodes a JSON or YAML [StateSnapshot] document. The document
// must contain a channel name and a keys mapping:
//
//	channel: supplychain
//	keys:
//	  asset:A.owner: alice
//
// Unknown fields are rejected. Decoding does not validate the snapshot; call
// [StateSnapshot.Validate] or [Evaluator.Evaluate].
func DecodeState(data []byte) (*StateSnapshot, error) {
	var snapshot StateSnapshot
	if err := decodeStrict(data, &snapshot); err != nil {
		return nil, err
	}
	return &snapshot, nil
}

// DecodeSigners decodes JSON or YAML authority evidence. Two document shapes
// are accepted: a [SignerSet] object with a top-level "signers" key, and a bare
// sequence of signers. Unknown fields are rejected and every signer is
// validated.
func DecodeSigners(data []byte) ([]Signer, error) {
	var set SignerSet
	if err := decodeStrict(data, &set); err == nil {
		if err := validateSigners(set.Signers); err != nil {
			return nil, err
		}
		return set.Signers, nil
	}

	var signers []Signer
	if err := decodeStrict(data, &signers); err != nil {
		return nil, fmt.Errorf(
			"stateintel: authority evidence must be a signers document or a signer sequence: %w", err)
	}
	if err := validateSigners(signers); err != nil {
		return nil, err
	}
	return signers, nil
}
