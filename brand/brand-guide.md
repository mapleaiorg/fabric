# MapleAI Fabric — Brand Guide

> **State is the substrate. Intent is the program. Intelligence is the operator.**

This guide defines how MapleAI Fabric is named, drawn and spoken about. It
exists so that every surface — docs, CLI, release artifacts, decks, blog posts —
feels like one product, and so that our upstream obligations are never blurred.

## 1. Name

| Use | Correct | Avoid |
|-----|---------|-------|
| Product | **MapleAI Fabric** | Maple AI Fabric, MapleAI-Fabric, Maple Fabric, Fabric by MapleAI |
| Organisation | **MapleAI** | Maple AI, MapleAI Org |
| Repository | `mapleaiorg/fabric` | `mapleai/fabric` |
| Tagline | **Programmable State Intelligence** | "AI blockchain", "smart ledger" |
| First mention in prose | "MapleAI Fabric, an independent distribution of Hyperledger Fabric" | implying it is an official Hyperledger project |

The name is always written **MapleAI Fabric**, with two capital letters in
"MapleAI" and no hyphen between "MapleAI" and "Fabric". Typos such as
"MapelAI" are never intentional.

Grammatical notes:

- "MapleAI Fabric" is singular: *MapleAI Fabric is a platform…*
- Do not shorten to "Fabric" when the context could be confused with upstream
  Hyperledger Fabric. In technical contexts where upstream is meant, say
  "Hyperledger Fabric" explicitly.
- The CLI is `maple`, the command group is `maple intel`, the library is
  `pkg/stateintel`.

## 2. Tagline and messaging hierarchy

1. **Tagline:** Programmable State Intelligence.
2. **One-liner:** An independent, Apache-2.0 distribution of Hyperledger Fabric
   that makes state transitions verifiable, explainable and safe for intelligent
   automation.
3. **Proof points:** deterministic intent evaluation · explicit authority and
   quorum · explainable ALLOW/REVIEW/DENY decisions · canonical SHA-256 audit
   digests · protocol-compatible with Fabric.

Messaging pillars, in order: **determinism**, **authority**, **explainability**,
**compatibility**, **honest attribution**. Lead with engineering substance; no
"magic AI" claims.

## 3. Visual identity

### Palette

| Role | Name | Hex |
|------|------|-----|
| Primary | Maple Ember | `#C2410C` |
| Primary bright | Ember Light | `#F97316` |
| Deep background | Lattice Ink | `#0B1220` |
| Surface | Substrate Slate | `#1E293B` |
| Accent warm | Intent Amber | `#F59E0B` |
| Accent cool | Signal Blue | `#0EA5E9` |
| Text on dark | Ice | `#E2E8F0` |
| Muted text | Slate Mist | `#94A3B8` |

Gradient signature (primary): `#E11D48 → #F97316 → #F59E0B` on `#0B1220`.
Cool accents (`#0EA5E9`) are used sparingly for "verification" moments — the
deterministic check layer — never as the dominant colour.

### Marks

- **Mark** (`mapleai-fabric-mark.svg`): the maple-leaf lattice on Lattice Ink.
  Minimum size 24 px; clear space ≥ 25% of the mark's height.
- **Logo** (`mapleai-fabric-logo.svg`): mark + wordmark + tagline for
  horizontal, light-on-dark surfaces.
- **Banner** (`mapleai-fabric-banner.svg`): wide hero for README and talks.

Do **not** recolour the mark outside the palette, stretch it non-uniformly,
add drop shadows, rotate it, or place it on low-contrast photography. Do not
combine it with Hyperledger marks or suggest joint branding.

### Typography

- UI / headings: system sans stack (`ui-sans-serif`, `system-ui`, `Inter`,
  `Segoe UI`, sans-serif). Medium-to-bold weights, tight tracking for headings.
- Terminal, code, digests: monospaced (`ui-monospace`, `SFMono-Regular`, `Menlo`,
  `monospace`). Digests are always shown lowercase hex.

### Motifs

The **lattice** (weave lines crossing the leaf) represents state fabric; the
**node** (small circles on lattice intersections) represents intent evaluation;
the **digest** (a short hex string) represents the audit anchor. Use motifs
sparingly and only where they clarify the architecture.

## 4. Voice

- **Precise over promotional.** Say what is true, what is deterministic, and
  what is explicitly out of scope.
- **Engineering honesty.** Name trade-offs, compatibility guarantees and
  limitations. "Not shipped yet" is an acceptable sentence.
- **Explainability is the product message.** Every claim about intelligence
  should come with how it is verified or reviewed.
- **No anthropomorphism of the ledger.** Fabric doesn't "think"; the intent
  layer evaluates; humans and agents decide within declared authority.
- **Attribution is non-negotiable.** Link upstream where upstream semantics are
  described, and state clearly that this is an independent fork.

## 5. Trademark and attribution rules

- "Hyperledger", "Hyperledger Fabric" and related marks belong to their owners.
- MapleAI Fabric is an independent distribution and is **not** endorsed by the
  Hyperledger Foundation / LF Decentralized Trust. Never imply otherwise.
- Keep upstream copyright headers, `LICENSE`, `NOTICE` and links intact.
- When describing compatibility, use "compatible with Hyperledger Fabric" or
  "a distribution of Hyperledger Fabric" — never "official".
- Do not alter or remove the upstream attribution carried in
  [`../NOTICE`](../NOTICE) and [`../ATTRIBUTION.md`](../ATTRIBUTION.md).

## 6. Surface quick reference

| Surface | Branding |
|---------|----------|
| README / docs | Full name, banner, tagline, upstream attribution note |
| CLI (`maple`) | `MapleAI Fabric` in version output; `maple intel` command group |
| Node binaries | Version output adds `Distribution: MapleAI Fabric`; binary names unchanged |
| Docker images | `mapleai/fabric-*` namespace; `org.hyperledger.fabric` chaincode label unchanged |
| Release archives | `mapleai-fabric-<platform>-<version>.tar.gz` |
| Release notes | Lead with distribution name + version, then upstream delta |
| GitHub metadata | "MapleAI Fabric — Programmable State Intelligence" |

---

*Questions or new surface types: open an issue at
<https://github.com/mapleaiorg/fabric>.*
