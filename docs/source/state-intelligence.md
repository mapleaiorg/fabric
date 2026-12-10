<!--
Copyright MapleAI and contributors 2026.
SPDX-License-Identifier: Apache-2.0
-->

# Programmable State Intelligence

**Audience**: Architects, application developers, smart contract developers,
platform operators

**MapleAI Fabric** is a distribution of Hyperledger Fabric with a focus on
permissioned, verifiable state and multi-party automation. This topic describes
*programmable state intelligence*: a deterministic, auditable intent layer that
sits in front of state-changing chaincode invocations.

> **Scope and disclaimer.** The `pkg/stateintel` package and the `maple` CLI are
> an **application-layer** capability. They do not alter chaincode execution,
> endorsement policy, ordering, validation, consensus, or ledger contents. They
> evaluate a proposal offline against a caller-supplied state snapshot and
> explicit authority evidence. Nothing is submitted to the network by these
> tools, and an `ALLOW` decision is not a transaction.

## Why deterministic state intelligence

Automation — including AI agents, workflow engines and batch jobs — increasingly
proposes changes to shared business state. A permissioned ledger gives those
proposals one strong property: every participant can verify the same state. What
is usually missing is a way to make a *proposal itself* a first-class, reviewable
artifact:

* **What did the agent intend to change, and why?** An opaque "invoke this
  chaincode with these bytes" request cannot be reviewed before execution.
* **Which authority approved it?** Endorsement signatures prove execution, not
  intent. A separate, explicit approval record is often required by governance.
* **Would the change have been valid when proposed?** If preconditions are only
  checked inside chaincode at commit time, rejected proposals are indistinguishable
  from stale ones after the fact.
* **Can we reproduce the decision later?** Auditors need a stable address for the
  proposal and for the decision, not a screenshot of an approval UI.

A **state intent** answers these questions. It is a declarative document that
pins the channel, chaincode, function and arguments; declares the read-set it
reasons about; states the preconditions that must hold; states the authority that
must have signed off; and lists the effects it proposes. Evaluation produces a
deterministic **decision**: ALLOW, DENY or REVIEW, with a bounded risk score,
ordered reasons and canonical SHA-256 digests of the intent, the state snapshot
and the decision.

The result is *intelligence about state transitions* that can be linted in CI,
hashed into an audit trail, replayed months later, and gated on explicit
authority — without any node trusting a central decision service.

## Anatomy of a state intent

An intent is data, never code. It can be serialized, reviewed, approved, hashed
and archived before anybody applies it.

```yaml
apiVersion: stateintel.mapleai.io/v1
id: transfer-asset-001
channel: supplychain
chaincode: assetcc
function: TransferAsset
description: Transfer asset A from Alice to Bob after provenance and version checks.
args: [asset:A, alice, bob]
reads:
  - audit.transfer.count
  - asset:A.escrow
  - asset:A.owner
  - asset:A.status
  - asset:A.version
authority:
  requiredMSPs: [Org1MSP, Org2MSP]
  requiredRoles: [endorser]
  quorum: 2
preconditions:
  - key: asset:A.owner
    op: "="
    value: alice
  - key: asset:A.status
    op: "="
    value: ACTIVE
  - key: asset:A.version
    op: ">="
    value: "3"
  - key: asset:A.escrow
    op: absent
effects:
  - op: set
    key: asset:A.owner
    value: bob
  - op: set
    key: asset:A.version
    value: "4"
metadata:
  changeTicket: CHG-2041
  proposedBy: agent-procurement-7
```

| Field | Meaning |
| --- | --- |
| `apiVersion` | Intent schema version. May be omitted; defaults to `stateintel.mapleai.io/v1`. Any other value is rejected. |
| `id` | Stable identifier of the proposal. Required. |
| `channel` | Target channel. Required; must match the state snapshot channel. |
| `chaincode`, `function`, `args` | The invocation the intent corresponds to. |
| `description` | Optional human-readable summary. |
| `reads` | Declared read-set: every key this intent reasons about. Precondition keys and effect keys should appear here so that data dependencies are explicit. |
| `authority` | Identities that must have authorized the proposal (`requiredMSPs`, `requiredRoles`, `quorum`). |
| `preconditions` | Predicates over current state that must all hold. Semantically a set: order does not matter. |
| `effects` | Proposed mutations (`set`/`delete`). Order is significant: it is the order in which effects are applied, and the last write to a key wins. |
| `metadata` | Free-form annotation covered by the intent digest (ticket IDs, proposing agent, model identifiers, ...). |

