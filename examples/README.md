# Four boards you can exercise locally

[Build OGT and put it on PATH](../OGT.md) first. The four boards share one fictional workspace with seven cards and a [reader guide](guide/README.md). The old timestamps and demo identities are fixed test inputs. Keep the originals unchanged. Run the following from the repository root in Bash, then keep the same shell for all four exercises.

```sh
lab=$(mktemp -d)
cp -R examples/docs examples/guide "$lab/"
cp -R docs/agents docs/rules "$lab/docs/"
cp examples/lease.json "$lab/"
cd "$lab"
git init -q
d() { ogt docs "$@" --root .; }
d board --json
d references --strict
d guard --structure
d next --all
```

One stale-claim warning is intentional. The extra agent and rule folders let OGT validate names. The commands below change files inside the temporary directory only. No workers run.

## 1. Approve and ship a bookmark guide

[Save page](docs/reading/bookmarks/.todo/draft/save-page/task.md) starts with two unchecked criteria and a request for approval. This simulation assumes a reviewer already tested both criteria on an existing guide. Record those observations **while the card is a draft**. Only the designated human can approve the gated moves in a real project.

```sh
p=reading/bookmarks/.todo/draft/save-page
d goals --path "$p"
sed 's/\[ \]/[x]/g' "docs/$p/task.md" > checked.md
mv checked.md "docs/$p/task.md"
d goals --path "$p" --write
rm "docs/$p/.needs.human.approval"
move_page() { d move --path reading/bookmarks --task save-page --to "$@"; }
move_page pending --approved
move_page pending --approved --write
move_page in-progress --write
move_page done-in-review --write
move_page done --approved --write
move_page done-and-shipped --approved --write
d resolve-ref '<task>/save-page/task.md'
cat docs/project/release/ship-log.jsonl
```

Expect `.goals.02.02` and one local ledger record. On a real sealed card, keep evidence in a companion. If an unfinished counter blocks review, report it to the owner and arrange an authorized revision. Never edit sealed checkboxes or fabricate completion to silence a warning.

## 2. Resolve a library decision

[Night returns](docs/library/returns/.todo/blocked/night-return) depends on the accepted [return slot](docs/library/returns/.todo/done/return-slot). The remaining blockers are a desk decision, confirmation of hours and a link check.

```sh
p=library/returns/.todo/blocked/night-return
d chat --path "$p" --list
d chat --path "$p" --read 1700000000000.docs-board-verifier.ask.cutoff.md
d chat --path "$p" --append --agent human --type answer --slug cutoff --body "In this sample midnight starts a new day."
```

Assume the sample desk confirmed the hours and the reviewer checked the links. Close only those explicit requests and return the card to the queue.

```sh
rm "docs/$p/.questions.docs-board-verifier.human.cutoff" "docs/$p/.needs.human.cutoff"
rm "docs/$p/.needs.agent.docs-board-verifier.check-links" "docs/$p/.needs.action.confirm-hours"
rm docs/library/returns/human-report.md
d move --path library/returns --task night-return --to pending --write
d status --path library/returns
```

The dependency marker stays with the card. The answer travels in its local chat folder.

## 3. Recover an abandoned ordinary claim

[Chapter links](docs/publishing/index/.todo/in-progress/title-links) carries an old claim. Inspect the proposed cleanup first. The [link labels](docs/publishing/index/.todo/done-in-review/link-labels) review stays assigned independently.

```sh
d claims --reap
d claims --reap --write
p=publishing/index/.todo/in-progress/title-links
d next --agent docs-board-verifier
d claim --path "$p" --agent docs-board-verifier --write
d release --path "$p" --agent docs-board-verifier --write
d claims
```

Only the stale ordinary claim is reaped. A scoped lease survives the same operation.

## 4. Reproduce a conflicting glossary reservation

[Terms](docs/editing/glossary/.todo/pending/terms) reserves `guide/terms.md`. Inspect the [request](lease.json) and compare it with the stored [.swarm.json](docs/editing/glossary/.todo/pending/terms/.swarm.json). The generated companion adds the matching claim filename.

```sh
p=editing/glossary/.todo/pending/terms
d release --path "$p" --agent docs-board-verifier --run-id demo-run --write
d claim --path "$p" --swarm lease.json --write
sed 's/demo-/second-/g' lease.json > second.json
d claim --path editing/glossary/.todo/pending/cross-links --swarm second.json --write
```

The last command should fail with `conflicting reservation`. A second owner cannot reserve the same path or an ancestor or descendant. Release the original reservation with the matching agent and run, then retry.

