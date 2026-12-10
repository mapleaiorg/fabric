// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package stateintel

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDetectFormat(t *testing.T) {
	testCases := []struct {
		name  string
		input string
		want  Format
	}{
		{"json object", `{"id":"x"}`, FormatJSON},
		{"json array", `[1,2,3]`, FormatJSON},
		{"json with leading whitespace", "  \n\t{\"id\":\"x\"}", FormatJSON},
		{"yaml document", "id: x", FormatYAML},
		{"yaml document marker", "---\nid: x", FormatYAML},
		{"empty", "", FormatYAML},
		{"whitespace only", " \n\t ", FormatYAML},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, DetectFormat([]byte(tc.input)))
		})
	}
	require.Equal(t, "json", FormatJSON.String())
	require.Equal(t, "yaml", FormatYAML.String())
}

func TestDecodeIntentSamples(t *testing.T) {
	for _, name := range []string{
		"intent_transfer.yaml",
		"intent_review.yaml",
		"intent_deny.yaml",
		"intent_readonly.json",
	} {
		t.Run(name, func(t *testing.T) {
			intent := decodeTestdataIntent(t, name)
			require.NotEmpty(t, intent.ID)
			require.NotNil(t, intent.Normalize())
		})
	}
}

func TestDecodeIntentDoesNotValidate(t *testing.T) {
	// Decoding is a pure parse: an intent missing required fields decodes
	// successfully and only Validate/Lint report the schema problems.
	intent, err := DecodeIntent([]byte("id: incomplete\n"))
	require.NoError(t, err)
	require.Equal(t, "incomplete", intent.ID)
	var validationErr *ValidationError
	require.ErrorAs(t, intent.Validate(), &validationErr)
}

func TestDecodeIntentRejectsUnknownFields(t *testing.T) {
	t.Run("yaml", func(t *testing.T) {
		_, err := DecodeIntent([]byte("id: x\nchannel: ch\nchaincode: cc\nfunction: f\nexploit: true\n"))
		require.Error(t, err)
		require.Contains(t, err.Error(), "exploit")
	})
	t.Run("json", func(t *testing.T) {
		_, err := DecodeIntent([]byte(`{"id":"x","channel":"ch","chaincode":"cc","function":"f","exploit":true}`))
		require.Error(t, err)
		require.Contains(t, err.Error(), "exploit")
	})
}

func TestDecodeIntentRejectsMalformedInput(t *testing.T) {
	testCases := []struct {
		name  string
		input string
		want  string
	}{
		{"empty", "   \n\t", "empty"},
		{"invalid json", `{"id": }`, "decode json"},
		{"trailing json", `{"id":"x"}{"id":"y"}`, "trailing"},
		{"invalid yaml", "id: [unterminated", "decode yaml"},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := DecodeIntent([]byte(tc.input))
			require.Error(t, err)
			require.Contains(t, err.Error(), tc.want)
		})
	}
}

func TestDecodeState(t *testing.T) {
	t.Run("json sample", func(t *testing.T) {
		state := decodeTestdataState(t, "state.json")
		require.Equal(t, "supplychain", state.Channel)
		value, ok := state.Lookup("asset:A.owner")
		require.True(t, ok)
		require.Equal(t, "alice", value)
	})

	t.Run("yaml inline", func(t *testing.T) {
		state, err := DecodeState([]byte("channel: ch\nkeys:\n  a: '1'\n  b: '2'\n"))
		require.NoError(t, err)
		require.Equal(t, "ch", state.Channel)
		require.Equal(t, []string{"a", "b"}, state.KeyNames())
	})

	t.Run("unknown field", func(t *testing.T) {
		_, err := DecodeState([]byte("channel: ch\nkeys: {}\nbogus: true\n"))
		require.Error(t, err)
		require.Contains(t, err.Error(), "bogus")
	})

	t.Run("malformed", func(t *testing.T) {
		_, err := DecodeState([]byte("channel: [bad"))
		require.Error(t, err)
	})
}

func TestDecodeSigners(t *testing.T) {
	t.Run("yaml envelope", func(t *testing.T) {
		signers := decodeTestdataSigners(t, "signers.yaml")
		require.Len(t, signers, 2)
		require.Equal(t, "Org1MSP", signers[0].MSPID)
		require.Equal(t, []string{"admin", "endorser"}, signers[0].Roles)
	})

	t.Run("yaml bare list", func(t *testing.T) {
		signers, err := DecodeSigners([]byte("- subject: alice\n  mspId: Org1MSP\n  roles: [admin]\n"))
		require.NoError(t, err)
		require.Len(t, signers, 1)
		require.Equal(t, "alice", signers[0].Subject)
	})

	t.Run("json envelope", func(t *testing.T) {
		signers, err := DecodeSigners([]byte(`{"signers":[{"subject":"alice","mspId":"Org1MSP","roles":["endorser"]}]}`))
		require.NoError(t, err)
		require.Len(t, signers, 1)
	})

	t.Run("json bare list", func(t *testing.T) {
		signers, err := DecodeSigners([]byte(`[{"mspId":"Org1MSP"}]`))
		require.NoError(t, err)
		require.Len(t, signers, 1)
		require.Equal(t, "Org1MSP", signers[0].MSPID)
	})

	t.Run("empty signer set", func(t *testing.T) {
		signers, err := DecodeSigners([]byte("signers: []\n"))
		require.NoError(t, err)
		require.Empty(t, signers)
	})

	t.Run("invalid signer", func(t *testing.T) {
		_, err := DecodeSigners([]byte("signers:\n  - subject: alice\n"))
		require.Error(t, err)
		var validationErr *ValidationError
		require.ErrorAs(t, err, &validationErr)
		require.Equal(t, "signers[0].mspId", validationErr.Problems[0].Field)
	})

	t.Run("invalid document shape", func(t *testing.T) {
		_, err := DecodeSigners([]byte("not-a-signer: true\n"))
		require.Error(t, err)
	})
}

func TestDecodeIntentJSONAndYAMLEquivalence(t *testing.T) {
	yamlIntent := []byte(`id: i
channel: ch
chaincode: cc
function: F
reads: [b, a]
authority:
  requiredMSPs: [Org2MSP, Org1MSP]
preconditions:
  - key: a
    op: "="
    value: "1"
effects:
  - op: set
    key: a
    value: "2"
`)
	jsonIntent := []byte(`{"id":"i","channel":"ch","chaincode":"cc","function":"F","reads":["a","b"],"authority":{"requiredMSPs":["Org1MSP","Org2MSP"]},"preconditions":[{"key":"a","op":"=","value":"1"}],"effects":[{"op":"set","key":"a","value":"2"}]}`)
	fromYAML, err := DecodeIntent(yamlIntent)
	require.NoError(t, err)
	fromJSON, err := DecodeIntent(jsonIntent)
	require.NoError(t, err)
	yamlDigest, err := fromYAML.Digest()
	require.NoError(t, err)
	jsonDigest, err := fromJSON.Digest()
	require.NoError(t, err)
	require.Equal(t, yamlDigest, jsonDigest)
}
