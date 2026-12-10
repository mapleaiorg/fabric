// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"runtime"

	"github.com/mapleaiorg/fabric/common/metadata"
	"github.com/mapleaiorg/fabric/pkg/stateintel"
	"github.com/spf13/cobra"
)

// newVersionCommand returns the `maple version` command.
func newVersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print MapleAI Fabric version and build metadata",
		Long: `Print the MapleAI Fabric version, the build metadata injected by the
Makefile, the Go runtime and OS/architecture, and the state intent schema
version understood by this build.

The 'maple' command is an application-layer tool: the state intent schema
version below is the one used by 'maple intel', not a Fabric protocol version.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "MapleAI Fabric %s — Programmable State Intelligence\n", metadata.Version)
			fmt.Fprintf(out, "  Version:          %s\n", metadata.Version)
			fmt.Fprintf(out, "  Commit SHA:       %s\n", metadata.CommitSHA)
			fmt.Fprintf(out, "  Go version:       %s\n", runtime.Version())
			fmt.Fprintf(out, "  OS/Arch:          %s/%s\n", runtime.GOOS, runtime.GOARCH)
			fmt.Fprintf(out, "  Docker namespace: %s\n", metadata.DockerNamespace)
			fmt.Fprintf(out, "  State intent API: %s\n", stateintel.APIVersion)
			return nil
		},
	}
}
