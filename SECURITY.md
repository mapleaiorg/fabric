# Security Policy

This document defines how security vulnerability reporting is handled for
**MapleAI Fabric** (`mapleaiorg/fabric`), a MapleAI distribution of
Hyperledger Fabric.

Upstream Hyperledger Fabric security process is documented by
[LF Decentralized Trust](https://lf-decentralized-trust.github.io/governance/governing-documents/security).
Issues that clearly belong in **unmodified upstream** Hyperledger Fabric
should also be reported to the upstream project so the broader community
benefits. For changes or packaging unique to this fork, report here first.

## Reporting a vulnerability (MapleAI Fabric)

**Please do not report security vulnerabilities through public GitHub issues,
discussions, or pull requests.**

1. Prefer privately reporting via this repository's
   [security advisories page](https://github.com/mapleaiorg/fabric/security/advisories/new).
   See GitHub's guide on
   [privately reporting a security vulnerability](https://docs.github.com/en/code-security/security-advisories/guidance-on-reporting-and-writing/privately-reporting-a-security-vulnerability).
2. If GitHub advisories are unavailable, email the MapleAI maintainers listed
   in [MAINTAINERS.md](MAINTAINERS.md) (MapleAI section) with a clear subject
   line such as `SECURITY: MapleAI Fabric …`.

### Upstream Hyperledger Fabric

For vulnerabilities in stock Hyperledger Fabric behaviour unchanged by this
fork, you may also report via
[hyperledger/fabric security advisories](https://github.com/hyperledger/fabric/security/advisories/new)
or email
[security@lists.lfdecentralizedtrust.org](mailto:security@lists.lfdecentralizedtrust.org).

### What to include

- The affected version, commit, or release (and whether you are on MapleAI
  Fabric or upstream Fabric).
- A description of the vulnerability and its potential impact.
- Step-by-step reproduction, including any proof-of-concept code.
- Your severity assessment and any suggested mitigation or fix.
- How you would like to be credited, if the issue is confirmed.

## What to expect

- We will acknowledge receipt within 2 business days when contact channels
  are configured.
- Maintainers will work with you to confirm the issue and coordinate a fix.
- Please keep details confidential until an advisory has been published.

## Dependencies

Dependencies are scanned for published vulnerabilities and addressed as soon
as practical. In general it should not be necessary to report vulnerabilities
in project dependencies unless exploitability is specific to this repository.
