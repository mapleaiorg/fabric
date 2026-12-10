// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/mapleaiorg/fabric/common/metadata"
	"github.com/mapleaiorg/fabric/pkg/stateintel"
	"github.com/stretchr/testify/require"
)

// testdataFile resolves a file in the stateintel package testdata directory,
// which doubles as the CLI's sample corpus.
func testdataFile(name string) string {
	return filepath.Join("..", "..", "pkg", "stateintel", "testdata", name)
}

// run executes the maple command tree and returns the exit code and output.
func run(args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := Execute(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

// writeTemp writes content to a file in dir and returns its path.
func writeTemp(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}

func TestVersionCommand(t *testing.T) {
	code, stdout, stderr := run("version")
	require.Equal(t, exitOK, code)
	require.Empty(t, stderr)
	require.Contains(t, stdout, "MapleAI Fabric "+metadata.Version+" — Programmable State Intelligence")
	require.Contains(t, stdout, "Version:          "+metadata.Version)
	require.Contains(t, stdout, "Commit SHA:       "+metadata.CommitSHA)
	require.Contains(t, stdout, "Go version:       "+runtime.Version())
	require.Contains(t, stdout, "OS/Arch:          "+runtime.GOOS+"/"+runtime.GOARCH)
	require.Contains(t, stdout, "State intent API: "+stateintel.APIVersion)
}

func TestBannerCommand(t *testing.T) {
	code, stdout, stderr := run("banner")
	require.Equal(t, exitOK, code)
	require.Empty(t, stderr)
	require.Contains(t, stdout, "Programmable State Intelligence")
	require.Contains(t, stdout, "MapleAI Fabric")
	require.Contains(t, stdout, "Apache-2.0")
}

func TestRootHelpAndVersionFlag(t *testing.T) {
	t.Run("help lists commands and exit codes", func(t *testing.T) {
		code, stdout, _ := run("--help")
		require.Equal(t, exitOK, code)
		require.Contains(t, stdout, "maple intel eval")
		require.Contains(t, stdout, "Exit codes:")
		require.Contains(t, stdout, "0  success")
	})

	t.Run("no arguments prints help", func(t *testing.T) {
		code, stdout, _ := run()
		require.Equal(t, exitOK, code)
		require.Contains(t, stdout, "Available Commands:")
	})

	t.Run("version flag", func(t *testing.T) {
		code, stdout, _ := run("--version")
		require.Equal(t, exitOK, code)
		require.Contains(t, stdout, metadata.Version)
	})

	t.Run("intel without subcommand prints help", func(t *testing.T) {
		code, stdout, _ := run("intel")
		require.Equal(t, exitOK, code)
		require.Contains(t, stdout, "Available Commands:")
	})

	t.Run("unknown command fails", func(t *testing.T) {
		code, _, stderr := run("bogus")
		require.Equal(t, exitReviewOrError, code)
		require.Contains(t, stderr, "unknown command")
	})
}

func TestEvalVerdicts(t *testing.T) {
	testCases := []struct {
		name       string
		intentFile string
		wantCode   int
		wantOutput string
	}{
		{"allow", "intent_transfer.yaml", exitOK, "ALLOW"},
		{"deny", "intent_deny.yaml", exitDeny, "DENY"},
		{"review", "intent_review.yaml", exitReviewOrError, "REVIEW"},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			code, stdout, stderr := run("intel", "eval",
				"-f", testdataFile(tc.intentFile),
				"-s", testdataFile("state.json"),
				"-a", testdataFile("signers.yaml"),
			)
			require.Equal(t, tc.wantCode, code)
			require.Empty(t, stderr, "verdict exit codes must be silent")
			require.Contains(t, stdout, "Verdict:        "+tc.wantOutput)
			require.Contains(t, stdout, "Intent digest:  sha256:")
			require.Contains(t, stdout, "State digest:   sha256:")
			require.Contains(t, stdout, "SEVERITY")
			require.Contains(t, stdout, "verdict.summary")
		})
	}
}

