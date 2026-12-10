<div align="center">

<img src="brand/mapleai-fabric-banner.svg" alt="MapleAI Fabric — Programmable State Intelligence" width="860"/>

# MapleAI Fabric

### Programmable State Intelligence

An independent, Apache-2.0 distribution of **Hyperledger Fabric**, re-aimed at
multi-party systems where *verifiable shared state* and *intelligent automation*
have to meet in the same auditable substrate.

[![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)
[![Go](https://img.shields.io/github/go-mod/go-version/mapleaiorg/fabric)](go.mod)
[![Build](https://github.com/mapleaiorg/fabric/actions/workflows/verify-build.yml/badge.svg?branch=main)](https://github.com/mapleaiorg/fabric/actions/workflows/verify-build.yml)
[![Upstream](https://img.shields.io/badge/upstream-hyperledger%2Ffabric-orange)](https://github.com/hyperledger/fabric)
[![Docs](https://img.shields.io/badge/docs-Sphinx-1f425f)](docs/README.md)

</div>

> **Derivative work, stated plainly.** MapleAI Fabric is a MapleAI-maintained
> fork of Hyperledger Fabric. We keep the upstream `LICENSE`, copyright notices
> and attribution, and we are **not** an official Hyperledger Foundation
> release. Read [ATTRIBUTION.md](ATTRIBUTION.md) before redistributing.

---

## The thesis

A ledger records **what happened**. Intelligence decides **what should happen next**.
Today those two worlds are wired together with glue: an AI agent reasons outside
the ledger, then an operator or script manually turns its conclusion into a
transaction. Authority is implicit, intent is unrecorded, and the reasoning is
lost the moment the transaction commits.

MapleAI Fabric collapses that gap. It keeps Fabric's battle-tested
**execute–order–validate** core, and adds a first-class, deterministic
**intent layer** so that a proposed state transition can be described, checked
against authority and preconditions, risk-scored, explained, and *then* signed
by the humans or services entitled to sign it.

```
        ┌──────────────────────────────────────────────────────────────┐
        │  Intelligence operators                                      │
        │  agents · policy engines · automation · human reviewers      │
        └───────────────┬──────────────────────────────────────────────┘
                        │  proposes an Intent (who, what, why, on what state)
        ┌───────────────▼──────────────────────────────────────────────┐
        │  Intent layer  ·  pkg/stateintel  ·  maple CLI                │
        │  authority · preconditions · effects · risk · explanation     │
        │  ALLOW / REVIEW / DENY  +  canonical SHA-256 audit digest     │
        └───────────────┬──────────────────────────────────────────────┘
                        │  endorsed transaction (unchanged Fabric protocol)
        ┌───────────────▼──────────────────────────────────────────────┐
        │  State fabric  ·  Fabric peers, orderers, channels, private   │
        │  data, MSPs, consensus — protocol-compatible, unmodified core │
        └──────────────────────────────────────────────────────────────┘
```

**Determinism is non-negotiable.** The intent layer is a pure, deterministic
evaluator. It does not guess, sample, or call a model at decision time. Whatever
intelligence produced an intent — a human, a rules engine, or an AI agent — the
*verification* of that intent is reproducible by every party on the network.

## What is in the box

| Path | What it is |
|------|-----------|
| [`pkg/stateintel/`](pkg/stateintel/) | Reference **intent layer**: intents, predicates, authority/quorum, effects, deterministic risk scoring, explainable decisions, canonical audit digests |
| [`cmd/maple/`](cmd/maple/) | `maple` operator CLI — evaluate, lint and digest state intents before they ever touch a ledger |
| [`cmd/peer/`](cmd/peer/), [`cmd/orderer/`](cmd/orderer/), [`cmd/configtxgen/`](cmd/configtxgen/), … | The familiar Fabric node and admin binaries, unchanged in behaviour |
| [`core/`](core/), [`orderer/`](orderer/), [`gossip/`](gossip/), [`msp/`](msp/), [`discovery/`](discovery/), [`common/`](common/) | Fabric platform internals (upstream, protocol-compatible) |
| [`docs/`](docs/) | Sphinx documentation, rebranded as MapleAI Fabric docs |
| [`brand/`](brand/) | Logo, banner, palette and brand rules for MapleAI Fabric |
| [`VISION.md`](VISION.md) | The longer argument for programmable state intelligence |

## Quick start

Prerequisites: **Go 1.27.3+** (see `go.mod`), `make`, and Docker if you want
container images. The build is vendored — no network access to external Go
modules is needed once the toolchain is present.

```bash
git clone https://github.com/mapleaiorg/fabric.git
cd fabric

# Build every native binary, including the MapleAI `maple` CLI
make native

# Node binaries behave exactly like Fabric
build/bin/peer version
build/bin/orderer version

# The MapleAI operator surface
build/bin/maple version
```

`peer version` and the other tool binaries carry the distribution identity:

```text
 peer:
  Distribution: MapleAI Fabric
  Version: 3.1.5
  Commit SHA: 1a2b3c4
  Go version: go1.27.5
  OS/Arch: darwin/arm64
  Chaincode:
   Base Docker Label: org.hyperledger.fabric
   Docker Namespace: mapleai
```

### Evaluate a state intent

```bash
# Human-readable verdict: ALLOW / REVIEW / DENY, with ordered reasons
build/bin/maple intel eval \
  -f pkg/stateintel/testdata/intent_transfer.yaml \
  -s pkg/stateintel/testdata/state.json \
  -a pkg/stateintel/testdata/signers.yaml

# Machine-readable decision for CI and agent tooling
build/bin/maple intel eval -f <intent.yaml> -s <state.json> -a <signers.yaml> -o json

# Validate an intent's structure before it is submitted anywhere
build/bin/maple intel lint -f <intent.yaml>

# Canonical digest to anchor the intent on-chain or in an audit log
build/bin/maple intel digest -f <intent.yaml>
```

Exit codes are stable and scriptable: `0` = ALLOW, `1` = DENY, `2` = REVIEW or
usage/input error. See [`docs/source/state-intelligence.md`](docs/source/state-intelligence.md)
for the intent model, decision semantics and security boundaries.

## Compatibility and migration

MapleAI Fabric preserves the **runtime and wire protocol** of Hyperledger Fabric:
binary names, gRPC services, MSP/capability identifiers, channel configuration,
the `org.hyperledger.fabric` chaincode Docker label — all unchanged. Existing
networks, chaincode and SDKs keep working.

What changed is **identity**:

- **Go module path**: `github.com/mapleaiorg/fabric`. The fork is importable at
  the path it actually lives at.
- **Brand surfaces**: docs, CLI help/version output, GitHub workflows, release
  artifacts (`mapleai-fabric-<platform>-<version>.tar.gz`), and the default
  Docker image namespace (`mapleai`).
- **New capability**: `pkg/stateintel` and the `maple` CLI (application layer —
  consensus is untouched).

Downstream Go code that imported the upstream path can migrate with one line in
`go.mod`:

```go
replace github.com/hyperledger/fabric => github.com/mapleaiorg/fabric v3.1.5+incompatible
```

Full details, guarantees and non-goals: [`ATTRIBUTION.md`](ATTRIBUTION.md) and
[`docs/source/mapleai_fabric_identity.md`](docs/source/mapleai_fabric_identity.md).

### Build container images with the MapleAI namespace

```bash
make docker                 # mapleai/fabric-peer, mapleai/fabric-orderer, ...
make docker DOCKER_NS=mapleai
```

## Documentation

Sphinx sources live in [`docs/`](docs/). The docs are published for MapleAI
Fabric; upstream protocol documentation remains authoritative for protocol
details and is linked throughout.

```bash
make docs                   # builds HTML via a python:3.12-slim container
```

## Why a fork?

Hyperledger Fabric is a mature, modular, enterprise-grade permissioned ledger.
We are not rebuilding it — we are extending its frontier. The upstream project
optimises for a stable, standards-driven platform; MapleAI Fabric optimises for
**programmable state intelligence** while inheriting that stability. Keeping the
protocol identical is a feature: it lets us ship intelligence tooling without
asking anyone to re-certify their network.

See [VISION.md](VISION.md) for the roadmap: explainable intents, policy
synthesis, agent-safe state operations, and verifiable decision provenance.

## Governance, security and contribution

- **Issues / pull requests**: <https://github.com/mapleaiorg/fabric>
- **Security reports**: [SECURITY.md](SECURITY.md) — please do not open public issues for vulnerabilities.
- **Contributing**: [CONTRIBUTING.md](CONTRIBUTING.md)
- **Maintainers / governance**: [MAINTAINERS.md](MAINTAINERS.md), [GOVERNANCE.md](GOVERNANCE.md)
- **Upstream community**: Hyperledger Discord, mailing lists and meetups — see the
  [upstream project](https://github.com/hyperledger/fabric#community).

## Licence and attribution

- **Code**: Apache License 2.0 — [LICENSE](LICENSE)
- **Documentation**: CC-BY-4.0
- **Notices**: [NOTICE](NOTICE) and [ATTRIBUTION.md](ATTRIBUTION.md)

Copyright in upstream contributions remains with the Hyperledger Fabric
contributors. MapleAI additions are Copyright MapleAI and contributors, under
the same Apache-2.0 terms. "Hyperledger", "Hyperledger Fabric" and related marks
belong to their respective owners; MapleAI Fabric is an independent distribution.

<div align="center">

**State is the substrate. Intent is the program. Intelligence is the operator.**

</div>
