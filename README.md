# ORC Docs

OpenRollClient’s documentation workflow uses folders as task states. A reviewer can see a proposed change, its approval boundary and the current work in a Git diff. The included Go CLI, OpenGameTools (OGT), reads those same files.

[Browse the live catalog](https://openrollclient.github.io/orc-docs/) · [Download OGT](https://github.com/OpenRollClient/orc-docs/releases/tag/v0.1.0) · [Build OGT](OGT.md) · [Try four boards](examples/README.md) · [Start with templates](templates/README.md) · [Read the workflow](docs/project/docs-folder-workflow/plan.md) · [License register](https://github.com/OpenRollClient/orc-licenses/blob/main/REPOSITORIES.md)

## Try a board

![OpenRollClient sample campaign journal. Card 51 moves from Pending to In progress as its preview folder moves between the same two columns in the folder tree.](examples/campaign-board.png)

**The folders are the Kanban board.** In this fictional [OpenRollClient](https://openrollclient.com/) project, moving `.todo/pending/preview/` to `.todo/in-progress/preview/` moves card **#51** along with its `task.md` and supporting files.

The [four runnable examples](examples/README.md) use seven cards so you can follow each move in Git.

From the checkout root with Go 1.27.3, run the following in a POSIX shell.

```sh
(cd tools && go build -o bin/ogt ./cmd)
tools/bin/ogt docs board --root examples --json
tools/bin/ogt docs todo --root examples --recursive --all
tools/bin/ogt docs resolve-ref '<task>/save-page/task.md' --root examples
```

Open [the draft](examples/docs/reading/bookmarks/.todo/draft/save-page/task.md) and compare its acceptance criteria with the hidden goals file. The [walkthrough](examples/README.md) explains how to practice moves, clear a blocker and reproduce a lock conflict in a disposable copy.

## Install a skill

Use Bun and Git. Run from the project receiving the skill. List the collection first, then choose a project-local install. Leave off `-g`. Review the installer prompts and your project diff before using a skill.

```sh
bunx --bun skills add OpenRollClient/orc-docs --list
bunx --bun skills add OpenRollClient/orc-docs --skill orc-docs -a codex
bunx --bun skills add OpenRollClient/orc-docs --skill ogt-cli -a claude-code
```

Substitute any name below after `--skill`. A skill supplies instructions and its adjacent references. Install command dependencies separately. Projects using ORC-specific conventions should also bring over the relevant [shared rules](docs/rules/code/README.md).

| Skill | Use it for |
| --- | --- |
| [orc-docs](skills/orc-docs/SKILL.md) | Plan a feature, draft tasks, apply write guards and use the three authoring templates |
| [ogt-cli](skills/ogt-cli/SKILL.md) | Inspect an OGT workspace |
| [orc-code-rules](skills/orc-code-rules/SKILL.md) | Trace review findings to rule IDs |
| [orc-core-dev](skills/orc-core-dev/SKILL.md) | Review deterministic tests and service comments |
| [orc-front-dev](skills/orc-front-dev/SKILL.md) | Diagnose reactive tweens and page visibility |
| [orc-back-dev](skills/orc-back-dev/SKILL.md) | Plan a PocketBase migration, hooks and tests |
| [ast-grep](skills/ast-grep/SKILL.md) | Write structural searches using the bundled rule reference |
| [ast-grep-outline](skills/ast-grep-outline/SKILL.md) | Map source structure with a compatible ast-grep build |
| [jq](skills/jq/SKILL.md) | Filter JSON in shell scripts |

## Adopt the workflow

1. Copy [the feature folder](templates/docs/area/feature) under `docs/<area>/<feature>`. Give the human owner the target in `feature.md`. Keep the approach in `plan.md` and current evidence in `status.md`.
2. Write one observable change per `.todo/draft/<slug>/task.md`. Move the entire folder after approval. Record implementation notes in companions once the task is sealed.
3. Review the [agent definitions](docs/agents) and choose which roles suit your project. Agent generation is opt-in. The [command guide](OGT.md) shows how to preview generated files safely.
4. Bring over the scoped ignore patterns from [.gitignore](.gitignore) before using local markers. The fictional boards deliberately track these files under `examples/`.

## Source and scope

Adapted from OpenRollClient contributors’ OGT sources, Markdown Kanban module, agent definitions, project rules and workflow documentation. The collection prefers canonical `docs/skills` material over harness pointers. The three development skills draw on `.claude/skills`. Project-specific procedures are excerpts or adaptations. The structural search and JSON guides retain their source instructions. [ast-grep](https://ast-grep.github.io/) and [jq](https://jqlang.org/) are separate projects.

This distribution includes the documentation commands and their dependencies. It omits ORC product specifications, game code, build assets, private checks, deployment infrastructure and live coordination data. The boards use invented names and identifiers. No services or workers start automatically.

[Site source and build instructions](site/README.md) explain how the catalog is generated from this repository.
