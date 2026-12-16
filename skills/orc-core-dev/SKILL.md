---
name: orc-core-dev
description: >-
  Review TypeScript service comments and deterministic tests using the ORC development conventions.
---

# ORC core development

## Tests

- bun:test; `core/bunfig.toml` preloads `src/tests/setup.ts` — it news up a global
  `OpenRollClient` and adds custom matchers (`toHaveFlag`).
- Determinism is enforced by guardrail meta-tests (no ad-hoc `Math.random`, no raw
  platform timers — use `orc.rng` streams and `orc.time` timers; both expose
  reseed/setRng seams for tests).
- BDD Given/When/Then, test by feature, real entries over fabricated data.

## Comments: default to none

Names are the documentation. Do NOT narrate code, do NOT write section banners,
do NOT explain what a well-named function does. Comment only a non-obvious _why_,
a trap that already cost a debugging session, or a unit/range/invariant a type
cannot express — a line or two, rarely. Interfaces may carry a short doc comment
and per-field notes where the type genuinely does not convey it.

If a name needs a comment to be understood, rename it or split it up.
Explanations longer than a couple of lines belong in `docs/`, not the source.
Full rule: `docs/rules/code/general/comments/rule.md`.
