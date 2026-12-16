---
name: ogt-cli
description: >-
  Inspect a documentation checkout with OpenGameTools and report work by status.
---

# OGT CLI Reference

Docs progress: **`orc-docs`** + `ogt docs` — never edit `feature.md` or a sealed `task.md` (only `draft` is the AI authoring window).

Run from the target checkout. Start with discovery. Confirm the task path before a move and preview it without --write.

~~~sh
ogt docs areas --root .
ogt docs tree --root .
ogt docs todo --recursive --all --root .
ogt docs guard --structure --root .
~~~
