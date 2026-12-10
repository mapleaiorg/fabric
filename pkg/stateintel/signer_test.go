// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package stateintel

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSignerValidate(t *testing.T) {
	testCases := []struct {
		name      string
		signer    Signer
		wantField string
		wantErr   bool
	}{
		{"valid", Signer{MSPID: "Org1MSP"}, "", false},
		{"valid with subject and roles", Signer{Subject: "alice@org1", MSPID: "Org1MSP", Roles: []string{"admin"}}, "", false},
		{"missing msp", Signer{}, "mspId", true},
		{"msp with whitespace", Signer{MSPID: "Org 1 MSP"}, "mspId", true},
		{"subject with whitespace", Signer{Subject: "alice smith", MSPID: "Org1MSP"}, "subject", true},
		{"invalid role", Signer{MSPID: "Org1MSP", Roles: []string{"bad role"}}, "roles", true},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.signer.Validate()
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

func TestSignerHelpers(t *testing.T) {
	signer := Signer{Subject: "alice", MSPID: "Org1MSP", Roles: []string{"admin", "endorser"}}
	require.True(t, signer.hasRole("admin"))
	require.False(t, signer.hasRole("approver"))
	require.Equal(t, "Org1MSP\x00alice", signer.identity())
	require.Equal(t, "Org1MSP\x00", Signer{MSPID: "Org1MSP"}.identity())

	require.Equal(t, "1 signer", formatSignerCount(1))
	require.Equal(t, "2 signers", formatSignerCount(2))
	require.Equal(t, "0 signers", formatSignerCount(0))
}

func TestValidateSignersPrefixesFields(t *testing.T) {
	err := validateSigners([]Signer{
		{MSPID: "Org1MSP"},
		{},
		{MSPID: "Org2MSP", Roles: []string{"bad role"}},
	})
	var validationErr *ValidationError
	require.ErrorAs(t, err, &validationErr)
	require.Len(t, validationErr.Problems, 2)
	require.Equal(t, "signers[1].mspId", validationErr.Problems[0].Field)
	require.Equal(t, "signers[2].roles", validationErr.Problems[1].Field)

	require.NoError(t, validateSigners(nil))
}

func TestNormalizeSigners(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		signers, err := normalizeSigners(nil)
		require.NoError(t, err)
		require.Nil(t, signers)
	})

	t.Run("deduplicates identities and unions roles", func(t *testing.T) {
		signers, err := normalizeSigners([]Signer{
			{Subject: "bob", MSPID: "Org2MSP", Roles: []string{"endorser"}},
			{Subject: "alice", MSPID: "Org1MSP", Roles: []string{"admin"}},
			{Subject: "alice", MSPID: "Org1MSP", Roles: []string{"endorser", "admin"}},
		})
		require.NoError(t, err)
		require.Equal(t, []Signer{
			{Subject: "alice", MSPID: "Org1MSP", Roles: []string{"admin", "endorser"}},
			{Subject: "bob", MSPID: "Org2MSP", Roles: []string{"endorser"}},
		}, signers)
	})

	t.Run("same subject in different MSPs stays distinct", func(t *testing.T) {
		signers, err := normalizeSigners([]Signer{
			{Subject: "alice", MSPID: "Org2MSP"},
			{Subject: "alice", MSPID: "Org1MSP"},
		})
		require.NoError(t, err)
		require.Len(t, signers, 2)
		require.Equal(t, "Org1MSP", signers[0].MSPID)
		require.Equal(t, "Org2MSP", signers[1].MSPID)
	})

	t.Run("invalid signer", func(t *testing.T) {
		_, err := normalizeSigners([]Signer{{}})
		require.Error(t, err)
	})
}