### Document formats

`maple intel` and the Go package accept JSON or YAML. The format is detected from
the first non-whitespace byte: `{` or `[` means JSON, anything else is parsed as
YAML. Both are decoded strictly — **unknown fields are rejected** — so a typo in
a security-relevant field cannot be silently ignored.

A **state snapshot** is the world state the intent is evaluated against:

```json
{
  "channel": "supplychain",
  "keys": {
    "asset:A.owner": "alice",
    "asset:A.status": "ACTIVE",
    "asset:A.version": "3"
  }
}
```

Keys and values are opaque strings, matching the byte semantics of a Fabric
key/value world state. A declared read key may be missing from the snapshot only
if some precondition explicitly asserts it is `absent`; otherwise the snapshot is
incomplete for this intent and evaluation denies.

**Authority evidence** is a list of signers. A signer is an identity that has
already been authenticated by the caller (for example an endorsement identity or
an off-chain approval record):

```yaml
signers:
  - subject: alice@org1.example.com
    mspId: Org1MSP
    roles: [admin, endorser]
  - subject: bob@org2.example.com
    mspId: Org2MSP
    roles: [endorser]
```

A bare YAML/JSON sequence of signers is also accepted. The package does **not**
verify signatures: it consumes evidence that the caller has already verified.
Two entries with the same MSP ID and subject are the same identity and are
counted once (roles are unioned).

## Intent lifecycle

```
  ┌──────────┐   ┌──────────┐   ┌──────────┐   ┌────────────┐   ┌──────────┐
  │ Propose  │──▶│  Lint    │──▶│  Digest  │──▶│  Evaluate  │──▶│  Apply / │
  │ (agent)  │   │ (schema) │   │ (identity│   │ (state +   │   │  escalate│
  └──────────┘   └──────────┘   └──────────┘   │  authority)│   └──────────┘
                                               └────────────┘
```

1. **Propose.** An agent, workflow or operator produces an intent document. The
   intent is declarative and reviewable before anything executes.
2. **Lint.** Static schema and hygiene checks. Lint never reads state; it catches
   malformed operators, missing required fields, writes outside the declared
   read-set, duplicate declarations and unguarded mutations.
3. **Digest.** The canonical SHA-256 digest of the intent is its audit address.
   It is stable across JSON/YAML formatting and across reordering of the
   semantically unordered fields, so it can be stored in tickets, approval
   systems and append-only logs.
4. **Evaluate.** The intent is evaluated against a state snapshot and the
   authority evidence collected for it. The result is a decision artifact.
5. **Apply or escalate.** An ALLOW decision can be honored by submitting the
   corresponding transaction through the normal Fabric path; a REVIEW goes to a
   human or stricter policy; a DENY is refused and the reasons explain why.
   Persisting the decision and its digest alongside the transaction gives a
   complete, reproducible audit story.

The layer is deliberately usable in stages: `lint` and `digest` alone are useful
in a pull-request CI pipeline before any evaluation service exists.

## Authority model

Authority requirements are declared in the intent and satisfied by explicit
signer evidence. The model is intentionally simple and auditable:

* **`requiredMSPs`** — every listed MSP ID must be represented by at least one
  supplied signer. All-of semantics.
* **`requiredRoles`** — every listed role must be held by at least one supplied
  signer. All-of semantics.
* **`quorum`** — the minimum number of **distinct eligible signers**, where a
  signer is eligible if it belongs to a required MSP or holds a required role.
  When no MSPs and no roles are required, every supplied signer is eligible.
  `0` means no quorum requirement.

```
authority:
  requiredMSPs: [Org1MSP, Org2MSP, Org3MSP]
  requiredRoles: [admin, approver]
  quorum: 3
```

**Authority is never assumed.** An intent that declares no authority
requirements is denied by default. A policy may opt into scoring such intents
instead (`allowUnauthorized`), which adds a large risk penalty and typically
lands in the REVIEW band; it never silently makes an unauthenticated intent look
safe. Omitting `--authority` from the CLI is treated like supplying no signers:
any requirement is unmet and the decision is DENY.

Signer identity is `(MSP ID, subject)`; equal subjects in different MSPs are
different identities. When `subject` is empty, the MSP ID is used, so at most one
anonymous signer per MSP is counted. Empty or malformed MSP IDs, subjects and
roles are rejected as invalid evidence rather than ignored.

