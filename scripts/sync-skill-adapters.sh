#!/bin/sh
# Derives every agent-tool adapter from skills/<name>/SKILL.md so that all tools
# see the same name and description (docs/standards/agent-skills.md, "Adapters").
set -eu

usage() {
  cat <<'EOF'
Usage: scripts/sync-skill-adapters.sh [--check] [--help]

Generate the agent-tool adapters of every skill in skills/<name>/SKILL.md:

  .agents/skills/<name>            symlink to ../../skills/<name> (Codex, Cursor)
  .cursor/skills/<name>/SKILL.md   Cursor wrapper
  .claude/skills/<name>/SKILL.md   Claude Code wrapper

A wrapper's frontmatter is a byte-identical copy of the canonical frontmatter.
When the canonical frontmatter declares metadata invocation: "manual", the
wrapper's frontmatter ends with one extra line, disable-model-invocation: true,
and the skill must carry agents/openai.yaml with
allow_implicit_invocation: false (Codex reads it through the symlink).
Adapters whose skill no longer exists are removed. Run from the repository root.

Options:
  --check   change nothing; list adapters that are missing, differ (including a
            missing or extra disable-model-invocation line), or are stale
  --help    show this help

Examples:
  scripts/sync-skill-adapters.sh           # after adding or editing a skill
  scripts/sync-skill-adapters.sh --check   # before committing, or in CI

Exit codes:
  0  adapters are in sync (or were brought in sync)
  1  drift found with --check, a skill is malformed (including an invocation
     other than model or manual, or a manual skill without agents/openai.yaml),
     or an adapter directory holds an entry this script did not generate (it is
     reported, never deleted)
  2  usage error, or not run from the repository root
EOF
}

mode=sync
case "${1-}" in
  "") ;;
  --check) mode=check ;;
  -h | --help) usage; exit 0 ;;
  *) echo "error: unknown argument '$1'" >&2; usage >&2; exit 2 ;;
