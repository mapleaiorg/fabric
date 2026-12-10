# Contributing to MapleAI Fabric

Thank you for helping evolve **MapleAI Fabric** — MapleAI's programmable state
intelligence distribution of Hyperledger Fabric.

## Where to contribute

| Change type | Where |
|-------------|--------|
| MapleAI branding, docs chrome, fork DX, MapleAI roadmap features | **This repository** — https://github.com/mapleaiorg/fabric |
| Core protocol / consensus fixes that belong upstream | Prefer contributing to [hyperledger/fabric](https://github.com/hyperledger/fabric) first, then cherry-pick or sync here |

See [docs/source/mapleai_fabric_identity.md](docs/source/mapleai_fabric_identity.md)
for what MapleAI Fabric is, what stays compatible with upstream, and how
downstream Go users migrate. Upstream contribution mechanics (DCO, coding
guidelines, communication channels) are described in the Hyperledger Fabric
docs: https://hyperledger-fabric.readthedocs.io/en/latest/CONTRIBUTING.html

## Developer Certificate of Origin (DCO)

All commits must be signed off (`git commit -s`) under the
[Developer Certificate of Origin](https://developercertificate.org/), same as
upstream Fabric.

## Licence of contributions

Code contributions are accepted under [Apache-2.0](LICENSE). Documentation
contributions under `docs/` are accepted under CC-BY-4.0. Do not remove
upstream copyright headers; add your own copyright line when you make
substantial edits to a file, per Apache-2.0 practice.

## Pull requests

1. Fork `mapleaiorg/fabric` and branch from `main`.
2. Keep changes focused; call out any protocol or compatibility impact.
3. Fill out the pull request template.
4. Ensure CI / local checks relevant to your change pass.

## Code of conduct

Participants are expected to follow the
[Hyperledger Code of Conduct](CODE_OF_CONDUCT.md) spirit of respect and
inclusion in MapleAI Fabric spaces as well.

## Maintainers

See [MAINTAINERS.md](MAINTAINERS.md) for MapleAI maintainers of this fork and
the historical upstream maintainer list.
