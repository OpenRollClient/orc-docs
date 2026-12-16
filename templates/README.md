# Using the templates

Copy the docs tree into your project. Rename area, feature, task-name, role and skill to short descriptive names. Match the skill name in its header to its folder. Replace bracketed placeholders and assign each document an owner.

Keep the canonical role in `docs/agents/<role>/AGENT.md` and the canonical procedure in `docs/skills/<skill>/SKILL.md`. Link both to applicable entries in the [rule index](docs/rules/code/README.md).

## Optional OGT workflow

Build the included [OGT source](../OGT.md). Consult your installed version's command help for arguments and project configuration.

1. List documentation areas and inspect the tree to find the feature.
2. Read the feature status and list its tasks before drafting a change.
3. Review the [board stages](docs/area/feature/.todo/README.md) with the owner before moving a task.
4. Inspect the tree and task list again to confirm that the feature and task appear where expected.
