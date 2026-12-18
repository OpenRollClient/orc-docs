# Building and using OpenGameTools

[Overview](README.md) · [Source map and release checks](PROVENANCE.md) · [Board exercises](examples/README.md) · [Command sources](tools/commands)

## Build from a checkout

The [module](tools/go.mod) declares Go 1.26.0 and selects Go 1.27.3. Use Go 1.27.3 to reproduce the tested setup. The first build needs access to public Go dependencies or a populated module cache. Run from the repository root.

```sh
(cd tools && go mod verify && go test ./... && go build -trimpath -o bin/ogt ./cmd)
(cd tools/markdown-kanban && go test ./...)
export PATH="$PWD/tools/bin:$PATH"
ogt --help
ogt docs --help
```

Keep [markdown-kanban](tools/markdown-kanban) alongside the parent module. The local `replace` in `tools/go.mod` points there. Its separate module boundary means the parent test command skips its tests. The registry loads the real [docs](tools/commands/docs), [agents](tools/commands/agents) and [skills](tools/commands/skills) packages through a small public entry point. Set a build label with `go build -ldflags "-X main.Version=local" -o bin/ogt ./cmd` inside `tools/`.

## Inspect before writing

```sh
ogt docs areas --root examples
ogt docs tree --root examples
ogt docs columns
ogt docs todo --root examples --recursive --all
ogt docs status --root examples --recursive
ogt docs board --root examples --json
ogt docs resolve-ref '<task>/save-page/task.md' --root examples
ogt docs guard --root examples --structure
ogt docs next --root examples --all
ogt docs claims --root examples
```

`--root` points to the directory containing `docs/`. Pass it explicitly for nested workspaces. A task reference follows a slug across moves. Use `--source` to disambiguate a local reference. The sample contains one intentionally stale ordinary claim, so the structural guard warns. A missing matching claim for a swarm lease is an error.

Use `ogt docs guard --diff --strict` inside a working Git checkout to inspect changes to protected paths. Review proposed moves without `--write` first. Approval flags record a human decision and cannot authenticate the person who made it. The [transition map](tools/internal/docsindex/move.go) is authoritative.

## Inspect and render roles

```sh
ogt skills list --root .
ogt skills check --root .
ogt agents list --root .
lab=$(mktemp -d)
cp -R docs "$lab/"
ogt agents sync --root "$lab"
ogt agents sync --root "$lab" --write
ogt agents check --root "$lab"
```

Edit `docs/agents/<role>/AGENT.md`, including permissions and model preferences, before generating any project configuration. Sync renders Claude and OpenCode Markdown, Codex TOML and plugin Markdown in `.claude/agents`, `.opencode/agents`, `.codex/agents` and `.agents/plugins/orc/agents`. The public checkout tracks canonical definitions only. Running `agents check` before sync reports missing outputs. Run sync in the disposable copy first and inspect the diff before adopting generated files. Rendering does not launch a model.

## Compatibility

The public skill scanner also reads top-level `skills/`. The original harness directories and `docs/skills` remain supported. Legacy path mappings, some help examples and historical test paths reflect upstream checkout conventions. Use this guide for standalone commands. No monorepo Make targets, product configuration, content checks, sprite tools, remote orchestration or deployment commands are bundled. The release package retains local task shipping records. Moving to `done-and-shipped` writes a local ledger and makes no external release.
