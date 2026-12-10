# Attribution & Licence Compliance

**MapleAI Fabric** is an independent fork and derivative work of
[Hyperledger Fabric](https://github.com/hyperledger/fabric), an open-source
project hosted by the Hyperledger Foundation / LF Decentralized Trust.

MapleAI Fabric is maintained by MapleAI at
<https://github.com/mapleaiorg/fabric>. It is **not** an official Hyperledger
Foundation release and is not endorsed by the Foundation.

## Licences

| Material | Licence |
|----------|---------|
| Source code (Go and related) | [Apache License 2.0](LICENSE) |
| Documentation under `docs/` | [CC-BY-4.0](https://creativecommons.org/licenses/by/4.0/) |

## What we keep (required)

Under Apache-2.0, derivative works **must**:

1. Include a copy of the Apache-2.0 licence (`LICENSE` — kept unchanged).
2. Retain all copyright, patent, trademark, and attribution notices from the
   upstream source (`NOTICE` and per-file SPDX / copyright headers).
3. State that modified files have been changed (git history plus this document
   and `NOTICE` serve that purpose).
4. Not use Hyperledger / Linux Foundation trademarks in a way that implies
   endorsement of the fork as an official Hyperledger release.

We also keep upstream links and references where they describe upstream
protocol behaviour, and we keep all third-party dependency licences untouched
(`go.mod`, `vendor/`).

## Changes made by this distribution

This fork changes **identity, tooling and documentation**, not the ledger
protocol. Concretely:

| Area | Upstream | MapleAI Fabric |
|------|----------|----------------|
| Product name | Hyperledger Fabric | MapleAI Fabric |
| Go module path | `github.com/hyperledger/fabric` | `github.com/mapleaiorg/fabric` |
| Repository | `github.com/hyperledger/fabric` | `github.com/mapleaiorg/fabric` |
| Binary names | `peer`, `orderer`, `configtxgen`, `configtxlator`, `cryptogen`, `discover`, `ledgerutil`, `osnadmin` | **unchanged** |
| Default Docker image namespace | `hyperledger` | `mapleai` (override with `DOCKER_NS`) |
| Chaincode base Docker label | `org.hyperledger.fabric` | **unchanged** for runtime compatibility |
| Release archives | `hyperledger-fabric-<platform>-<version>.tar.gz` | `mapleai-fabric-<platform>-<version>.tar.gz` |
| Version output | `peer:` / tool name | adds `Distribution: MapleAI Fabric` |
| Additions | — | `pkg/stateintel` intent layer, `cmd/maple` operator CLI, MapleAI brand assets |

**Unchanged on purpose:** channel configuration, gRPC service and message
formats, MSP and capability identifiers, crypto material handling, ordering
service consensus, ledger and state database formats, chaincode lifecycle and
the `org.hyperledger.fabric` Docker label. A MapleAI Fabric node must remain
indistinguishable from a Hyperledger Fabric node at the protocol layer.

## Migration for Go consumers

The fork is importable at the path it lives at. Downstream Go code that
imported the upstream module can switch with a `replace` directive, keeping
its existing import statements:

```go
// go.mod
require github.com/hyperledger/fabric vX.Y.Z+incompatible

replace github.com/hyperledger/fabric => github.com/mapleaiorg/fabric vX.Y.Z+incompatible
```

Substitute a MapleAI Fabric release tag once one is published on this
repository (or a pseudo-version for a specific commit). The tag must match the
upstream Fabric version you already target.

Or update imports directly:

```go
import "github.com/mapleaiorg/fabric/protoutil"
```

Third-party Hyperledger modules that are *dependencies*, not part of this
repository, keep their upstream paths: `github.com/hyperledger/fabric-protos-go-apiv2`,
`github.com/hyperledger/fabric-chaincode-go/v2`, `github.com/hyperledger/fabric-lib-go`,
`github.com/hyperledger/fabric-config`, `github.com/hyperledger/SmartBFT`,
`github.com/IBM/idemix`, and so on.

## Trademarks

"Hyperledger", "Hyperledger Fabric", and related marks are trademarks of
their respective owners. MapleAI Fabric is an independent distribution and
is **not** an official Hyperledger Foundation release unless explicitly
stated otherwise by the Foundation.

"MapleAI" and "MapleAI Fabric" identify this distribution and its
programmable-state-intelligence roadmap. See [`brand/brand-guide.md`](brand/brand-guide.md)
for how the name, marks and palette may be used.

## Third-party components

Third-party Go modules and other dependencies retain their own licences as
declared in their source trees and in `go.mod` / `vendor/` (when present).
The Hyperledger Fabric Technical Charter is retained at
[`Hyperledger_Fabric_Technical_Charter.md`](Hyperledger_Fabric_Technical_Charter.md)
as historical project documentation.
