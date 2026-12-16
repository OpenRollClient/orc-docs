# Inspecting a documentation workspace with OGT

This is a command reference for projects already configured with OGT. The starter files can also be read directly. This repository contains no OGT binary or automatic setup.

## Find a feature

From a configured project root, use the discovery commands to identify the area, then follow the feature path to its target and status records. Consult the installed command help for path arguments and filters.

```sh
ogt docs areas
ogt docs tree
ogt docs columns
ogt docs todo
```

For the [fictional bookmark example](examples/docs/reading/bookmarks/feature.md), the area is `reading`, the feature is `bookmarks`, and the proposed change is [save-page](examples/docs/reading/bookmarks/.todo/draft/save-page/task.md). Its folder places it in draft. A draft is a proposal, even if someone has already named a reviewer.

## Check roles and procedures

```sh
ogt agents list
ogt agents check
ogt skills list
ogt skills check
```

Use the lists to find the canonical definitions. Review the [agent](templates/docs/agents/role/AGENT.md) for scope and permissions, the [skill](templates/docs/skills/skill/SKILL.md) for procedure and the [rule index](templates/docs/rules/code/README.md) for references. Project checks can require configuration beyond this example.

## Hand off work

Check current ownership with `ogt docs claims --json` before assigning a task. Keep live assignments and machine-specific state local. Record the intended outcome in the task, the evidence in status and the human decision at the appropriate [board stage](templates/docs/area/feature/.todo/README.md).
