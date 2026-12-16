---
name: shell-json-jq
description: Shell scripts parse and filter JSON with jq only — never python3 -c or node -e for glue.
---

# Shell JSON = jq

## Final desire

Any **bash/sh** path that reads JSON from a file, pipe, or HTTP body uses **`jq`**. No interpreter one-liners (`python3 -c`, `node -e`, Ruby, Perl) for product or e2e shells.

## Law

1. **Require `jq`** when a script needs JSON; fail early with a clear message if absent.
2. Prefer **streaming filters** (`jq -r`, `jq -c`) over dumping full documents into another language.
3. Keep complex transforms in **Go (`ogt`)** when they outgrow a filter (hashing, multi-file inventories, rule engines).
4. Do not reintroduce Python “because the filter is hard” — either write a better `jq` expression or move the logic into `ogt`.