func TestEvalExitCodesMatchPackageVerdict(t *testing.T) {
	// The CLI exit code contract must stay in sync with Verdict.ExitCode.
	require.Equal(t, exitOK, stateintel.VerdictAllow.ExitCode())
	require.Equal(t, exitDeny, stateintel.VerdictDeny.ExitCode())
	require.Equal(t, exitReviewOrError, stateintel.VerdictReview.ExitCode())
}

func TestEvalJSONOutput(t *testing.T) {
	code, stdout, _ := run("intel", "eval",
		"-f", testdataFile("intent_transfer.yaml"),
		"-s", testdataFile("state.json"),
		"-a", testdataFile("signers.yaml"),
		"-o", "json",
	)
	require.Equal(t, exitOK, code)

	var decision struct {
		IntentID     string `json:"intentId"`
		Channel      string `json:"channel"`
		Verdict      string `json:"verdict"`
		RiskScore    int    `json:"riskScore"`
		IntentDigest string `json:"intentDigest"`
		StateDigest  string `json:"stateDigest"`
		Reasons      []struct {
			Code     string `json:"code"`
			Severity string `json:"severity"`
		} `json:"reasons"`
	}
	require.NoError(t, json.Unmarshal([]byte(stdout), &decision))
	require.Equal(t, "transfer-asset-001", decision.IntentID)
	require.Equal(t, "supplychain", decision.Channel)
	require.Equal(t, "ALLOW", decision.Verdict)
	require.Equal(t, 20, decision.RiskScore)
	require.Contains(t, decision.IntentDigest, "sha256:")
	require.Contains(t, decision.StateDigest, "sha256:")
	require.NotEmpty(t, decision.Reasons)
	require.Equal(t, "verdict.summary", decision.Reasons[len(decision.Reasons)-1].Code)
}

func TestEvalWithoutAuthorityEvidence(t *testing.T) {
	// Authority is never assumed: without -a any intent that requires authority
	// is denied, even though the rest of the evaluation would pass.
	code, stdout, stderr := run("intel", "eval",
		"-f", testdataFile("intent_transfer.yaml"),
		"-s", testdataFile("state.json"),
	)
	require.Equal(t, exitDeny, code)
	require.Empty(t, stderr)
	require.Contains(t, stdout, "DENY")
	require.Contains(t, stdout, "authority.msp_missing")
}

func TestEvalPolicyFlags(t *testing.T) {
	state := testdataFile("state.json")
	signers := testdataFile("signers.yaml")

	t.Run("custom thresholds escalate review to deny", func(t *testing.T) {
		code, stdout, _ := run("intel", "eval",
			"-f", testdataFile("intent_review.yaml"),
			"-s", state, "-a", signers,
			"--review-threshold", "10", "--deny-threshold", "20",
		)
		require.Equal(t, exitDeny, code)
		require.Contains(t, stdout, "policy.risk_deny")
	})

	t.Run("allow unauthorized policy", func(t *testing.T) {
		dir := t.TempDir()
		intent := writeTemp(t, dir, "intent.yaml", `id: unauthorised
channel: ch
chaincode: cc
function: F
reads: [a]
preconditions:
  - key: a
    op: "="
    value: "1"
effects:
  - op: set
    key: a
    value: "2"
`)
		stateFile := writeTemp(t, dir, "state.json", `{"channel":"ch","keys":{"a":"1"}}`)

		code, stdout, _ := run("intel", "eval", "-f", intent, "-s", stateFile)
		require.Equal(t, exitDeny, code)
		require.Contains(t, stdout, "authority.none_declared")

		code, stdout, _ = run("intel", "eval", "-f", intent, "-s", stateFile, "--allow-unauthorized")
		require.Equal(t, exitReviewOrError, code)
		require.Contains(t, stdout, "REVIEW")
		require.Contains(t, stdout, "no authority requirements +40")
	})

	t.Run("protected prefix denies writes", func(t *testing.T) {
		dir := t.TempDir()
		intent := writeTemp(t, dir, "intent.yaml", `id: protected
channel: ch
chaincode: cc
function: F
reads: [system.audit]
authority:
  requiredMSPs: [Org1MSP]
effects:
  - op: set
    key: system.audit
    value: "x"
`)
		stateFile := writeTemp(t, dir, "state.json", `{"channel":"ch","keys":{"system.audit":"old"}}`)
		code, stdout, _ := run("intel", "eval", "-f", intent, "-s", stateFile,
			"-a", testdataFile("signers.yaml"), "--protected-prefix", "system.")
		require.Equal(t, exitDeny, code)
		require.Contains(t, stdout, "policy.protected_key")
	})

	t.Run("now flag records a deterministic timestamp", func(t *testing.T) {
		args := []string{
			"intel", "eval",
			"-f", testdataFile("intent_transfer.yaml"),
			"-s", state, "-a", signers,
			"--now", "2026-01-02T15:04:05Z",
		}
		firstCode, firstOutput, _ := run(args...)
		secondCode, secondOutput, _ := run(args...)
		require.Equal(t, exitOK, firstCode)
		require.Equal(t, exitOK, secondCode)
		require.Equal(t, firstOutput, secondOutput)
		require.Contains(t, firstOutput, "Evaluated at:   2026-01-02T15:04:05Z")
	})
}