esac
if [ $# -gt 1 ]; then
  echo "error: expected at most one argument" >&2
  usage >&2
  exit 2
fi
if [ ! -d skills ]; then
  echo "error: no skills/ directory in $(pwd); run from the repository root" >&2
  exit 2
fi

# Prints the frontmatter block (both '---' lines included); fails if there is none.
frontmatter() {
  awk 'NR == 1 { if ($0 != "---") exit 1; print; next }
       { print }
       /^---$/ { found = 1; exit }
       END { exit !found }' "$1"
}

# Prints the value of metadata.invocation (quotes stripped), or "model" when it
# is absent. Only the indented keys directly under a top-level 'metadata:' count.
invocation() {
  frontmatter "$1" | awk '
    NR == 1 { next }
    /^---$/ { exit }
    /^metadata:[ \t]*$/ { inmeta = 1; next }
    /^[^ \t]/ { inmeta = 0 }
    inmeta && /^[ \t]+invocation:/ {
      v = $0
      sub(/^[ \t]+invocation:[ \t]*/, "", v)
      sub(/[ \t]+#.*$/, "", v)
      sub(/[ \t]+$/, "", v)
      gsub(/^["\047]|["\047]$/, "", v)
      value = v
    }
    END { print (value == "" ? "model" : value) }'
}

# Wrapper frontmatter: the canonical block byte for byte, with the closing '---'
# preceded by disable-model-invocation for manual-only skills.
wrapper() {
  if [ "$3" = manual ]; then
    frontmatter "skills/$1/SKILL.md" | sed '$d'
    printf '%s\n' 'disable-model-invocation: true' '---'
  else
    frontmatter "skills/$1/SKILL.md"
  fi
  cat <<EOF

# $1

<!-- Adapter: its frontmatter is a byte-identical copy of skills/$1/SKILL.md, plus disable-model-invocation: true when that skill declares invocation: "manual". Edit that file, then run scripts/sync-skill-adapters.sh. -->

$2 adapter for the canonical skill
[\`skills/$1/SKILL.md\`](../../../skills/$1/SKILL.md).
Read that file and follow it; this adapter carries discovery metadata only.
Paths inside the canonical skill are relative to its own directory, \`skills/$1/\`.
EOF
}

tmp=$(mktemp)
trap 'rm -f "$tmp"' EXIT
status=0
names=" "

for dir in skills/*/; do
  name=$(basename "$dir")
  [ -f "skills/$name/SKILL.md" ] || continue
  if ! frontmatter "skills/$name/SKILL.md" | grep -qx "name: $name"; then
    echo "error: skills/$name/SKILL.md needs a frontmatter block with 'name: $name'" >&2
    status=1
    continue
  fi
  # Registered before the invocation check so that a bad value keeps the
  # existing adapters instead of letting the cleanup below delete them as stale.
  names="$names$name "
  inv=$(invocation "skills/$name/SKILL.md")
  case "$inv" in
    model | manual) ;;
    *)
      echo "error: skills/$name/SKILL.md has metadata invocation: '$inv'; expected model or manual" >&2
      status=1
      continue
      ;;
  esac
  if [ "$inv" = manual ] &&
    ! grep -qE '^[[:space:]]+allow_implicit_invocation:[[:space:]]*false[[:space:]]*$' \
      "skills/$name/agents/openai.yaml" 2>/dev/null; then
    echo "error: skills/$name declares invocation: \"manual\" but skills/$name/agents/openai.yaml" \
      "does not set policy.allow_implicit_invocation: false" >&2
    status=1
  fi

  link=".agents/skills/$name"
  target="../../skills/$name"
  if [ "$(readlink "$link" 2>/dev/null || true)" != "$target" ]; then
    if [ "$mode" = check ]; then
      echo "drift: $link must be a symlink to $target"
      status=1
    elif [ -e "$link" ] && [ ! -L "$link" ]; then
      echo "error: $link is a real file or directory; move its content into skills/$name/" >&2
      status=1
    else
      mkdir -p .agents/skills
      rm -f "$link"
      ln -s "$target" "$link"
      echo "link $link -> $target"
    fi
  fi

  for pair in ".cursor/skills:Cursor" ".claude/skills:Claude Code"; do
    file="${pair%%:*}/$name/SKILL.md"
    wrapper "$name" "${pair#*:}" "$inv" >"$tmp"
    if cmp -s "$tmp" "$file"; then
      continue
    fi
    if [ "$mode" = check ]; then
      reason="differs from what skills/$name/SKILL.md generates"
      if [ -f "$file" ]; then
        has_line=no
        frontmatter "$file" 2>/dev/null | grep -qx 'disable-model-invocation: true' && has_line=yes
        if [ "$inv" = manual ] && [ "$has_line" = no ]; then
          reason="lacks disable-model-invocation: true (skills/$name is manual-only)"
        elif [ "$inv" = model ] && [ "$has_line" = yes ]; then
          reason="has disable-model-invocation: true, but skills/$name does not declare invocation: \"manual\""
        fi
      else
        reason="is missing"
      fi
      echo "drift: $file $reason"
      status=1
    else
      mkdir -p "$(dirname "$file")"
      cp "$tmp" "$file"
      echo "write $file"
    fi
  done
done

# Only entries this script generated are removed: a skill that a tool's built-in
# creator wrote straight into an adapter directory must be moved, not lost.
for entry in .agents/skills/* .cursor/skills/* .claude/skills/*; do
  [ -e "$entry" ] || [ -L "$entry" ] || continue
  name=$(basename "$entry")
  case "$names" in *" $name "*) continue ;; esac
  generated=no
  if [ -L "$entry" ]; then
    case "$(readlink "$entry")" in ../../skills/*) generated=yes ;; esac
  elif [ -d "$entry" ] && [ "$(ls -A "$entry")" = SKILL.md ] &&
    grep -q "^<!-- Adapter: its frontmatter is a byte-identical copy" "$entry/SKILL.md"; then
    generated=yes
  fi
  if [ "$generated" = no ]; then
    echo "error: $entry is not a generated adapter; move it to skills/$name/, bring it up to docs/standards/agent-skills.md, and rerun" >&2
    status=1
  elif [ "$mode" = check ]; then
    echo "stale: $entry has no skill in skills/"
    status=1
  else
    rm -rf "$entry"
    echo "remove $entry"
  fi
done

exit "$status"