## Preconditions and effects

### Precondition operators

| Operator | Semantics |
| --- | --- |
| `=` | Exact byte-for-byte string equality with the predicate value. |
| `!=` | Exact byte-for-byte string inequality. |
| `exists` | The key is present in the snapshot. Must not carry a value. |
| `absent` | The key is absent from the snapshot. Must not carry a value. |
| `>`, `>=`, `<`, `<=` | Numeric comparison. Both operands must be decimal literals. |

Numeric comparisons are **exact**: operands are parsed as arbitrary-precision
decimal rationals (`math/big.Rat`), never as floating point. Accepted literals
are an optional sign, an integer part with an optional fraction (or a bare
fraction such as `.5`), and an optional power-of-ten exponent — for example
`3`, `-1.5`, `.5`, `1e3`. Fractions (`1/2`), hexadecimal floats, digit
separators and non-finite values are rejected. A numeric comparison whose operand
is not a decimal literal is a fatal finding, not a silent false.

Preconditions are evaluated in canonical order (sorted by key, then operator,
then value). A missing key referenced by a comparison other than `exists` /
`absent` produces a fatal `precondition.missing_state` finding. A predicate that
does not hold produces a fatal `precondition.failed` finding that quotes the
observed value.

### Effects

| Effect | Meaning |
| --- | --- |
| `set` | Write a value to the key. An empty value is a legitimate value to write. |
| `delete` | Delete the key. Must not carry a value. |

Effects are declarative: the layer validates and explains them but never applies
them. Effect order is significant (last write to a key wins), so the intent
digest preserves it.

Advisory checks that still allow a decision include:

* an effect on a key outside the declared read-set (`effect.unscoped`, risk +5 per
  effect, capped at +15);
* a key written more than once (`effect.duplicate`, risk +5 per duplicate, capped
  at +10);
* a precondition reading a key outside the declared read-set
  (`precondition.unscoped`, risk +5 per predicate, capped at +10).

These are warnings rather than failures because they are often intentional in
migrations, but they are visible in the decision and they raise risk.

## Decision semantics

Evaluation proceeds in a fixed sequence of phases so that the explanation order
is deterministic:

1. **State phase.** The snapshot channel must match the intent channel, and every
   declared read key must be present unless a predicate asserts it is absent.
2. **Authority phase.** Required MSPs, required roles and quorum are checked
   against the canonical signer set.
3. **Precondition phase.** Predicates are evaluated in canonical order.
4. **Effect phase.** Effects are checked for scope, duplicate writes,
   policy-protected prefixes and the per-intent effects limit.
5. **Risk phase.** A bounded risk score is accumulated from deterministic
   factors; the policy thresholds decide whether it escalates the verdict.

**A single fatal finding forces DENY.** Otherwise the policy thresholds decide
between ALLOW, REVIEW and DENY. The final reason is always a summary with
severity matched to the verdict (`INFO` for ALLOW, `WARNING` for REVIEW,
`FATAL` for DENY).

| Verdict | Meaning | CLI exit code |
| --- | --- | --- |
| `ALLOW` | Authorized, preconditions hold, residual risk below the review threshold. | 0 |
| `DENY` | At least one fatal finding, or the deny risk threshold was reached. | 1 |
| `REVIEW` | Structurally sound and authorized, but residual risk requires explicit review. | 2 |

### Risk model

Risk is a deterministic integer in `[0, 100]`. Scores are additive, capped
per category and then capped globally. The decision always includes a
`policy.risk_factors` reason itemizing the exact contribution of each factor.

| Factor | Weight |
| --- | --- |
| Mutating intent (has at least one effect) | +10 |
| Effect breadth | +5 per effect, capped at +25 |
| Delete effects | +15 per delete, capped at +30 |
| No preconditions on a mutating intent | +10 |
| No authority requirements, when the policy allows them | +40 |
| Unscoped effects | +5 each, capped at +15 |
| Duplicate effects | +5 each, capped at +10 |
| Unscoped preconditions | +5 each, capped at +10 |

Read-only intents (no effects) start at risk 0. They still require authority by
default; under `allowUnauthorized` they carry no unauthorized-mutation penalty
because nothing is mutated.

### Policy

