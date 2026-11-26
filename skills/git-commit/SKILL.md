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

Analyse the repository's changes, write a Conventional Commits message, and run `git commit`. By default only the
files the user already staged are committed, and nothing is pushed. This skill creates one new commit: it does not
rewrite existing history (apart from the hook case in step 5), rebase, resolve merge conflicts, or open pull requests.

## Invocation

```
/git-commit [--auto-add] [--all] [--push] [--date <when>]
```

| Option | Required | Description |
| --- | --- | --- |
| `--auto-add` | No | Let the agent stage the files **relevant** to this change. Without it, only files the user already staged are committed and the agent must not stage files itself. |
| `--all` | No | Let the agent run `git add -A` and commit **every** change in the working tree. Wins over `--auto-add` when both are given. |
| `--push` | No | Run `git push` after a successful commit. Without it, commit only. |
| `--date <when>` | No | Set the author date and the committer date to the same value. `<when>` is any format git parses, such as `'11 hours ago'` or `'2026-06-10 13:00 +0800'`. |

## Workflow

```
- [ ] 1. Gather the current state in parallel: git status / git diff --staged / git log
- [ ] 2. Decide what to commit (staged only / --auto-add / --all / a step of a larger task)
- [ ] 3. Check for secrets and files that should not be versioned
- [ ] 4. Write the message
- [ ] 5. Run git commit (message through a quoted heredoc; with --date, the same date for author and committer)
- [ ] 6. With --push: git push
- [ ] 7. Verify and report
```

### 1. Gather the current state (in parallel)

- `git status`: staged, unstaged, and untracked files.
- `git diff --staged`: what will be committed (in `--auto-add` mode, see step 2 as well).
- `git log --oneline -15`: the types, scopes, and language the repository already uses; follow them.

### 2. Decide what to commit

- **Default** (no `--auto-add` / `--all`): commit only what is staged. With nothing staged, stop and tell the user to
  `git add` first or to use `--auto-add` / `--all`; do not stage files yourself. Unstaged and untracked changes stay out.
- **`--auto-add`**: run `git diff` and look at untracked files, then `git add` only the files related to this change.
  Leave out unrelated temporary files, build output, and logs; respect `.gitignore`.
- **`--all`**: run `git add -A` at the repository root. Step 3 still applies.
- **A step of a larger task**: when you commit your own task's work, stage only the files that task changed, as with
  `--auto-add`.

### 3. Check for secrets

- Do not commit files that look like secrets (`.env`, `credentials.json`, private keys, tokens). If one is staged, stop
  and warn the user.
- Do not change git config, use interactive (`-i`) flags, or add `--no-verify`.

### 4. Write the message

Follow Conventional Commits 1.0.0: `<type>[(scope)][!]: <description>`, an optional body after one blank line, and
optional footers after another. Read [`references/conventional-commits-1.0.0.md`](references/conventional-commits-1.0.0.md)
only for a case the rules below leave open, such as an unusual footer or whether a change is breaking.

- Write in English unless the repository's history uses another language. Use the imperative mood and keep the
  description to about 72 characters.
- Take the type and scope from the repository's own `git log` instead of inventing new ones.
- Explain in the body why the change was made when the description does not make it obvious.
- Mark a breaking change with `!` before the colon or with an uppercase `BREAKING CHANGE:` footer.
- Do not claim that tests were run, and do not add markers nobody asked for.
- **Agent attribution (required by default)**: the agent that runs the commit signs it, so that agent use is
  acknowledged openly and GitHub lists the agent as a co-author among the repository's contributors. Leave it out
  only when the user explicitly asks for no agent attribution. Each agent signs only as itself.
  - Use `Co-authored-by: <agent name> <agent email>`. GitHub credits a co-author only when the email belongs to a
    GitHub account; these emails do:
    - Cursor: `Co-authored-by: Cursor <cursoragent@cursor.com>` (GitHub account `cursoragent`)
    - Codex: `Co-authored-by: OpenAI Codex <codex@openai.com>` (`codex`)
    - Claude Code: `Co-authored-by: Claude <noreply@anthropic.com>` (`claude`)
  - Any other agent uses `Co-authored-by` only with its own canonical name and email. Never derive an email from
    git config, the user's identity, another agent's example, or a model name.
  - Without a trustworthy email, use `Assisted-by: <agent name>`. It still acknowledges the agent, but GitHub does not
    credit it. Write the product name without a model version, and never invent an email.
  - Put the attribution in the trailer block after the message, with one blank line before it even when there is no
    body or other footer.

### 5. Run git commit

Pass the message through a quoted heredoc so blank lines and footers survive:

```bash
git commit -m "$(cat <<'EOF'
<type>(<scope>): <description>

<optional body>

<optional footers>
<agent attribution trailer, unless the user opted out>
EOF
)"
```

With `--date <when>`, turn `<when>` into an absolute time first and give the same value to both dates:

```bash
WHEN="$(date -d '<when>' '+%Y-%m-%d %H:%M:%S %z')"   # GNU date (Linux)
GIT_COMMITTER_DATE="$WHEN" git commit --date="$WHEN" -m "$(cat <<'EOF'
<type>(<scope>): <description>
EOF
)"
```

This affects only the new commit; it does not rewrite history.

With a pre-commit hook:

- The hook fails: fix the problem and create a new commit; do not `--amend`.
- The hook passes but rewrites files: `git add` those changes, then `--amend` them into this commit.

### 6. Push (only with `--push`)

- If the branch already tracks a remote, `git push`; otherwise `git push -u origin HEAD`.
- Never force push to main or master; warn the user before any force push.

### 7. Verify and report

- Run `git status` to confirm the commit. With `--date`, check `git log -1 --pretty=fuller` shows the same AuthorDate
  and CommitDate.
- Report the commit summary, the files included (list the ones you staged in `--auto-add` / `--all` mode or as a task
  step), the date applied if `--date` was given, and whether you pushed and to which branch.

## Gotchas

- `git commit --date` changes only the author date; the committer date comes from `GIT_COMMITTER_DATE`. `--date`
  accepts relative dates such as `'11 hours ago'`, but `GIT_COMMITTER_DATE` rejects them with
  `fatal: invalid date format`, so normalize `<when>` with `date -d` first. macOS and BSD `date` have no `-d`; use
  `date -v-11H '+%Y-%m-%d %H:%M:%S %z'` or an absolute time.
- A failed pre-commit hook means no commit was created; `git commit --amend` at that point rewrites the previous,
  unrelated commit.
- A hook that passes but reformats files leaves those edits unstaged, outside the commit just created.
- An unquoted heredoc (`<<EOF`) expands `$` and backticks in the message; keep `<<'EOF'`.
- With nothing to commit, do not create an empty commit; stop and report.
- Claude Code adds its own `Co-Authored-By: <model name> <noreply@anthropic.com>` by default. Keep a single Claude
  attribution, written as in the list in step 4.
- Some environments append another `Co-authored-by` for the person who launched the agent after your trailer (for
  example a Cursor self-hosted worker's commit hook). That trailer belongs to the environment; leave it, and do not
  move your attribution after it.
