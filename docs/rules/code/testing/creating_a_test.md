# Rule: Creating a Test

## Summary

A test states a behaviour in Given/When/Then, proves it with real data, and fails when
the behaviour breaks. If it would still pass with the thing it guards removed, it is not
a test — it is decoration.

## The Rule

### Structure

1. **Test by feature, not by type.** One file covers a feature across its types, rather
   than one file per class.
2. **BDD.** Each behaviour is Given / When / Then, in a plain human-readable name.
3. The name states the **intention**, not the mechanism — what must be true for a player
   or a caller, not which method was called.

### Data

4. **Never mock or fake data.** Use real entries, or an in-memory instance you mutate.
   Never the production database.
5. **Assert purity.** A test that hands data to a system must check the system did not
   clone away, or mutate, what it was given. Identity assertions (`toBe`) are how a shared
   authored row is caught being edited in place.

### Independence

6. **Idempotent, side-effect free, order-independent, parallelizable.**
7. **Isolated in both directions.** The suite that asserts on shared singleton state resets
   it — _and_ a suite
   must arrange what it needs rather than inheriting it. Both failures look like a passing
   test until someone runs the file alone.
8. **Run it alone before believing it.** `bun test <one file>` and `bun test <its dir>`,
   not only the full suite.

### Determinism

9. **No non-deterministic dependencies.** No ad-hoc `Math.random`, no raw platform timers.
   Use `orc.rng` named streams and `orc.time` timers — both expose reseed/injection seams,
   and guardrail meta-tests enforce it.
10. **Assert the bound, not the outcome.** "It resolves" is true with or without a deadline.
    Assert elapsed time, a cap, a count — something that fails when the guard is deleted.

### Proof

11. **Prove the test can fail.** Remove or disable the thing under test and confirm this
    test — and ideally only this test — goes red. A test never seen failing has not been
    shown to test anything.
