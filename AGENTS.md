# AGENTS.md

Guidance for AI agents (and human contributors) working in this repository.
This is a **Go** project.

This file is the single source of agent rules for every tool: Cursor and Codex
read it directly, and Claude Code reads it through `CLAUDE.md` (`@AGENTS.md`).
Tool-specific files (`.cursor/`, `.claude/`, `.agents/`) only adapt these rules
and never redefine them.

## Before doing any development work

If you are going to write or modify code (or other project artifacts), you MUST
read and follow these project standards first:

- **Architecture** - [`docs/standards/architecture.md`](docs/standards/architecture.md):
  the Clean Architecture dependency rule. Dependencies point inward only; the
  domain never depends on adapters, concrete drivers, or frameworks; data
  crossing boundaries is a domain-owned type; cross-layer work goes through
  abstractions (ports) implemented in outer layers and wired at the composition
  root.
- **Go style** - [`docs/standards/go-style.md`](docs/standards/go-style.md):
  Google Go Style distilled for this project: `gofmt` and `goimports` format,
  `go vet` and `golangci-lint` lint, errors are returned last and wrapped with
  `%w`, every exported identifier has a doc comment starting with its name,
  interfaces are small and defined by their consumer, and tests use the
  standard `testing` package.
- **Comment content** - [`docs/standards/comment-content-rule.md`](docs/standards/comment-content-rule.md):
  a comment must belong to exactly one semantic category (Intent / Rationale /
  Contract / Invariant / Constraint / Risk / Side Effect / Domain Mapping /
  Operational Context) and must not restate code, translate names, or narrate
  control flow. Conversely, *do* add a comment wherever a non-obvious decision,
  constraint, invariant, or risk needs to be recorded so it is not lost. API
  documentation comments are always expected where the style standard requires
  them.

Read the relevant standard(s) before editing, and keep your changes compliant.

## Additional standards (read when relevant)

- **Commit messages** - [`docs/standards/conventional-commits.md`](docs/standards/conventional-commits.md):
  Conventional Commits 1.0.0. Commit messages MUST be written in English.
- **Agent skills** - [`docs/standards/agent-skills.md`](docs/standards/agent-skills.md):
  how skills are written, laid out, validated, and exposed to every agent tool.
  Read it before creating, changing, renaming, or removing a skill.

## Project plans

Save project plan manuscripts under `docs/plans/manuscripts/` as
`YYYYMMDD-<short-topic>.md` (see
[`docs/plans/manuscripts/README.md`](docs/plans/manuscripts/README.md)). Create
or update the relevant plan file before implementing.

### Historical plans — do not read by default

`docs/plans/` holds historical, consolidated plans kept only for long-term
reference. Reading them wastes context/tokens and is almost never needed for
development.

- You MUST NOT open, read, search (grep), or glob any file directly under
  `docs/plans/` unless the user's task explicitly asks you to consult a specific
  historical plan.
- This does NOT block the normal plan workflow: you may still create or update
  drafts under `docs/plans/manuscripts/`, and read
  `docs/plans/manuscripts/README.md` when running the plan-consolidation skill.

## Skills

Task-specific operating guides live under `skills/<name>/SKILL.md` (see
[`skills/README.md`](skills/README.md) for the index). Read a skill only when
the current task matches its description.

- `skills/` holds the only editable copy of each skill. Agent tools discover
  it through generated adapters: `.agents/skills/<name>` (a symlink, read by
  Codex and Cursor), `.cursor/skills/<name>/SKILL.md` (Cursor), and
  `.claude/skills/<name>/SKILL.md` (Claude Code).
- Never author or edit a skill in an adapter directory. A tool's built-in
  skill creator does not override
  [`docs/standards/agent-skills.md`](docs/standards/agent-skills.md): move what
  it generates into `skills/<name>/`, bring it up to that standard, and
  regenerate the adapters.
