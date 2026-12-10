// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package stateintel

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIsToken(t *testing.T) {
	require.True(t, isToken("Org1MSP"))
	require.True(t, isToken("asset:A.owner"))
	require.False(t, isToken(""))
	require.False(t, isToken("has space"))
	require.False(t, isToken(" leading"))
	require.False(t, isToken("trailing "))
	require.False(t, isToken("tab\tinside"))
	require.False(t, isToken("control\x01char"))
}

func TestIsStateKey(t *testing.T) {
	require.True(t, isStateKey("asset:A.owner"))
	require.True(t, isStateKey("key with spaces"))
	require.False(t, isStateKey(""))
	require.False(t, isStateKey("control\x00char"))
	require.False(t, isStateKey("newline\nkey"))
}

func TestQuoteValueTruncatesDeterministically(t *testing.T) {
	require.Equal(t, `"alice"`, quoteValue("alice"))
	require.Equal(t, `""`, quoteValue(""))

	long := strings.Repeat("a", valuePreviewLimit+10)
	quoted := quoteValue(long)
	require.Equal(t, quoted, quoteValue(long))
	require.Contains(t, quoted, "…")
	// 64 bytes of preview, the ellipsis, plus the surrounding quotes.
	require.Len(t, quoted, valuePreviewLimit+len("…")+2)
}

func TestNormalizeStrings(t *testing.T) {
	require.Nil(t, normalizeStrings(nil))
	require.Nil(t, normalizeStrings([]string{}))
	require.Equal(t, []string{"a", "b", "c"}, normalizeStrings([]string{"c", "a", "b", "a", "c"}))
}

func TestCopyStringMap(t *testing.T) {
	require.Nil(t, copyStringMap(nil))
	require.Nil(t, copyStringMap(map[string]string{}))
	original := map[string]string{"a": "1"}
	copied := copyStringMap(original)
	copied["a"] = "2"
	require.Equal(t, "1", original["a"])
}

func TestSortedMapKeys(t *testing.T) {
	require.Equal(t, []string{"a", "b", "c"}, sortedMapKeys(map[string]string{"c": "3", "a": "1", "b": "2"}))
	require.Empty(t, sortedMapKeys(nil))
}