| Field | Default | Meaning |
| --- | --- | --- |
| `reviewRiskThreshold` | 40 | Inclusive risk score at which an otherwise valid intent becomes REVIEW. |
| `denyRiskThreshold` | 80 | Inclusive risk score at which an otherwise valid intent is denied by policy. Must be greater than the review threshold. |
| `maxEffects` | 32 | Maximum number of proposed effects; intents above it are denied. |
| `allowUnauthorized` | false | When true, intents without authority requirements are scored (+40 risk) instead of denied. |
| `protectedKeyPrefixes` | empty | Key prefixes intents must never write, regardless of authority. Matched effects are fatal. |

A zero-valued policy selects the defaults. Invalid policies (out-of-range
thresholds, review not below deny, negative effect limit, empty protected prefix)
are rejected when the evaluator is constructed, so evaluation cannot fail for
configuration reasons later.

## Determinism and canonical digests

Determinism is a security property of the layer: the same intent evaluated
against the same snapshot and signers must produce the same decision artifact on
every machine. The package guarantees:

* **No randomness.** Nothing in the evaluation path uses random values or
  map-iteration order.
* **No clock dependency.** Wall-clock time is only read when the caller injects a
  clock (`WithClock`, `--now`). The resulting `evaluatedAt` timestamp is
  excluded from the decision digest, so it can never perturb reproducibility.
* **Stable ordering.** Reasons are grouped by evaluation phase; within a phase
  they follow declaration or canonical (sorted) order.
* **Canonical JSON.** Compact UTF-8 JSON with HTML escaping disabled, struct
  fields in declaration order, map keys sorted lexicographically by
  `encoding/json`, no insignificant whitespace.
* **Domain-separated SHA-256.** A digest is
  `sha256(domain + "\x00" + canonicalJSON)`, rendered as `sha256:<lowercase hex>`.
  Domains are versioned: `mapleai.stateintel.intent.v1`,
  `mapleai.stateintel.state.v1`, `mapleai.stateintel.decision.v1`.

**Digest invariance.** The intent digest is invariant under reordering of
`reads`, `preconditions`, `requiredMSPs` and `requiredRoles`, and under
JSON-vs-YAML formatting. It changes when a semantically significant field changes,
including metadata, effect order, authority requirements and the schema version.
The decision digest additionally covers the verdict, the risk score, the ordered
reasons and the effective policy, and excludes the evaluation timestamp.

The canonicalization contract is part of the API: external audit systems that
verify digests depend on it. See `pkg/stateintel/doc.go` for the authoritative
package documentation and `pkg/stateintel/digest.go` for the implementation.

## The `maple` command-line tool

`maple` is a thin, deterministic front end over `pkg/stateintel`. It never
contacts a peer and never submits a transaction.

```bash
go build -o bin/maple ./cmd/maple
```

Every subcommand is also a library call; the CLI contains no duplicated
evaluation logic.

### `maple version` and `maple banner`

```console
$ maple version
MapleAI Fabric latest — Programmable State Intelligence
  Version:          latest
  Commit SHA:       development build
  Go version:       go1.27.5
  OS/Arch:          darwin/arm64
  Docker namespace: mapleai
  State intent API: stateintel.mapleai.io/v1
```

`maple banner` prints the ASCII banner and tagline. Both commands are
deterministic; `Version` and `CommitSHA` are injected by the build.

### `maple intel lint`

Static validation and hygiene checks. It does not read state.

```console
$ maple intel lint -f intent_invalid.yaml
Intent:    bad-intent
Problems:  11 (6 fatal)
SEVERITY   FIELD                   MESSAGE
FATAL      channel                 intent channel is required and must be a printable UTF-8 string without whitespace
FATAL      preconditions[0].op     unsupported predicate operator "~=" (supported: =, !=, exists, absent, >, >=, <, <=)
FATAL      preconditions[1].value  predicate operator "exists" must not carry a value
FATAL      preconditions[2].value  value "three" is not a decimal number
FATAL      effects[0].value        delete effect on key "asset:A.owner" must not carry a value
FATAL      authority.quorum        authority quorum -2 must not be negative
WARNING    preconditions[0].key    precondition key "asset:A.version" is not part of the declared read-set
WARNING    preconditions[1].key    precondition key "asset:A.owner" is not part of the declared read-set
WARNING    preconditions[2].key    precondition key "asset:A.version" is not part of the declared read-set
WARNING    effects[0].key          effect key "asset:A.owner" is not part of the declared read-set
WARNING    authority.requiredMSPs  duplicate required MSP ID "Org1MSP"
```

