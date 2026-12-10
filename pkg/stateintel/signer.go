// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package stateintel

import (
	"errors"
	"fmt"
	"slices"
	"sort"
)

// Signer is one piece of authority evidence supplied to an evaluation. A
// signer typically corresponds to an identity that endorsed or approved the
// intent, for example an MSP identity that signed an endorsement or an
// off-chain approval record.
//
// The package does not verify signatures: it consumes a signer set that the
// caller has already authenticated. Subject is the signer's unique identity
// within its MSP (for example a certificate subject or a workflow user ID).
// Two signers with the same MSP ID and Subject are the same identity and are
// counted once.
type Signer struct {
	// Subject identifies the signer within its MSP. When empty, the MSP ID is
	// used, so at most one anonymous signer per MSP is counted.
	Subject string `json:"subject,omitempty" yaml:"subject,omitempty"`
	// MSPID is the MSP the signer belongs to. It is required.
	MSPID string `json:"mspId" yaml:"mspId"`
	// Roles are the roles the signer holds, for example "admin" or "endorser".
	Roles []string `json:"roles,omitempty" yaml:"roles,omitempty"`
}

// SignerSet is the document container for authority evidence. It is the
// on-disk format accepted by [DecodeSigners]:
//
//	signers:
//	  - subject: alice@org1.example.com
//	    mspId: Org1MSP
//	    roles: [endorser]
type SignerSet struct {
	// Signers is the authority evidence to evaluate against.
	Signers []Signer `json:"signers" yaml:"signers"`
}

// Validate reports structural problems with the signer.
func (s Signer) Validate() error {
	probs := make([]Problem, 0, 2)
	if !isToken(s.MSPID) {
		probs = append(probs, fatalProblem("mspId",
			"signer MSP ID is required and must be a printable UTF-8 string without whitespace"))
	}
	if s.Subject != "" && !isToken(s.Subject) {
		probs = append(probs, fatalProblem("subject",
			"signer subject must be a printable UTF-8 string without whitespace"))
	}
	for _, role := range s.Roles {
		if !isToken(role) {
			probs = append(probs, fatalProblem("roles",
				fmt.Sprintf("signer role %q must be a printable UTF-8 string without whitespace", role)))
		}
	}
	if len(probs) > 0 {
		return &ValidationError{Problems: probs}
	}
	return nil
}

// hasRole reports whether the signer holds role.
func (s Signer) hasRole(role string) bool {
	return slices.Contains(s.Roles, role)
}

// identity returns a stable identity key for the signer. Subject is scoped by
// MSP ID so that equal subjects in different MSPs remain distinct signers.
func (s Signer) identity() string {
	return s.MSPID + "\x00" + s.Subject
}

// validateSigners checks every signer and returns a [*ValidationError] whose
// problem fields are prefixed with the signer index.
func validateSigners(signers []Signer) error {
	probs := make([]Problem, 0, len(signers))
	for idx, signer := range signers {
		err := signer.Validate()
		if err == nil {
			continue
		}
		var validationErr *ValidationError
		if !errors.As(err, &validationErr) {
			probs = append(probs, fatalProblem(fmt.Sprintf("signers[%d]", idx), err.Error()))
			continue
		}
		for _, problem := range validationErr.Problems {
			problem.Field = fmt.Sprintf("signers[%d].%s", idx, problem.Field)
			probs = append(probs, problem)
		}
	}
	if len(probs) > 0 {
		return &ValidationError{Problems: probs}
	}
	return nil
}

// normalizeSigners validates signers and returns a canonical evidence set:
// identities are de-duplicated (roles are unioned) and the result is sorted by
// MSP ID and subject. The canonical set makes quorum counting and every
// reported count deterministic.
func normalizeSigners(signers []Signer) ([]Signer, error) {
	if err := validateSigners(signers); err != nil {
		return nil, err
	}
	if len(signers) == 0 {
		return nil, nil
	}
	byIdentity := make(map[string]*Signer, len(signers))
	for _, signer := range signers {
		identity := signer.identity()
		existing, ok := byIdentity[identity]
		if !ok {
			copied := signer
			copied.Roles = normalizeStrings(signer.Roles)
			byIdentity[identity] = &copied
			continue
		}
		existing.Roles = normalizeStrings(append(existing.Roles, signer.Roles...))
	}
	out := make([]Signer, 0, len(byIdentity))
	for _, signer := range byIdentity {
		out = append(out, *signer)
	}
	sort.Slice(out, func(a, b int) bool {
		if out[a].MSPID != out[b].MSPID {
			return out[a].MSPID < out[b].MSPID
		}
		return out[a].Subject < out[b].Subject
	})
	return out, nil
}

// formatSignerCount renders a signer count with correct pluralization.
func formatSignerCount(n int) string {
	if n == 1 {
		return "1 signer"
	}
	return fmt.Sprintf("%d signers", n)
}
