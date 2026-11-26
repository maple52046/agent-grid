# Agent Skills Standard

How this repository creates, changes, and exposes agent skills, so that every
agent tool (Cursor, Claude Code, Codex, and any other tool that supports Agent
Skills) discovers and uses them the same way. The rules build on the open Agent
Skills format (agentskills.io); where this document is stricter, follow this
document.

A tool's built-in skill-creation guide (for example Cursor's `create-skill` or
Claude's `skill-creator`) does not override this standard. Individual skills do
not restate it.

**MUST** / **MUST NOT** are hard rules; **SHOULD** is the default unless there is
a stated reason to deviate.

## 1. Terms

| Term | Meaning |
| --- | --- |
| Skill | A directory `skills/<name>/` whose `SKILL.md` teaches an agent one coherent unit of work |
| Canonical skill | That directory: the only place a skill is written or edited |
| Adapter | An entry that lets a tool discover a canonical skill (a symlink or a thin wrapper); always generated |

## 2. How skills are loaded

Tools load skills in three steps, and every rule below follows from them:

1. **Catalog**: at session start only each skill's `name` and `description` are
   in context. The description alone decides whether a skill is used.
2. **Instructions**: when a task matches, the whole `SKILL.md` is read. Every
   line competes with the conversation for attention.
3. **Resources**: files in `scripts/`, `references/`, `assets/` are read only
   when the instructions point to them.

## 3. Layout and naming

- MUST: a skill is a directory `skills/<name>/` containing `SKILL.md`. A single
  loose `.md` file is never a skill.
- MUST: `name` matches `^[a-z0-9]+(-[a-z0-9]+)*$`, is at most 64 characters, and
  equals the directory name.
- SHOULD: start the name with a verb (`deploy-service`, `inspect-logs`); avoid
  `helper`, `utils`, `tools`.
- Optional directories: `scripts/` (executable code), `references/` (documents
  read on demand), `assets/` (templates, data files), `evals/` (test cases),
  `agents/` (tool policy files such as `agents/openai.yaml`, section 12).

## 4. Frontmatter

- MUST: use only these top-level fields: `name`, `description`, `license`,
  `compatibility`, `metadata`, `allowed-tools`. Client-specific fields (for
  example `disable-model-invocation`) make standard validators reject the skill.
- MUST: `description` is non-empty, at most 1024 characters, and written as a
  `>-` block scalar. An unquoted `: ` inside a plain value is invalid YAML, and
  some tools then skip the whole skill silently.
- MUST: `metadata`, when present, maps strings to strings.
- `metadata.invocation`: `"model"` (the default when absent) lets agents load
  the skill on their own; `"manual"` makes it run only when the user invokes it
  (for example `/<name>`). A manual-only skill also carries `agents/openai.yaml`
  (section 12). MUST NOT: write `disable-model-invocation` in the canonical
  frontmatter; the adapters add it.
- `compatibility`: only when the skill needs a specific environment (OS, system
  packages, network, target tool); at most 500 characters.
- `allowed-tools`: experimental and unevenly supported; do not use it.
- `license`: fill in, with a license file in the skill, when the skill is
  published on its own.

## 5. Description

- MUST: English, so every tool's catalog reads the same.
- MUST: say both what the skill does and when to use it.
- SHOULD: follow this pattern:

```yaml
description: >-
  <What: concrete action and output>. Use when <the user's intent and situations,
  including phrasings that do not name the domain>. Do not use for <neighbouring
  skills or similar but different requests>.
```

- SHOULD: describe the user's intent, not the implementation; address the
  agent in the imperative.
- SHOULD: mention `/<name>` when the skill is invoked as a slash command.
- SHOULD: draw the boundary with "Do not use for" instead of piling up keywords.

## 6. Body

- SHOULD: open with 1–3 sentences stating the goal, the output, and what is out
  of scope.
- SHOULD: use these sections as needed, in this order: invocation and inputs →
  prerequisites and what to read (with when to read it) → workflow (checklist
  with verification gates) → Gotchas → output or report template.
