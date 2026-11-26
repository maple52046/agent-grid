# Repository Agent Skills

Entry point to the agent skills of this repository. Paths in text are relative
to the repository root.

A skill is a task-specific operating guide: a directory `skills/<name>/` with a
`SKILL.md` and optional `scripts/`, `references/`, and `assets/`. Agents load a
skill when the task matches its `description`; read a skill only then.

Before creating, changing, renaming, or removing a skill, read
[`docs/standards/agent-skills.md`](../docs/standards/agent-skills.md). It defines
the format, the authoring rules, how each agent tool discovers the skills, and
the pre-merge checklist. Tool-specific creation guides do not override it.

## Skill Index

Keep one row per skill, sorted by name. The description column repeats the
skill's frontmatter `description`.

| Skill | Description |
| --- | --- |
| [`git-commit`](git-commit/SKILL.md) | Analyse the repository's changes, write a Conventional Commits 1.0.0 message that carries the agent's attribution trailer, and run git commit. By default it commits only files the user already staged and does not push; flags opt in to staging related files, staging everything, pushing, or setting one date for both author and committer. Use whenever you create a commit, including a commit that is one step of a larger task, and when the user runs /git-commit or asks to commit their changes, commit with a generated message, or commit and push. Do not use for amending or rewriting existing commits, rebasing, resolving merge conflicts, or opening pull requests. |
| [`summarize-manuscript-plans`](summarize-manuscript-plans/SKILL.md) | Consolidate the plan manuscripts under docs/plans/manuscripts/ into one long-term plan in docs/plans/, then delete the original drafts. Use when the user runs /summarize-manuscript-plans or asks to consolidate, summarize, or roll up the plan manuscripts. Do not use for writing or updating a single plan manuscript. |

## Tool Adapters

| Tool | Discovers skills through |
| --- | --- |
| Codex, Cursor, and other tools following the cross-client convention | `.agents/skills/<name>`, a relative symlink to `../../skills/<name>` |
| Cursor | `.cursor/skills/<name>/SKILL.md`, a thin wrapper |
| Claude Code | `.claude/skills/<name>/SKILL.md`, a thin wrapper |

Adapters are derived from `skills/<name>/SKILL.md` and never edited by hand;
the standard above says how to regenerate and verify them.
