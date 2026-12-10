# Attribution & Licence Compliance

**MapleAI Fabric** is a fork and derivative work of
[Hyperledger Fabric](https://github.com/hyperledger/fabric), an open-source
project hosted by the Hyperledger Foundation / LF Decentralized Trust.

## Licences

| Material | Licence |
|----------|---------|
| Source code (Go and related) | [Apache License 2.0](LICENSE) |
| Documentation under `docs/` | [CC-BY-4.0](https://creativecommons.org/licenses/by/4.0/) |

## What we keep (required)

Under Apache-2.0, derivative works **must**:

1. Include a copy of the Apache-2.0 licence (`LICENSE` — unchanged).
2. Retain all copyright, patent, trademark, and attribution notices from the
   upstream source (`NOTICE` and per-file SPDX / copyright headers).
3. State that modified files have been changed (git history + this document
   and `NOTICE` serve that purpose).
4. Not use Hyperledger / Linux Foundation trademarks in a way that implies
   endorsement of the fork as an official Hyperledger release.

## MapleAI branding vs. upstream identity

- Product name in this repository: **MapleAI Fabric**
- Upstream project name: **Hyperledger Fabric**
- Go module path remains `github.com/hyperledger/fabric` for wire and
  import compatibility with the Fabric ecosystem (SDKs, chaincode, tools).
- Default Docker image namespace for builds from this fork: `mapleai`
  (override with `DOCKER_NS`). The chaincode base Docker label remains
  `org.hyperledger.fabric` for runtime compatibility.
- Binary names (`peer`, `orderer`, `configtxgen`, …), channel protocol
  identifiers, and MSP / capability names are **not** renamed.

## Trademarks

"Hyperledger", "Hyperledger Fabric", and related marks are trademarks of
their respective owners. MapleAI Fabric is an independent distribution and
is **not** an official Hyperledger Foundation release unless explicitly
stated otherwise by the Foundation.

"MapleAI" and "MapleAI Fabric" are used by MapleAI to identify this
distribution and its programmable-state-intelligence roadmap.

## Third-party components

Third-party Go modules and other dependencies retain their own licences as
declared in their source trees and in `go.mod` / `vendor/` (when present).
