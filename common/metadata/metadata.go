/*
Copyright London Stock Exchange 2016 All Rights Reserved.

SPDX-License-Identifier: Apache-2.0
*/

package metadata

// Variables defined by the Makefile and passed in with ldflags
var (
	Version         = "latest"
	CommitSHA       = "development build"
	BaseDockerLabel = "org.hyperledger.fabric"
	DockerNamespace = "mapleai"

	// Brand is the product identity of this distribution. It is deliberately
	// separate from Version: the distribution identity is stable while
	// Version tracks the upstream-compatible release train.
	Brand = "MapleAI Fabric"

	// Tagline carries the positioning of this distribution in operator facing
	// output such as `peer version` and the `maple` command line tool.
	Tagline = "Programmable State Intelligence"

	// Upstream names the project this distribution derives from. It is printed
	// next to Brand so attribution is never lost in operator output.
	Upstream = "Hyperledger Fabric"
)
