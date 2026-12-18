# OGT release checks

[The source map](sources.json) pins SHA-256 digests of the original and published bytes for all 58 tool files, 13 skill files and three agents. Paths are relative to their respective checkouts. Equality means a byte copy. A mismatch requires the reviewed scope below. Never auto-refresh the lock or copy a private directory wholesale.

## Review boundaries

- 50 Go files and the nested module declaration are identical. The CLI entry point registers only docs, skills and agents. The parent module and sums include their dependency closure and local markdown-kanban replacement. The docs command adjusts help links. The ship log omits production promotion handling. Skills discovery adds the public collection directory. One test anonymizes a developer path.
- The three search and JSON skills, ast-grep reference and human report template are exact. The feature and task templates omit game-specific asset instructions.
- The docs skill excerpts workflow and board instructions, replacing private commands. The CLI skill adds runnable discovery commands. The code rules skill targets the public subset. Core and front skills extract comments, tests, motion and visibility guidance. The backend checklist adapts the migration, service and testing recipe without private exemplars.
- The three agent profiles retain role and review guidance from their canonical AGENT.md files. Private task references, other roles, orchestration and operational sections stay outside this distribution.
- The consumer is the standalone OGT command and the catalog built from its help. The game uses its own Go checkout. The board artwork is README-only and postdates the release. The shell rule omits two interpreter examples from the original release. Its revised text is pinned separately. The archive check still requires the exact tagged rule. Examples are fictional. Game implementations, feature definitions, private checks, live state, deployment configuration and unrelated commands are excluded.

## Reproduce

Use a clean Linux checkout with all tags, LF line endings, Go 1.27.3, Bun 1.4.5, Git, tar, unzip and authenticated GitHub CLI. The verification script needs no package installation. Windows users can run the suite on a Linux filesystem under WSL because upstream tests assume Unix paths and symlink creation.

```sh
bun run verify.mjs
bun run verify.mjs --release
ORC_SOURCE=/path/to/authorized/checkout bun run verify.mjs --release
```

Public CI runs the second command. Maintainers must run the third before release. The private comparison reads only mapped files and reports the first mismatch. Public CI cannot detect changes confined to the private checkout. Review any new source files separately.

The gate checks the tag identity and committed inputs, tests both Go modules, then exercises four boards in a temporary Git repository. It checks the task lifecycle, shipment ledger, blocker removal, stale claims and competing reservations. Release mode downloads the three published archives and compares the pinned checksums, file inventories, payloads and platform labels. It rebuilds each executable from separate HEAD and tag snapshots and compares both with the distributed executable. Archive timestamps are not regenerated.

For a new release, review canonical changes and privacy exclusions first. Update only reviewed path and digest pairs. Test candidate code before tagging, then update the version, tag commit and release.sha256 against the new immutable artifacts and repeat the release comparison. This is a verification workflow. It never publishes or alters a release.