A clean intent prints a single OK line and exits 0. `lint` exits 1 when at least
one fatal problem exists (warnings alone do not fail the command) and 2 when the
document cannot be read or parsed.

### `maple intel digest`

```console
$ maple intel digest -f intent_transfer.yaml
sha256:92b53b41e7308274c05ae87a370763031dba458f5ca9ed797bb26e93bffb26db  transfer-asset-001
```

Invalid intents are rejected rather than hashed, because a digest of a malformed
document has no audit meaning. Use `lint` to see why the document is invalid.

### `maple intel eval`

```console
$ maple intel eval -f intent_transfer.yaml -s state.json -a signers.yaml
Intent:         transfer-asset-001
Channel:        supplychain
Verdict:        ALLOW
Risk score:     20/100
Intent digest:  sha256:92b53b41e7308274c05ae87a370763031dba458f5ca9ed797bb26e93bffb26db
State digest:   sha256:51bbf0d8c81c98f1c6cb6d5aa682d56b26e4985b8e92f6e6b9842b5b60ee2298
Policy:         review >= 40, deny >= 80, max effects 32, allow unauthorised false

SEVERITY  CODE                    SUBJECT          MESSAGE
INFO      authority.satisfied     -                authority requirements satisfied by 2 signers
INFO      precondition.satisfied  asset:A.escrow   precondition "asset:A.escrow" absent satisfied: observed value is absent
INFO      precondition.satisfied  asset:A.owner    precondition "asset:A.owner" = "alice" satisfied: observed value is "alice"
INFO      precondition.satisfied  asset:A.status   precondition "asset:A.status" = "ACTIVE" satisfied: observed value is "ACTIVE"
INFO      precondition.satisfied  asset:A.version  precondition "asset:A.version" >= "3" satisfied: observed value is "3"
INFO      policy.risk_factors     policy           residual risk 20/100: mutating intent +10, effect breadth (2 effects) +10
INFO      verdict.summary         verdict          ALLOW: 0 fatal, 0 warning, 6 info finding(s); risk 20/100 (review >= 40, deny >= 80)
```

The exit code for this invocation is 0. A DENY decision explains every fatal
finding and exits 1:

```console
$ maple intel eval -f intent_deny.yaml -s state.json -a signers.yaml
Intent:         treasury-withdrawal-009
Channel:        supplychain
Verdict:        DENY
Risk score:     20/100
Intent digest:  sha256:7b8a76b903bcde73713e1a441408f44c6391d1fe6d79ffb9796dcff752511e47
State digest:   sha256:51bbf0d8c81c98f1c6cb6d5aa682d56b26e4985b8e92f6e6b9842b5b60ee2298
Policy:         review >= 40, deny >= 80, max effects 32, allow unauthorised false

SEVERITY  CODE                    SUBJECT           MESSAGE
FATAL     authority.msp_missing   Org3MSP           required MSP ID "Org3MSP" is not represented among the supplied signers
FATAL     authority.role_missing  approver          required role "approver" is not held by any supplied signer
FATAL     authority.quorum_unmet  quorum            authority quorum requires 3 distinct eligible signers but only 2 satisfied the declared requirements
INFO      precondition.satisfied  treasury.balance  precondition "treasury.balance" >= "1000000" satisfied: observed value is "1000000"
INFO      precondition.satisfied  treasury.owner    precondition "treasury.owner" = "alice" satisfied: observed value is "alice"
INFO      policy.risk_factors     policy            residual risk 20/100: mutating intent +10, effect breadth (2 effects) +10
FATAL     verdict.summary         verdict           DENY: 3 fatal, 0 warning, 3 info finding(s); risk 20/100 (review >= 40, deny >= 80)
```

A REVIEW decision exits 2 and carries the `policy.risk_review` reason explaining
which threshold the residual risk reached. In the sample corpus, the
`intent_review.yaml` rebalancing intent reaches risk 45 through effect breadth,
absence of preconditions and the mutating base score.