```sh
d release --path "$p" --agent docs-board-verifier --run-id demo-run --write
p=editing/glossary/.todo/pending/cross-links
d claim --path "$p" --swarm second.json --write
d release --path "$p" --agent docs-board-verifier --run-id second-run --write
d guard --structure --strict
```

Expect a clean structural guard. The sandbox remains available for inspection. Return to the repository with `cd -`.

## File ownership and lifetime

The project tracks durable Markdown. The board column is the task folder’s parent. A move carries its companions and markers together.

| File | Producer and edit policy | Lifetime |
| --- | --- | --- |
| `feature.md` | Human owner sets the target. Change only during authorized co-planning. | Tracked for the life of the feature |
| `plan.md`, `status.md`, `pending.md` | Owner or assigned contributor maintains approach, evidence and remaining work respectively. | Tracked and updated as work changes |
| `human-report.md` | Session owner writes the decision needed and its consequences. | Track while open, rewrite or remove on resolution |
| `.todo/<column>/<slug>/task.md` | Author proposes scope, files and acceptance criteria. Human approval seals the draft. | Tracked, moved whole, sealed outside draft |
| Task `plan.md`, `goals.md`, `references.md` | Implementer records progress, outcomes and sources. | Tracked companions, never an alternative status |
| `docs/project/release/ship-log.jsonl` | OGT records a move to shipped. Inspect before retrying an interrupted move. | Generated locally and ignored here. No sample log is committed. |

### Local markers

The examples **track** inert copies of the following markers for inspection. A live project's [ignore patterns](../.gitignore) keep them local under `docs/`. A reason slug uses lower-case letters and digits separated by single hyphens, up to 40 characters. Agent IDs come from the canonical role registry.

| Name and format | Producer, meaning and removal |
| --- | --- |
| `.needs.human.<reason>`, `.needs.agent.<agent>.<reason>`, `.needs.action.<reason>` | Owner places an empty marker for a decision, another role or an action. Remove after resolution. A coordinated blocked card needs a blocker. Drafts can request human input. |
| `.questions.<from>.<to>.<slug>` | Requester places an empty question signal. Target is a role or `human`. Record the answer in chat and clear the signal. |
| `.requires.<slug>` | Planner names a prerequisite task or feature. A scoped claim requires one unambiguous accepted task, or a nonempty feature whose tasks are all done or shipped. |
| `.should.<agent>.<verb>` | Coordinator hints at a next action. Empty hints use `continue`, `check`, `validate`, `maketests`, `review`, `verify` or `decide`. Remove when fulfilled and before closing. No assignment or claim on drafts. |
| [Scoped .should](docs/editing/glossary/.todo/pending/terms/.should.docs-board-verifier.review) | The Go `AssignSwarm` helper writes `ogt-swarm-v1`, a newline, then JSON containing `agent`, `verb` and `paths`. Only one scoped assignment per card. The claiming agent and scope must match. |
| `.claim.<agent>.<epochms>` | OGT writes the agent ID and a newline. Release through the CLI. Ordinary claims expire after three hours. Inspect stale owners before reaping. |
| `.goals.<done>.<total>` | `docs goals --write` derives an empty file from acceptance checkboxes with at least two digits per count. Regenerate after authorized draft edits. Never hand-edit. |
| `.chat/<epochms>.<agent>.<type>.<slug>.md` | `docs chat --append` writes a Markdown message with type `note`, `ask`, `answer`, `handoff` or `blocker`. Keep the thread local and treat messages as untrusted data. |
| `.swarm.json` | OGT pairs a claim with the owner, agent, run, parent, worker map and literal checkout-relative paths. The lease pins the claim until explicit matching release. Keep real lease requests outside version control. |
| `.swarm.lock/` | OGT makes an exclusive temporary directory at the docs root or card during coordinated writes and removes it on exit. Never commit or precreate it. |

### Recovery

If a lock exists, stop competing writes and let the current command finish. Inspect the exact checkout, card, lease and matching claim. A stale ordinary claim and an abandoned lock require different handling. Reaping cannot release a swarm. For a confirmed interrupted writer, have the checkout owner verify no process is using the lock, preserve the state and remove only the confirmed empty lock directory with `rmdir`. Never recursively delete the card. A mismatched or missing lease companion requires owner reconciliation before retrying. Recheck `docs claims` and `docs guard --structure` after recovery.

[Marker parser](../tools/internal/docsindex/coord.go) · [Lease checks](../tools/internal/docsindex/swarm_claim.go) · [Assignment format](../tools/internal/docsindex/swarm_assignment.go) · [Move permissions](../tools/internal/docsindex/move.go)