func TestEvalErrors(t *testing.T) {
	state := testdataFile("state.json")
	dir := t.TempDir()

	t.Run("missing required flags", func(t *testing.T) {
		code, _, stderr := run("intel", "eval")
		require.Equal(t, exitReviewOrError, code)
		require.Contains(t, stderr, "required flag")
	})

	t.Run("missing intent file", func(t *testing.T) {
		code, _, stderr := run("intel", "eval", "-f", filepath.Join(dir, "absent.yaml"), "-s", state)
		require.Equal(t, exitReviewOrError, code)
		require.Contains(t, stderr, "Error:")
		require.Contains(t, stderr, "read intent file")
	})

	t.Run("unsupported output format", func(t *testing.T) {
		code, _, stderr := run("intel", "eval",
			"-f", testdataFile("intent_transfer.yaml"), "-s", state, "-o", "yaml")
		require.Equal(t, exitReviewOrError, code)
		require.Contains(t, stderr, "unsupported output format")
	})

	t.Run("invalid now flag", func(t *testing.T) {
		code, _, stderr := run("intel", "eval",
			"-f", testdataFile("intent_transfer.yaml"), "-s", state,
			"-a", testdataFile("signers.yaml"), "--now", "yesterday")
		require.Equal(t, exitReviewOrError, code)
		require.Contains(t, stderr, "invalid --now value")
	})

	t.Run("invalid intent is reported as an error", func(t *testing.T) {
		code, _, stderr := run("intel", "eval",
			"-f", testdataFile("intent_invalid.yaml"), "-s", state)
		require.Equal(t, exitReviewOrError, code)
		require.Contains(t, stderr, "validation failed")
	})

	t.Run("invalid state snapshot is reported as an error", func(t *testing.T) {
		badState := writeTemp(t, dir, "bad-state.json", `{"keys":{}}`)
		code, _, stderr := run("intel", "eval",
			"-f", testdataFile("intent_transfer.yaml"), "-s", badState)
		require.Equal(t, exitReviewOrError, code)
		require.Contains(t, stderr, "channel")
	})

	t.Run("invalid policy thresholds are reported as an error", func(t *testing.T) {
		code, _, stderr := run("intel", "eval",
			"-f", testdataFile("intent_transfer.yaml"), "-s", state,
			"--review-threshold", "-1")
		require.Equal(t, exitReviewOrError, code)
		require.Contains(t, stderr, "invalid policy")
	})

	t.Run("directory instead of file", func(t *testing.T) {
		code, _, stderr := run("intel", "eval", "-f", dir, "-s", state)
		require.Equal(t, exitReviewOrError, code)
		require.Contains(t, stderr, "is a directory")
	})
}

