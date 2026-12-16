---
name: orc-front-dev
description: >-
  Check reactive tween reads and browser visibility when measuring a Svelte UI.
---

# ORC front development

## Svelte 5 / Threlte gotchas

- Wrap anime.js (and other tween-lib) reads inside `$effect` with `untrack()` —
  otherwise the effect re-triggers itself.

**Use a visible window.** A hidden or occluded tab gets no `requestAnimationFrame`,
so `orc.time` stays 0, fps reads 0, tweens freeze mid-flight and every state
readout goes stale — indistinguishable from a bug.
Check `document.visibilityState` before diagnosing a frozen tween. Compare the same interaction in a visible tab and record the browser and observed frame timing.
