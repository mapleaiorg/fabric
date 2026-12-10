# MapleAI Fabric — Programmable State Intelligence

```
  ███╗   ███╗ █████╗ ██████╗ ██╗     ███████╗ █████╗ ██╗
  ████╗ ████║██╔══██╗██╔══██╗██║     ██╔════╝██╔══██╗██║
  ██╔████╔██║███████║██████╔╝██║     █████╗  ███████║██║
  ██║╚██╔╝██║██╔══██║██╔═══╝ ██║     ██╔══╝  ██╔══██║██║
  ██║ ╚═╝ ██║██║  ██║██║     ███████╗███████╗██║  ██║██║
  ╚═╝     ╚═╝╚═╝  ╚═╝╚═╝     ╚══════╝╚══════╝╚═╝  ╚═╝╚═╝
                      F A B R I C
         Programmable State Intelligence Platform
```

## The gap we are closing

Permissioned ledgers are excellent at one thing: agreeing on **what happened**,
durably, privately, with accountability. They are deliberately indifferent to
**what should happen next**. That second question — the intelligent one — is
currently solved outside the ledger, by humans, scripts, and increasingly by AI
agents, and then hand-carried back in as opaque transactions.

This produces three failures that every serious multi-party system eventually
hits:

1. **Intent loss.** The transaction records the *effect* of a decision, not the
   decision. Why this value, for this party, under which authority, in response
   to which state? It is gone.
2. **Implicit authority.** An agent or script can hold a signing key without
   anyone having declared what it is allowed to *decide*. Policy lives in
   slack channels and runbooks.
3. **Unverifiable intelligence.** If automation proposes a state change, no peer
   can independently reproduce or explain the proposal before endorsing it.

AI makes each failure worse, faster. An agent that can read and write shared
state without an explicit, auditable decision contract is not a feature — it is
a governance incident waiting for a trigger.

## The bet

**MapleAI Fabric makes the decision itself a first-class, verifiable state
object.**

We keep the entire Fabric platform — execute–order–validate, channels, private
data collections, MSPs, pluggable consensus, the chaincode ecosystem — and add a
deterministic **intent layer** around it. An *intent* declares, in machine- and
human-readable form:

- **who** is asking (identity, MSP, roles),
- **what** state transition is proposed (reads, predicates, effects),
- **why** it is justified (preconditions over the current state),
- **under which authority** it may proceed (MSP quorum, role gates),
- and **how risky** it is, so that borderline cases are routed to review rather
  than silently approved.

The intent layer evaluates that contract deterministically and returns an
explainable verdict — ALLOW, REVIEW, or DENY — with ordered reasons and a
canonical SHA-256 digest. The digest is the anchor: the reasoning can be
committed, logged, or referenced on-chain without putting a model inside
consensus.

```
 state exists  ──►  intent proposed  ──►  deterministic evaluation  ──►  verdict + digest
 (ledger)           (human / agent /        (authority, predicates,       (auditable,
                     policy engine)          effects, risk policy)         reproducible)
                                                                              │
                                          endorsed Fabric transaction  ◄──────┘
```

## Design laws

These are constraints we do not trade away, even for a compelling demo.

1. **Determinism is non-negotiable.** Intent evaluation is a pure function of
   the intent and the observed state. No sampling, no wall-clock dependence, no
   model call at decision time. Any party can recompute any verdict.
2. **Authority is explicit.** If an intent does not name the identity and quorum
   entitled to execute it, it cannot be allowed. Implicit privilege is a defect.
3. **Every decision is explainable.** A verdict comes with ordered, human-readable
   reasons and a stable digest. "The model said so" is not a reason.
4. **Intelligence lives above consensus, never inside it.** MapleAI additions
   must not change wire formats, capability identifiers, or ledger semantics.
   A Fabric network must not be able to tell the difference at the protocol layer.
5. **Compatibility is a feature.** Binary names, Docker labels, MSP IDs and
   channel configuration remain stable so existing deployments, chaincode and
   SDKs keep working.
6. **Attribution is honest.** We are a fork. We say so, keep upstream notices,
   and never imply Hyperledger Foundation endorsement.

## Architecture in three layers

### 1. State fabric (inherited, unmodified at the protocol level)

Channels, world state, private data, endorsement policies, ordering service,
membership. This is Hyperledger Fabric, with the identity of MapleAI Fabric
layered on top. It is the shared memory of a multi-party system and the source
of truth for every decision.

### 2. Intent layer (`pkg/stateintel`)

A small, dependency-light Go library that treats a state transition as a
structured, reviewable object: authority, preconditions, effects, risk policy,
and a canonical audit digest. It is deterministic by construction and small
enough to audit in an afternoon. It gives integrators primitives — not a
platform lock-in — to build approval workflows, agent guardrails, and
pre-flight checks in front of the ledger.

### 3. Operator surface (`maple` CLI)

`maple intel eval|lint|digest` makes the intent layer usable from a terminal,
a CI pipeline, or an agent loop. Verdicts are machine-readable; exit codes are
stable; the digest is reproducible. This is the seam where intelligent systems
meet governance.

## What we ship now

- MapleAI identity across the repository, documentation, build system and
  release artifacts.
- `github.com/mapleaiorg/fabric` as the canonical module path, with a documented
  `replace` path for downstream Go consumers.
- `pkg/stateintel`: deterministic intent evaluation with authority/quorum,
  predicates, effects, risk scoring, ordered explanations and canonical digests.
- `cmd/maple`: the operator CLI for evaluating intents before they become
  transactions.
- MapleAI-branded docs, GitHub workflows, container namespace and brand assets.

## Research and roadmap

Directions we are actively exploring (not yet shipped, and deliberately outside
the consensus path):

- **Policy synthesis:** derive intent predicates and authority requirements from
  observed contract behaviour and governance documents, for human review.
- **Decision provenance:** link intent digests to transactions and to the
  evidence that justified them, without leaking private data.
- **Agent guardrails:** signed intent envelopes, spend/velocity limits, and
  review routing for autonomous operators.
- **Explainability upgrades:** richer reason graphs that a reviewer can diff
  between two candidate intents.
- **State intelligence observability:** metrics and audit views for how often
  decisions are reviewed, denied, or overridden.
- **Fabric CA / gateway integration:** first-class issuance and submission of
  intents by client applications and agent runtimes.

## Non-goals (for now)

- Relicensing or stripping upstream copyright — never.
- Changing protocol identifiers, consensus, ledger formats, or chaincode labels.
- Claiming Hyperledger Foundation endorsement.
- Putting non-deterministic models inside the endorsement path. Intelligence
  proposes; deterministic verification disposes.
- Replacing Fabric's security model with "the AI is trustworthy".

## How we will know it is working

- A network operator can answer *"why did this transaction happen, under whose
  authority, and was it reviewed?"* from intent records and digests alone.
- A reviewer can reproduce any decision bit-for-bit from intent + state.
- An agent can be granted the ability to *propose* without the ability to
  *decide* — and that boundary is enforced by construction, not convention.
- Existing Fabric deployments can adopt the intent layer incrementally, with no
  flag day and no protocol change.

## Get involved

- Read [`README.md`](README.md) to build and try the CLI.
- Read [`ATTRIBUTION.md`](ATTRIBUTION.md) for licence and fork rules.
- Open an issue, a discussion, or a pull request: <https://github.com/mapleaiorg/fabric>.
- Security reports: [`SECURITY.md`](SECURITY.md).

---

*State is the substrate. Intent is the program. Intelligence is the operator.*
