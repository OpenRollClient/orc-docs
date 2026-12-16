---
name: orc-back-dev
description: Review a Go and PocketBase collection change from migration through hooks, tests and the consuming service.
---

# ORC backend development

Adapt the ORC layout to the host project. Find the nearest existing collection before proposing a new one.

1. Put fields, indexes and collection access rules in a timestamped migration under `back/pb_migrations/`.
2. Put Go logic in `back/internal/<domain>/`. Register hooks explicitly in the application registry for decisions that depend on other rows.
3. Cover pure functions with adjacent `*_test.go` files. Exercise both permitted and denied operations.
4. Keep API access in a service. The view subscribes to that service.

Record the migration, registration point, test command and observed outcomes in the handoff.
