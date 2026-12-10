# MapleAI Fabric

**Universal programmable state intelligence** — a MapleAI distribution of
[Hyperledger Fabric](https://github.com/hyperledger/fabric), engineered for
multi-party systems that need verifiable shared state, modular consensus, and
a path to AI-assisted decision loops on top of enterprise-grade DLT.

[![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/hyperledger/fabric)](https://goreportcard.com/report/github.com/hyperledger/fabric)
[![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/mapleaiorg/fabric)](https://github.com/mapleaiorg/fabric/blob/main/go.mod)
[![Upstream](https://img.shields.io/badge/upstream-hyperledger%2Ffabric-orange)](https://github.com/hyperledger/fabric)

> **Derivative work.** MapleAI Fabric is based on Hyperledger Fabric
> (Apache-2.0). We retain upstream copyright, `LICENSE`, and `NOTICE`.
> Read [ATTRIBUTION.md](ATTRIBUTION.md) before redistributing. This is a
> MapleAI-maintained fork — not an official Hyperledger Foundation release.

## Why MapleAI Fabric

Hyperledger Fabric proved that permissioned ledgers can be modular, private,
and production-ready. MapleAI Fabric keeps that foundation and aims higher:

| Pillar | What it means |
|--------|----------------|
| **Programmable state** | Channels, world state, private data, and chaincode as the shared memory of multi-party apps |
| **Intelligence-ready** | A substrate where agents and automation can propose, endorse, and audit state changes |
| **Compatibility** | Same Go module path, binaries, and protocol surface as Fabric — migrate without forking your stack |
| **MapleAI velocity** | Identity, docs, DX, and roadmap owned by [mapleaiorg](https://github.com/mapleaiorg) |

Read the full thesis in [VISION.md](VISION.md).

## Quick orientation

| You want… | Start here |
|-----------|------------|
| Product vision | [VISION.md](VISION.md) |
| Licence / attribution | [ATTRIBUTION.md](ATTRIBUTION.md), [LICENSE](LICENSE), [NOTICE](NOTICE) |
| Upstream docs (still authoritative for protocol) | [Fabric docs](https://hyperledger-fabric.readthedocs.io/) |
| Build from source | [docs/source/dev-setup/build.rst](docs/source/dev-setup/build.rst) |
| Security reports (this fork) | [SECURITY.md](SECURITY.md) |
| Contributing | [CONTRIBUTING.md](CONTRIBUTING.md) |

### Current LTS (upstream)

- **[v2.5.x](https://hyperledger-fabric.readthedocs.io/en/release-2.5/whatsnew.html)** — Long-Term Support line from Hyperledger Fabric

MapleAI tracks upstream `main` and LTS lines; see GitHub releases on this
repository for MapleAI-tagged builds when published.

## Compatibility promises

To protect existing deployments and the Fabric ecosystem, we **do not**
casually rename:

- Go module: `github.com/hyperledger/fabric`
- Binaries: `peer`, `orderer`, `configtxgen`, `configtxlator`, `cryptogen`, …
- Protocol / MSP / capability identifiers
- Default chaincode base Docker label: `org.hyperledger.fabric`

What we **do** brand for MapleAI:

- Product name, README, vision, docs chrome, GitHub metadata
- Default Docker *namespace* for images built from this fork: `mapleai`
  (override with `DOCKER_NS=…`)
- Security and contribution entry points for `mapleaiorg/fabric`

## Build images with MapleAI namespace

```bash
# Default DOCKER_NS is mapleai in this fork
make docker

# Or pin explicitly
make docker DOCKER_NS=mapleai
```

Images land as `mapleai/fabric-peer`, `mapleai/fabric-orderer`, etc., while
remaining protocol-compatible with Hyperledger Fabric networks.

## Documentation

Sphinx docs live under [`docs/`](docs/). Project title in this fork is
**MapleAI Fabric Docs**; conceptual and API content remains aligned with
upstream Fabric so operators and developers can move between ecosystems.

- Getting started (upstream v2.5): https://hyperledger-fabric.readthedocs.io/en/release-2.5/
- Local docs build: see [`docs/README.md`](docs/README.md)

## Community & governance

- Issues & PRs: https://github.com/mapleaiorg/fabric
- Upstream Hyperledger community (Discord, lists, meetups): see upstream
  [README](https://github.com/hyperledger/fabric#community)
- Fork governance notes: [GOVERNANCE.md](GOVERNANCE.md)

## Licence

- **Code:** Apache License 2.0 — see [LICENSE](LICENSE)
- **Docs:** Creative Commons Attribution 4.0 International (CC-BY-4.0)
- **Attribution:** [NOTICE](NOTICE) and [ATTRIBUTION.md](ATTRIBUTION.md)

Copyright for upstream contributions remains with the Hyperledger Fabric
contributors. MapleAI modifications are Copyright MapleAI and contributors.