- MUST NOT: repeat the description's triggers as a "When to Use" list; the body
  is read only after the skill was chosen. Write boundaries and prerequisites as
  a "Scope" or "Prerequisites" paragraph.
- SHOULD: write only what the agent would not know. Test each line: "without
  this, would the agent get it wrong?"
- SHOULD: give a default at every decision point; mention an alternative in one
  sentence instead of offering a menu.
- SHOULD: give exact commands for fragile, order-sensitive steps and say they
  must not be changed; for flexible steps, explain the goal and the reason.
- SHOULD: keep Gotchas (environment facts that defy reasonable assumptions) in
  `SKILL.md` itself; the agent may not recognise when to open another file.
- SHOULD: provide a template whenever a specific output format is required;
  long templates go in `assets/`.
- SHOULD: teach how to solve a class of problems, not the answer to one task.

## 7. Size and progressive disclosure

- MUST: `SKILL.md` is at most 500 lines.
- SHOULD: keep the body under about 5000 tokens; move detail to `references/`.
- SHOULD: state when to read each referenced file ("when the API returns a
  non-200 status, read `references/api-errors.md`"), never just "see
  references/".
- SHOULD: keep references one level deep: `SKILL.md` points to a file, and that
  file does not send the agent on to another required file.

## 8. Self-containment and paths

Every skill here must keep working when its directory is copied unchanged into
any tool's skills directory or another repository.

- MUST: paths to the skill's own files are relative to the skill root
  (`references/guide.md`, `scripts/check.sh`).
- MUST: instructions depend only on files inside the skill directory, on public
  URLs, and on project files the skill names explicitly. No `../`, no absolute
  paths, no other skill, and no adapter directory.
- Project files the skill works on or follows (source code, `docs/plans/`,
  build manifests, a project document that specifies the procedure) are named
  relative to the repository root, and the skill says so ("Run from the
  repository root"). A project document the skill requires is listed in the
  skill's inputs or prerequisites, so a reader can tell which projects the
  skill works in.
- SHOULD: write environment requirements both in `compatibility` and in the
  body's prerequisites; some tools strip the frontmatter when they load a skill.

## 9. Scripts

- MUST: non-interactive. All input comes from arguments, environment
  variables, or stdin; on missing input, print the error and correct usage
  instead of waiting for a TTY.
- MUST: provide `--help` with purpose, arguments, examples, and exit codes.
- SHOULD: error messages say what went wrong, what was expected, and what to do.
- SHOULD: data to stdout (prefer JSON or CSV), progress and diagnostics to stderr.
- SHOULD: safe to rerun ("create if missing"); destructive or stateful actions
  offer `--dry-run` and require an explicit flag to proceed.
- SHOULD: predictable output size: a summary by default, bulk output to a file.
- SHOULD: pin dependencies and declare them in the script (for example PEP 723
  metadata run with `uv run`).
- SHOULD: list the available scripts and their purpose in `SKILL.md`.

## 10. Safety

- MUST: a skill never contains credentials, tokens, or private keys; it reads
  them from the environment or from values the user provides at run time.
- SHOULD: destructive actions on real hosts or bulk data follow plan → verify →
  execute: produce a plan, check it against the actual state, then run it.

## 11. Template files

- MUST NOT: inside a skill directory, no file other than the root `SKILL.md`
  is named `SKILL.md`, `skill.md`, `AGENTS.md`, `CLAUDE.md`, or ends in `.mdc`.
- When a skill ships such a template, add a `.tmpl` suffix
  (`SKILL.md.tmpl`, `AGENTS.md.tmpl`, `rule.mdc.tmpl`) and strip it when writing
  the output.

Tools scan for these names recursively, so an unsuffixed template is loaded as
a real skill, rule, or agent guide, and can collide with a real skill's name.

## 12. Adapters

Each tool discovers the canonical skills through generated adapters:

| Tool | Path | Form |
| --- | --- | --- |
| Codex, Cursor, and tools following the cross-client convention | `.agents/skills/<name>` | Relative symlink to `../../skills/<name>` |
| Cursor | `.cursor/skills/<name>/SKILL.md` | Wrapper |
| Claude Code | `.claude/skills/<name>/SKILL.md` | Wrapper |

- A wrapper is the canonical frontmatter copied byte for byte (plus one line
  for manual-only skills, below), then a short
  body that points to `../../../skills/<name>/SKILL.md`, tells the agent to read
  and follow it, and states that paths inside the canonical skill are relative
  to `skills/<name>/`. Because every adapter derives from the same frontmatter,
  a tool that reads several adapter directories sees one name and one
  description.
- Manual-only skills (`metadata.invocation: "manual"`): the script ends each
  Cursor and Claude Code wrapper's frontmatter with
  `disable-model-invocation: true`. Codex reads the canonical directory through
  the symlink, so the canonical skill itself MUST carry `agents/openai.yaml`
  with exactly:

  ```yaml
  policy:
    allow_implicit_invocation: false
  ```

  A skill without `invocation: "manual"` has no such file.
- MUST: generate adapters with `scripts/sync-skill-adapters.sh` after adding,
  changing the frontmatter of, renaming, or removing a skill. It also removes
  the adapters of deleted skills. `scripts/sync-skill-adapters.sh --check`
  changes nothing and exits non-zero on any drift.
- MUST NOT: edit an adapter by hand, or create a skill inside an adapter
  directory. When a tool's creation flow writes into `.cursor/skills/`,
  `.claude/skills/`, or `.agents/skills/`, move the directory to
  `skills/<name>/`, bring it up to this standard, and run the script.
- Repository rules live in `AGENTS.md`, which Cursor and Codex read directly;
  `CLAUDE.md` contains only `@AGENTS.md` so Claude Code reads the same rules.
- On Windows, git creates the `.agents/skills/` symlinks only with
  `core.symlinks=true` (and symlink permission); otherwise they check out as
  plain text files and tools that rely on them see no skills.

## 13. Registering

- MUST: add each skill to the Skill Index in `skills/README.md` (sorted by name,
  description column identical to the frontmatter) and remove the row when the
  skill is removed.

## 14. Evaluating and maintaining

- SHOULD: after adding a skill or changing a description, try 3–5 realistic
  requests, including at least one similar request that must not trigger it.
- SHOULD: for frequently used or high-risk skills, compare results with and
  without the skill on a few saved test cases in `evals/`.
- SHOULD: when a user corrects the agent while it follows a skill, add the
  correction to Gotchas or fix the step.
- SHOULD: delete instructions that do not change the agent's behaviour.
- Optional cross-check: the Agent Skills reference validator,
  `skills-ref validate skills/<name>`, checks the frontmatter and naming rules.

## 15. Pre-merge checklist

- [ ] The skill lives in `skills/<name>/`, and `name` equals the directory name
- [ ] Frontmatter uses only the six standard fields; `description` is English,
      `>-`, at most 1024 characters, and says what, when, and what not
- [ ] `SKILL.md` is at most 500 lines and holds only what the agent would not know
- [ ] No "When to Use" list in the body; Gotchas present when there are known pitfalls
- [ ] Skill-file paths are relative to the skill root; nothing outside the skill
      directory is required reading; every referenced file exists and has a
      read condition
- [ ] Fragile steps have exact commands; every decision point has a default
- [ ] Scripts are non-interactive, have `--help`, and emit structured output;
      destructive actions have a verification gate or `--dry-run`
- [ ] No credentials, tokens, or private keys
- [ ] No unsuffixed `SKILL.md`, `AGENTS.md`, `CLAUDE.md`, or `.mdc` template inside the skill
- [ ] A manual-only skill declares `metadata.invocation: "manual"` and carries
      `agents/openai.yaml`; `disable-model-invocation` appears only in the wrappers
- [ ] `scripts/sync-skill-adapters.sh --check` passes
- [ ] `skills/README.md` lists the skill with the same description
