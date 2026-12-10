// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package stateintel

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAuthorityIsZero(t *testing.T) {
	require.True(t, Authority{}.IsZero())
	require.False(t, Authority{RequiredMSPs: []string{"Org1MSP"}}.IsZero())
	require.False(t, Authority{RequiredRoles: []string{"admin"}}.IsZero())
	require.False(t, Authority{Quorum: 1}.IsZero())
}

func TestAuthorityValidate(t *testing.T) {
	testCases := []struct {
		name       string
		authority  Authority
		wantFields []string
	}{
		{"empty", Authority{}, nil},
		{"valid", Authority{RequiredMSPs: []string{"Org1MSP"}, RequiredRoles: []string{"admin"}, Quorum: 2}, nil},
		{"empty msp", Authority{RequiredMSPs: []string{""}}, []string{"authority.requiredMSPs[]"}},
		{"msp with whitespace", Authority{RequiredMSPs: []string{"Org 1"}}, []string{"authority.requiredMSPs[Org 1]"}},
		{"empty role", Authority{RequiredRoles: []string{""}}, []string{"authority.requiredRoles[]"}},
		{"negative quorum", Authority{Quorum: -1}, []string{"authority.quorum"}},
		{"multiple problems", Authority{Quorum: -1, RequiredRoles: []string{""}}, []string{"authority.requiredRoles[]", "authority.quorum"}},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.authority.Validate()
			if len(tc.wantFields) == 0 {
				require.NoError(t, err)
				return
			}
			var validationErr *ValidationError
			require.ErrorAs(t, err, &validationErr)
			var fields []string
			for _, problem := range validationErr.Problems {
				fields = append(fields, problem.Field)
			}
			require.Equal(t, tc.wantFields, fields)
		})
	}
}

func TestEvaluateAuthority(t *testing.T) {
	evaluator := NewDefaultEvaluator()
	signers := []Signer{
		{Subject: "alice", MSPID: "Org1MSP", Roles: []string{"admin", "endorser"}},
		{Subject: "bob", MSPID: "Org2MSP", Roles: []string{"endorser"}},
	}

	testCases := []struct {
		name          string
		authority     Authority
		signers       []Signer
		wantDeclared  bool
		wantFatal     bool
		wantCodes     []ReasonCode
		wantSatisfied int
	}{
		{
			name:      "no requirements are fatal by default",
			authority: Authority{},
			signers:   signers,
			wantCodes: []ReasonCode{CodeAuthorityNoneDeclared},
			wantFatal: true,
		},
		{
			name:          "requirements satisfied",
			authority:     Authority{RequiredMSPs: []string{"Org1MSP", "Org2MSP"}, RequiredRoles: []string{"endorser"}, Quorum: 2},
			signers:       signers,
			wantDeclared:  true,
			wantCodes:     []ReasonCode{CodeAuthoritySatisfied},
			wantSatisfied: 2,
		},
		{
			name:         "missing msp",
			authority:    Authority{RequiredMSPs: []string{"Org3MSP"}},
			signers:      signers,
			wantDeclared: true,
			wantFatal:    true,
			wantCodes:    []ReasonCode{CodeAuthorityMSPMissing},
		},
		{
			name:         "missing role",
			authority:    Authority{RequiredRoles: []string{"approver"}},
			signers:      signers,
			wantDeclared: true,
			wantFatal:    true,
			wantCodes:    []ReasonCode{CodeAuthorityRoleMissing},
		},
		{
			name:         "quorum unmet",
			authority:    Authority{RequiredMSPs: []string{"Org1MSP"}, Quorum: 2},
			signers:      signers,
			wantDeclared: true,
			wantFatal:    true,
			wantCodes:    []ReasonCode{CodeAuthorityQuorumUnmet},
		},
		{
			name:          "quorum without requirements counts every signer",
			authority:     Authority{Quorum: 2},
			signers:       signers,
			wantDeclared:  true,
			wantCodes:     []ReasonCode{CodeAuthoritySatisfied},
			wantSatisfied: 2,
		},
		{
			name:         "quorum without requirements denies when evidence is short",
			authority:    Authority{Quorum: 3},
			signers:      signers,
			wantDeclared: true,
			wantFatal:    true,
			wantCodes:    []ReasonCode{CodeAuthorityQuorumUnmet},
		},
		{
			name:         "missing msp and role and quorum",
			authority:    Authority{RequiredMSPs: []string{"Org3MSP"}, RequiredRoles: []string{"approver"}, Quorum: 3},
			signers:      signers,
			wantDeclared: true,
			wantFatal:    true,
			wantCodes:    []ReasonCode{CodeAuthorityMSPMissing, CodeAuthorityRoleMissing, CodeAuthorityQuorumUnmet},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := evaluator.evaluateAuthority(tc.authority, tc.signers)
			require.Equal(t, tc.wantDeclared, result.declared)
			require.Equal(t, tc.wantFatal, result.fatal)
			var codes []ReasonCode
			for _, reason := range result.reasons {
				codes = append(codes, reason.Code)
			}
			require.Equal(t, tc.wantCodes, codes)
			if tc.wantSatisfied > 0 {
				require.Contains(t, result.reasons[0].Message, formatSignerCount(tc.wantSatisfied))
			}
		})
	}
}

func TestEvaluateAuthorityAllowsUnauthorizedWhenPolicyPermits(t *testing.T) {
	evaluator, err := NewEvaluator(Policy{AllowUnauthorized: true})
	require.NoError(t, err)
	result := evaluator.evaluateAuthority(Authority{}, nil)
	require.False(t, result.declared)
	require.False(t, result.fatal)
	require.Len(t, result.reasons, 1)
	require.Equal(t, CodeAuthorityNoneDeclared, result.reasons[0].Code)
	require.Equal(t, SeverityWarning, result.reasons[0].Severity)
}
