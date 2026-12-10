// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package stateintel

import (
	"maps"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// valuePreviewLimit bounds how many bytes of a state value are echoed in a
// reason message. Truncation keeps explanation deterministic and prevents a
// multi-megabyte ledger value from flooding a decision artifact.
const valuePreviewLimit = 64

// isToken reports whether s is usable as a single-line identifier: non-empty,
// valid UTF-8, printable, and free of whitespace and leading/trailing spaces.
func isToken(s string) bool {
	if s == "" || !utf8.ValidString(s) || strings.TrimSpace(s) != s {
		return false
	}
	for _, r := range s {
		if unicode.IsSpace(r) || !unicode.IsPrint(r) {
			return false
		}
	}
	return true
}

// isStateKey reports whether s is a valid ledger key: non-empty printable
// UTF-8. Ledger keys may legitimately contain spaces, so whitespace is
// permitted; control characters are not, because they make canonical JSON
// output and terminal rendering ambiguous.
func isStateKey(s string) bool {
	if s == "" || !utf8.ValidString(s) {
		return false
	}
	for _, r := range s {
		if !unicode.IsPrint(r) {
			return false
		}
	}
	return true
}

// quoteValue renders s for inclusion in a human-readable reason, truncating
// long values deterministically.
func quoteValue(s string) string {
	if len(s) > valuePreviewLimit {
		s = s[:valuePreviewLimit] + "…"
	}
	return strconv.Quote(s)
}

// normalizeStrings returns a sorted, de-duplicated copy of in. It returns nil
// for empty input so that canonical JSON treats nil and empty slices
// identically.
func normalizeStrings(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	out := make([]string, len(in))
	copy(out, in)
	sort.Strings(out)
	deduped := out[:0]
	for idx, s := range out {
		if idx == 0 || s != out[idx-1] {
			deduped = append(deduped, s)
		}
	}
	if len(deduped) == 0 {
		return nil
	}
	return deduped
}

// copyStringMap returns a shallow copy of in, or nil for empty input.
func copyStringMap(in map[string]string) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]string, len(in))
	maps.Copy(out, in)
	return out
}

// sortedMapKeys returns the keys of m in ascending order.
func sortedMapKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
