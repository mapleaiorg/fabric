// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

// Command maple is the MapleAI Fabric programmable state intelligence toolkit.
//
// It provides offline tooling for the stateintel intent evaluation layer:
// lint an intent document, print its canonical digest, or evaluate it against a
// state snapshot and authority evidence and report an ALLOW / DENY / REVIEW
// decision with ordered reasons and a risk score.
//
// The command is a thin, deterministic front end over
// github.com/mapleaiorg/fabric/pkg/stateintel. It does not contact a peer, does
// not submit transactions and does not alter consensus; see
// docs/source/state-intelligence.md.
package main

import (
	"os"
)

func main() {
	os.Exit(Execute(os.Args[1:], os.Stdout, os.Stderr))
}
