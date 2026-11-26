---
name: git-commit
description: >-
  Analyse the repository's changes, write a Conventional Commits 1.0.0 message
  that carries the agent's attribution trailer, and run git commit. By default
  it commits only files the user already staged and does not push; flags opt in
  to staging related files, staging everything, pushing, or setting one date
  for both author and committer. Use whenever you create a commit, including a
  commit that is one step of a larger task, and when the user runs /git-commit
  or asks to commit their changes, commit with a generated message, or commit
  and push. Do not use for amending or rewriting existing commits, rebasing,
  resolving merge conflicts, or opening pull requests.
---

# git-commit

<!-- Adapter: its frontmatter is a byte-identical copy of skills/git-commit/SKILL.md, plus disable-model-invocation: true when that skill declares invocation: "manual". Edit that file, then run scripts/sync-skill-adapters.sh. -->

Claude Code adapter for the canonical skill
[`skills/git-commit/SKILL.md`](../../../skills/git-commit/SKILL.md).
Read that file and follow it; this adapter carries discovery metadata only.
Paths inside the canonical skill are relative to its own directory, `skills/git-commit/`.
