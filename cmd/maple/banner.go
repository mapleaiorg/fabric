// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"io"

	"github.com/mapleaiorg/fabric/common/metadata"
	"github.com/spf13/cobra"
)

// bannerArt is the MapleAI Fabric ASCII banner. It is intentionally static so
// that 'maple banner' output is deterministic.
const bannerArt = `
 __  __    _    ____  _     _____
|  \/  |  / \  |  _ \| |   | ____|
| |\/| | / _ \ | |_) | |   |  _|
| |  | |/ ___ \|  __/| |___| |___
|_|  |_/_/   \_\_|   |_____|_____|
`

// newBannerCommand returns the 'maple banner' command.
func newBannerCommand(stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "banner",
		Short: "Print the MapleAI Fabric ASCII banner",
		Long:  "Print the MapleAI Fabric ASCII banner and the distribution tagline.",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			fmt.Fprint(stdout, bannerArt)
			fmt.Fprintln(stdout)
			fmt.Fprintf(stdout, "MapleAI Fabric %s — Programmable State Intelligence\n", metadata.Version)
			fmt.Fprintln(stdout, "Based on Hyperledger Fabric. Apache-2.0 licensed; see ATTRIBUTION.md.")
			return nil
		},
	}
}