#### `eval` flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `-f`, `--file` | required | Intent document (JSON or YAML). |
| `-s`, `--state` | required | State snapshot document (JSON or YAML). |
| `-a`, `--authority` | none | Authority evidence (signer document). Without it, any required authority is unmet. |
| `-o`, `--output` | `table` | `table` for humans, `json` for automation. |
| `--now` | none | Optional RFC3339 evaluation timestamp. Recorded in the decision, excluded from digests. |
| `--review-threshold` | 0 (default 40) | Risk score at which a decision becomes REVIEW. |
| `--deny-threshold` | 0 (default 80) | Risk score at which a decision becomes DENY. |
| `--max-effects` | 0 (default 32) | Maximum number of proposed effects. |
| `--allow-unauthorized` | false | Score intents without authority requirements instead of denying them. |
| `--protected-prefix` | none | Key prefix intents must never write; may be repeated. |

`-o json` emits the complete decision artifact, including every reason in order,
both digests and the effective policy. It is suitable for piping into an approval
system or an append-only audit log.

### Exit codes

| Code | Meaning |
| --- | --- |
| 0 | Success; for `intel eval` the verdict is ALLOW. For `intel lint` there are no fatal problems. |
| 1 | `intel eval` returned DENY; `intel lint` found fatal problems. |
| 2 | `intel eval` returned REVIEW, or any command failed (unreadable file, malformed document, invalid flags or policy). |

Exit codes are part of the automation contract: scripts may branch on them
without parsing output. CLI diagnostics for failures go to stderr and are
prefixed with `Error:`; verdict exit codes are silent because the decision has
already been printed.

## Using the Go package

The package public surface is small and pure:

| Symbol | Purpose |
| --- | --- |
| `Intent`, `Authority`, `Predicate`, `Effect`, `Signer`, `SignerSet` | The data model. |
| `DecodeIntent`, `DecodeState`, `DecodeSigners` | Strict JSON/YAML decoding (unknown fields rejected). |
| `DetectFormat` | `json` vs `yaml` detection. |
| `Intent.Validate`, `Lint`, `ValidationError`, `Problem` | Static schema and hygiene checks. |
| `Intent.Normalize`, `Intent.Digest`, `Intent.CanonicalJSON` | Canonical form and audit address. |
| `StateSnapshot`, `NewState`, `StateSnapshot.Digest` | Snapshot model and its digest. |
| `Evaluator`, `NewEvaluator`, `NewDefaultEvaluator`, `WithClock`, `Environment` | The evaluator and its context. |
| `Evaluator.Evaluate` | Produce a `Decision`. |
| `Policy`, `DefaultPolicy`, `DefaultReviewRiskThreshold`, `DefaultDenyRiskThreshold`, `DefaultMaxEffects` | Risk configuration. |
| `Decision`, `Verdict`, `Severity`, `Reason`, `ReasonCode` constants | The decision artifact. |
| `Decision.Digest`, `Decision.CanonicalJSON`, `Digest`, `DigestPrefix` | Decision identity and digest rendering. |

```go
intent, err := stateintel.DecodeIntent(intentYAML)
if err != nil {
	return err
}
state, err := stateintel.DecodeState(stateJSON)
if err != nil {
	return err
}
signers, err := stateintel.DecodeSigners(signersYAML)
if err != nil {
	return err
}
evaluator, err := stateintel.NewEvaluator(stateintel.DefaultPolicy())
if err != nil {
	return err
}
decision, err := evaluator.Evaluate(intent, stateintel.Environment{
	State:   state,
	Signers: signers,
})
if err != nil {
	return err
}
if decision.Allowed() {
	// Persist decision.IntentDigest and decision.StateDigest alongside the
	// approved transaction, then submit it through the normal Fabric path.
}
```

`Evaluate` returns an error only for unusable input (nil intent or snapshot,
structurally invalid intent or snapshot, invalid authority evidence). Everything
else — unmet authority, failed preconditions, policy violations — is expressed as
a DENY or REVIEW **decision** with reasons, because the decision itself is the
audit artifact.

An `Evaluator` is immutable after construction and safe for concurrent use.
`Reason.Code` values are stable public constants (for example
`stateintel.CodeAuthorityQuorumUnmet`), suitable for machine assertions.

## Security model and limitations

Treat this capability as **defense in depth and audit**, not as a replacement for
on-ledger validation.

* **It does not change consensus.** An ALLOW decision is advisory to the caller.
  Fabric's own endorsement policy, validation, MVCC read-set checks and ordering
  remain the authorities over what commits. A transaction built from an ALLOW
  intent can still fail at commit time if state changes between the snapshot and
  execution.
* **Authority evidence is trusted input.** The package does not verify
  signatures, certificates or MSP configuration; it checks that the evidence
  covers the declared requirements. The caller must authenticate signers (for
  example by verifying endorsement signatures or approval service records)
  before supplying them. Garbage evidence produces a plausible-looking decision.
