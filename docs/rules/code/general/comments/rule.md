# Rule: Comments are the exception, not the default

## Summary

Do NOT comment code by default. A good name is the documentation. Comment only
where a reader would otherwise be misled, and keep it to a line or two.
Interfaces are the one place where more explanation is welcome.

## The Rule

1. **Default to no comment.** Write the code so it does not need one.
2. **Names carry the meaning.** A variable, field, function or type whose purpose
   is unclear gets renamed or decomposed. A comment is not a substitute for
   either.
3. **Interfaces may be documented.** Contract interfaces are the public surface
   other code is written against, so a short description per interface — and per
   field where the type genuinely does not convey it (units, ranges, ownership,
   an invariant) — is welcome. Still brief.
4. **Comment only what the code cannot say.** Legitimate cases, all rare:
   - a non-obvious _why_ behind a deliberate choice a reader would otherwise
     "fix" (a workaround for a real bug, an ordering constraint, a deliberate
     inefficiency)
   - a landmine: a trap that has already cost someone a debugging session
   - a unit, range or invariant a type cannot express
5. **No narration.** Never restate the line below, never write section banners,
   never explain what a well-named function does.
6. **No essays.** If an explanation needs a paragraph, it belongs in the feature
   or plan doc under `docs/`, not in the source.
7. **Doc links sparingly.** At most one pointer to `docs/...` per file, and only
   where a reader genuinely needs the wider context. Not per function.
8. **Never leave a comment behind after changing the code it describes.** Update
   it or delete it in the same edit.
