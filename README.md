# ORC Docs

A starter for teams that keep feature documentation, project rules, agent definitions and task boards in Git. It describes the directory structure used with OGT. You can read and adapt the layout without running a service.

[Browse templates](templates/README.md) · [Read the bookmark example](examples/docs/reading/bookmarks/feature.md) · [OGT command guide](OGT.md) · [License register](https://github.com/OpenRollClient/orc-licenses/blob/main/REPOSITORIES.md)

## Start with one feature

1. Choose one area and a short feature name. Give the feature its own directory under `docs/`.
2. Put the intended outcome in `feature.md`. Use `plan.md` for the approach and `status.md` for evidence of what works today.
3. Create a draft task in the feature’s `.todo/` board. Include an observable acceptance check and the scope of files it may touch.
4. Define an agent by its responsibilities and limits. Put repeatable procedures in a skill, then reference the applicable rules from both.
5. Have a reviewer check the outcome against the original task before recording completion.

## How the parts fit together

| Part | Purpose |
| --- | --- |
| Feature folder | Keeps the target, plan, current evidence and tasks together |
| Task board | Shows which step each task has reached and who is responsible |
| Rules | Holds shared requirements in one place |
| Agent | Describes a role, its boundaries and handoff conditions |
| Skill | Gives a repeatable procedure with inputs and checks |
| OGT | Provides command-line workflows for discovering and checking project documentation |

## Scope

This repository publishes structure and illustrative examples. The OGT executable and project-specific documents are separate. The example roles do not run automatically. A task file does not authorize a service to start or a release to ship.

When preparing a public example, use invented data. Leave working copies, exports, personal information, live assignments and credentials out of the repository.