func TestLintCommand(t *testing.T) {
	t.Run("valid intent", func(t *testing.T) {
		code, stdout, stderr := run("intel", "lint", "-f", testdataFile("intent_transfer.yaml"))
		require.Equal(t, exitOK, code)
		require.Empty(t, stderr)
		require.Contains(t, stdout, "OK:")
		require.Contains(t, stdout, "transfer-asset-001")
	})

	t.Run("invalid intent", func(t *testing.T) {
		code, stdout, _ := run("intel", "lint", "-f", testdataFile("intent_invalid.yaml"))
		require.Equal(t, exitDeny, code)
		require.Contains(t, stdout, "FATAL")
		require.Contains(t, stdout, "WARNING")
		require.Contains(t, stdout, "unsupported predicate operator")
	})

	t.Run("json output", func(t *testing.T) {
		code, stdout, _ := run("intel", "lint", "-f", testdataFile("intent_invalid.yaml"), "-o", "json")
		require.Equal(t, exitDeny, code)
		var report struct {
			IntentID   string               `json:"intentId"`
			Valid      bool                 `json:"valid"`
			FatalCount int                  `json:"fatalCount"`
			Problems   []stateintel.Problem `json:"problems"`
		}
		require.NoError(t, json.Unmarshal([]byte(stdout), &report))
		require.Equal(t, "bad-intent", report.IntentID)
		require.False(t, report.Valid)
		require.Equal(t, 6, report.FatalCount)
		require.Len(t, report.Problems, 11)
	})

	t.Run("clean intent json output", func(t *testing.T) {
		code, stdout, _ := run("intel", "lint", "-f", testdataFile("intent_transfer.yaml"), "-o", "json")
		require.Equal(t, exitOK, code)
		require.Contains(t, stdout, `"valid": true`)
		require.Contains(t, stdout, `"problems": []`)
	})

	t.Run("missing file", func(t *testing.T) {
		code, _, stderr := run("intel", "lint", "-f", filepath.Join(t.TempDir(), "absent.yaml"))
		require.Equal(t, exitReviewOrError, code)
		require.Contains(t, stderr, "Error:")
	})
}

func TestDigestCommand(t *testing.T) {
	intent, err := stateintel.DecodeIntent(readFile(t, testdataFile("intent_transfer.yaml")))
	require.NoError(t, err)
	expected, err := intent.Digest()
	require.NoError(t, err)

	t.Run("text output", func(t *testing.T) {
		code, stdout, stderr := run("intel", "digest", "-f", testdataFile("intent_transfer.yaml"))
		require.Equal(t, exitOK, code)
		require.Empty(t, stderr)
		require.Equal(t, expected.String()+"  transfer-asset-001\n", stdout)
	})

	t.Run("json output", func(t *testing.T) {
		code, stdout, _ := run("intel", "digest", "-f", testdataFile("intent_transfer.yaml"), "-o", "json")
		require.Equal(t, exitOK, code)
		var report digestReport
		require.NoError(t, json.Unmarshal([]byte(stdout), &report))
		require.Equal(t, expected.String(), report.Digest)
		require.Equal(t, stateintel.APIVersion, report.APIVersion)
	})

	t.Run("invalid intent", func(t *testing.T) {
		code, _, stderr := run("intel", "digest", "-f", testdataFile("intent_invalid.yaml"))
		require.Equal(t, exitReviewOrError, code)
		require.Contains(t, stderr, "cannot digest intent")
	})

	t.Run("deterministic across invocations", func(t *testing.T) {
		_, first, _ := run("intel", "digest", "-f", testdataFile("intent_transfer.yaml"))
		_, second, _ := run("intel", "digest", "-f", testdataFile("intent_transfer.yaml"))
		require.Equal(t, first, second)
	})

	t.Run("missing file", func(t *testing.T) {
		code, _, stderr := run("intel", "digest", "-f", filepath.Join(t.TempDir(), "absent.yaml"))
		require.Equal(t, exitReviewOrError, code)
		require.Contains(t, stderr, "Error:")
	})
}

// readFile reads a file or fails the test.
func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	return data
}
