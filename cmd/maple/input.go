// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"os"

	"github.com/mapleaiorg/fabric/pkg/stateintel"
)

// maxInputFileSize bounds the size of a document read by the CLI. It protects
// against accidentally feeding a ledger dump or a device into `maple intel`.
const maxInputFileSize = 16 << 20 // 16 MiB

// readInputFile reads a bounded input document and wraps any error with the
// offending path.
func readInputFile(path, kind string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("read %s file %q: %w", kind, path, err)
	}
	if info.IsDir() {
		return nil, fmt.Errorf("read %s file %q: is a directory", kind, path)
	}
	if info.Size() > maxInputFileSize {
		return nil, fmt.Errorf("read %s file %q: file is %d bytes, exceeding the %d byte limit",
			kind, path, info.Size(), maxInputFileSize)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s file %q: %w", kind, path, err)
	}
	return data, nil
}

// loadIntent decodes (but does not validate) an intent document.
func loadIntent(path string) (*stateintel.Intent, error) {
	data, err := readInputFile(path, "intent")
	if err != nil {
		return nil, err
	}
	intent, err := stateintel.DecodeIntent(data)
	if err != nil {
		return nil, fmt.Errorf("decode intent file %q: %w", path, err)
	}
	return intent, nil
}

// loadState decodes a state snapshot document.
func loadState(path string) (*stateintel.StateSnapshot, error) {
	data, err := readInputFile(path, "state snapshot")
	if err != nil {
		return nil, err
	}
	state, err := stateintel.DecodeState(data)
	if err != nil {
		return nil, fmt.Errorf("decode state snapshot file %q: %w", path, err)
	}
	return state, nil
}

// loadSigners decodes authority evidence.
func loadSigners(path string) ([]stateintel.Signer, error) {
	data, err := readInputFile(path, "authority evidence")
	if err != nil {
		return nil, err
	}
	signers, err := stateintel.DecodeSigners(data)
	if err != nil {
		return nil, fmt.Errorf("decode authority evidence file %q: %w", path, err)
	}
	return signers, nil
}