* **Snapshot freshness is the caller's responsibility.** Supply the snapshot from
  a known block height or sequence, and persist that provenance (the state digest
  is a content address, not a freshness proof). A stale snapshot can yield an
  ALLOW that is no longer valid — the MVCC check at commit remains the backstop.
* **Risk is a heuristic, not a proof.** The score is a bounded, deterministic
  summary of structural factors. Policy thresholds are configuration and should
  be reviewed like code. Changing them changes the decision digest, which is why
  the effective policy is embedded in every decision.
* **Policy is attacker-visible.** Anything that can control the policy controls
  the verdict band; protect the deployment configuration and pin the effective
  policy in audits.
* **The canonicalization contract matters.** External systems that verify
  digests depend on the documented canonical JSON and digest-domain rules. A
  change to them is a breaking change and requires a new digest domain/version.
* **Inputs are bounded but adversarial.** The CLI refuses documents larger than
  16 MiB and directories; YAML parsing enforces unique keys and known fields. The
  package itself performs no I/O. Extremely large state maps or effect lists are
  bounded by the per-intent effects limit and by caller policy.
* **Sensitive state values appear in explanations.** `precondition.satisfied`
  and `precondition.failed` reasons quote observed values (truncated to 64 bytes)
  so that reviews are meaningful. Decisions are permissioned artifacts and should
  be handled at the same sensitivity level as ledger data.
* **No replay protection is implied.** The intent digest identifies a proposal;
  it does not prevent the same intent from being evaluated or applied more than
  once. Idempotence and replay protection belong to the invoking workflow or
  chaincode.

## Relationship to chaincode, endorsement and consensus

* **Chaincode** executes and mutates state; intents describe what is about to be
  executed and why. A common pattern is a governance service that evaluates an
  intent, records the decision and its digests, and only then lets a client
  submit the corresponding transaction.
* **Endorsement** proves that peers executed a proposal and agreed on its
  read-write set. Intent authority requirements are an *additional*, explicit
  approval dimension: they can require approver roles or an MSP quorum that is
  broader than, narrower than, or different from the chaincode's endorsement
  policy. The two are complementary, not interchangeable.
* **Consensus and validation** remain authoritative. Because intents are
  evaluated against a snapshot, a decision can become stale; Fabric's
  transaction validation and MVCC checks are what ultimately decide whether the
  effect commits.

A practical integration is:

1. Propose the intent and lint it in CI.
2. Record the canonical intent digest in the change/approval ticket.
3. Collect authority evidence from the approval workflow.
4. Take a state snapshot at a pinned block height, evaluate, and persist the
   decision artifact (including state digest and effective policy) in an
   append-only store.
5. If ALLOW (or a REVIEW was approved), submit the transaction through the
   normal Fabric client path; attach the intent digest to the transaction
   metadata or the surrounding audit record.
6. Compare chaincode read-writes against the intent effects after commit; any
   divergence is a governance signal worth alerting on.

## Try it

The sample intents, state snapshot and authority evidence used throughout this
page ship with the package:

```bash
cd pkg/stateintel/testdata
go build -o /tmp/maple ../../../cmd/maple

/tmp/maple intel lint   -f intent_transfer.yaml
/tmp/maple intel digest -f intent_transfer.yaml
/tmp/maple intel eval   -f intent_transfer.yaml -s state.json -a signers.yaml
/tmp/maple intel eval   -f intent_deny.yaml     -s state.json -a signers.yaml
/tmp/maple intel eval   -f intent_review.yaml   -s state.json -a signers.yaml
/tmp/maple intel lint   -f intent_invalid.yaml
```

The same scenarios are exercised by `go test ./pkg/stateintel/...` and
`go test ./cmd/maple/...`, including digest-stability vectors and deterministic
replays.

## See also

* [Ledger](ledger/ledger.md) — world state, channel state and the read-write set.
* [Smart Contracts](developapps/smartcontract.md) — chaincode execution and endorsement.
* [Endorsement policies](endorsement-policies.md) — the on-ledger authority model.
* [Transaction flow](txflow.md) — how a proposal becomes a committed transaction.
* `pkg/stateintel/doc.go` — authoritative package documentation.
* `docs/source/mapleai_fabric_identity.md` — what MapleAI Fabric is and how it relates to upstream Fabric.
