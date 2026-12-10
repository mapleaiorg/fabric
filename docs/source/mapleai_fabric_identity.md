# MapleAI Fabric identity and migration

**Audience**: users, operators, and developers moving to the MapleAI Fabric
distribution, and downstream Go projects that depend on the Fabric module.

**MapleAI Fabric** is MapleAI's distribution of
[Hyperledger Fabric](https://github.com/hyperledger/fabric) — an
enterprise-grade, permissioned distributed ledger platform, positioned as
*Programmable State Intelligence*. It is an independent MapleAI distribution,
not an official Hyperledger Foundation or LF Decentralized Trust release.

This topic explains what MapleAI Fabric is, what stays compatible with
Hyperledger Fabric, what changed, and how to migrate a Go project that depends
on the Fabric module. For licence and copyright terms, see `LICENSE`,
`NOTICE`, and `ATTRIBUTION.md` in the repository root.

## What MapleAI Fabric is

MapleAI Fabric tracks the upstream Hyperledger Fabric codebase and adds
MapleAI identity, packaging, documentation, and distribution-level features.
The ledger, consensus, membership, chaincode, and gateway implementations are
Fabric implementations; the distribution renames the product surface, not the
protocol.

- Product name: **MapleAI Fabric**
- Tagline: **Programmable State Intelligence**
- Source repository: https://github.com/mapleaiorg/fabric
- Go module path: `github.com/mapleaiorg/fabric`
- Licence: Apache-2.0 (same as upstream Fabric); documentation is CC-BY-4.0

Because MapleAI Fabric is a derivative work, upstream Hyperledger Fabric
documentation remains the authoritative reference for protocol semantics that
this distribution does not alter:
https://hyperledger-fabric.readthedocs.io/

## What stays compatible

The goal is source and wire compatibility with Hyperledger Fabric. Unless a
MapleAI release note says otherwise, the following are unchanged deliberately:

| Surface | Status |
|---------|--------|
| Binary names | `peer`, `orderer`, `configtxgen`, `configtxlator`, `cryptogen`, `osnadmin`, `ledgerutil`, `discover` (unchanged) |
| CLI commands, flags, and environment variables | Unchanged |
| Channel configuration, policies, MSP IDs, and capability names | Unchanged |
| gRPC services and protobuf messages | Unchanged (dependency modules such as `github.com/hyperledger/fabric-protos-go` are still used) |
| Chaincode lifecycle, packaging, and chaincode contract APIs | Unchanged |
| Chaincode Docker label | `org.hyperledger.fabric` is still set on chaincode images, so the peer recognizes chaincode built and packaged by Fabric tooling |
| Fabric CA component names and certificates | Unchanged (`fabric-ca-server`, `fabric-ca-client`) |
| Version numbering | Aligned with the corresponding upstream Fabric release where practical |

Networks, channels, chaincode packages, MSP material, and configuration files
produced by Hyperledger Fabric tooling stay usable with MapleAI Fabric
binaries, and vice versa, subject to the compatibility rules of the upstream
Fabric version in use.

## What changed

### Go module path

The Go module path changed from `github.com/hyperledger/fabric` to
`github.com/mapleaiorg/fabric`. All packages in this repository are imported
from the new path:

```go
import "github.com/mapleaiorg/fabric/core/ledger"
```

Dependency modules that intentionally remain upstream projects are unaffected:
`github.com/hyperledger/fabric-protos-go`, `github.com/hyperledger/fabric-chaincode-go`,
`github.com/hyperledger/fabric-lib-go`, `github.com/hyperledger/fabric-config`,
and `github.com/hyperledger/fabric-samples` keep their existing import paths.

### Distribution identity

- Documentation is published as MapleAI Fabric documentation; the upstream
  Hyperledger Fabric documentation site is referenced as upstream, not as this
  distribution's own site.
- The default Docker image namespace for images built from this repository is
  `mapleai` (upstream uses `hyperledger`). The per-repository image names
  (`fabric-peer`, `fabric-orderer`, and so on) are retained.
- Version output and documentation identify the build as MapleAI Fabric while
  still reporting the upstream-compatible Fabric version.

### Not changed

MapleAI Fabric does not rename or reinterpret protocol identifiers. The
`org.hyperledger.fabric` chaincode label, Fabric CA names, MSP identifiers and
capability names, and historical release names are kept so that existing
automation, chaincode packages, and networks continue to work.

## Migrating downstream Go users

There are two supported ways to consume the renamed module. Choose the second
only when your project needs the module path itself to match the imports.

### Option 1: keep imports, add a `replace` directive

This is the smallest change for projects that import
`github.com/hyperledger/fabric/...` and want to build against the MapleAI
distribution. Add to your `go.mod`:

```
replace github.com/hyperledger/fabric => github.com/mapleaiorg/fabric <mapleai-tag>
```

For example, once a release tag such as `v3.1.5-mapleai.1` is published:

```
replace github.com/hyperledger/fabric => github.com/mapleaiorg/fabric v3.1.5-mapleai.1
```

Your import statements stay as they are:

```go
import "github.com/hyperledger/fabric/core/ledger"
```

The `replace` directive applies to the whole consumer build graph, so pin a
MapleAI tag that corresponds to the Fabric version you already target. If your
project vendors dependencies, run `go mod vendor` after updating `go.mod`.

### Option 2: switch imports to the new module path

If you publish a module that itself exposes Fabric types, or if tooling
requires the module path to match the import path, update imports in addition
to `go.mod`:

```
require github.com/mapleaiorg/fabric <mapleai-tag>
```

```go
import "github.com/mapleaiorg/fabric/core/ledger"
```

This is a breaking change for any consumer of *your* module that still imports
the old path, so treat it as a major-version event for your own API.

### Chaincode modules

Chaincode projects normally depend on the chaincode contract APIs
(`github.com/hyperledger/fabric-contract-api-go`,
`github.com/hyperledger/fabric-chaincode-go`), not on the Fabric peer module,
so they need no import-path changes. Continue to package and install chaincode
with the standard lifecycle tools.

## Install commands in this documentation

Installation instructions in this documentation that previously named the
upstream repository now refer to the MapleAI distribution. Where a command
fetches source or binaries for **MapleAI Fabric**, use the MapleAI repository
and its published tags:

```bash
# Build the binaries from source
git clone https://github.com/mapleaiorg/fabric.git
cd fabric
make native          # all binaries, including the maple CLI
# or build a subset:
make peer orderer configtxgen configtxlator cryptogen osnadmin ledgerutil maple
```

```bash
# Install a single binary from the Go module (tags required)
go install github.com/mapleaiorg/fabric/cmd/peer@latest
```

Commands that intentionally exercise the **upstream** project — for example,
installing upstream `fabric-samples`, or fetching upstream release notes for
comparison — keep their upstream links.

## Brand and trademark notice

- **MapleAI Fabric** / **Programmable State Intelligence** are the names used
  by this distribution. Spell the product name exactly as *MapleAI Fabric*.
- **Hyperledger Fabric** and **Hyperledger** are marks of LF Decentralized
  Trust / The Linux Foundation. This repository uses them only to describe the
  upstream project this distribution is based on and to preserve attribution.
- MapleAI Fabric is not endorsed by, sponsored by, or affiliated with the
  Hyperledger Foundation or LF Decentralized Trust beyond the obligations of
  the Apache-2.0 licence.
- When distributing modified builds, keep the upstream `LICENSE`, `NOTICE`,
  and copyright headers, and describe your changes clearly. See
  `ATTRIBUTION.md` for the project's attribution summary.

## Getting help

- File issues for this distribution at
  https://github.com/mapleaiorg/fabric/issues
- Security reports: see [SECURITY.md](https://github.com/mapleaiorg/fabric/blob/main/SECURITY.md)
- Upstream protocol documentation: https://hyperledger-fabric.readthedocs.io/
- Project vision and positioning: `VISION.md` in the repository root
