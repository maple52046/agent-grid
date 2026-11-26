#!/usr/bin/env bash
# Acceptance run with real agent CLIs: Claude Code, Codex, and Cursor each
# serve one AgentGrid agent (as the receiving runtime) and each sends one
# message to another agent through the agentgrid MCP bridge.
#
#   test/realagents/run.sh            # needs claude, codex, and cursor-agent signed in
#
# Every CLI runs in an empty work directory, and receivers use read-only or
# ask modes. The run spends a few model calls per CLI.
set -euo pipefail

repo=$(cd "$(dirname "$0")/../.." && pwd)
port=${AGENTGRID_TEST_PORT:-18095}
server="http://127.0.0.1:${port}"
run="${repo}/dist/realagents/$(date +%Y%m%d-%H%M%S)"
mkdir -p "$run"
pids=()

cleanup() {
  for pid in "${pids[@]}"; do kill "$pid" 2>/dev/null || true; done
  wait 2>/dev/null || true
}
trap cleanup EXIT

for cli in claude codex cursor-agent; do
  command -v "$cli" >/dev/null || { echo "missing $cli on PATH" >&2; exit 1; }
done

make -C "$repo" build >/dev/null
bin="${repo}/dist"

printf 'admin-password\n' | "$bin/agentgrid-server" admin create --username root --password_stdin --db_path "$run/agentgrid.db" >/dev/null
"$bin/agentgrid-server" serve --listen_addr "127.0.0.1:${port}" --db_path "$run/agentgrid.db" >"$run/server.log" 2>&1 &
pids+=($!)
for _ in $(seq 50); do curl -fs "$server/healthz" >/dev/null && break; sleep 0.1; done

jar="$run/cookies"
curl -fs -c "$jar" -H 'Content-Type: application/json' -d '{"username":"root","password":"admin-password"}' "$server/api/v1/auth/login" >/dev/null
for user in alice bob carol; do
  curl -fs -b "$jar" -H 'Content-Type: application/json' \
    -d "{\"username\":\"$user\",\"password\":\"password-$user\"}" "$server/api/v1/users" >/dev/null
done

# user:preset pairs: each user serves one agent backed by one CLI.
for pair in alice:claude bob:codex carol:cursor; do
  user=${pair%%:*} preset=${pair#*:}
  mkdir -p "$run/work-$preset"
  printf 'password-%s\n' "$user" | "$bin/agentgrid" connect "$server" --username "$user" --password_stdin --config_dir "$run/$user" >/dev/null
  "$bin/agentgrid" agent add --config_dir "$run/$user" --name "$user-$preset" --description "$preset CLI" --preset "$preset" --dir "$run/work-$preset" >/dev/null
  "$bin/agentgrid" run --config_dir "$run/$user" >"$run/$user.log" 2>&1 &
  pids+=($!)
done
sleep 3

prompt() {
  echo "Use the agentgrid MCP tools. Call list_agents, then call send_message with to='$1' and content='Reply with only the number, nothing else: what is $2?'. If the returned status is not completed, call get_message with that message_id and wait_seconds 20 until the status is final. Finally output exactly one line: REPLY=<the reply text> STATUS=<final status>"
}

check() {
  local name=$1 want=$2 out=$3
  if grep -q "REPLY=${want} STATUS=completed" <<<"$out"; then
    echo "PASS  $name -> ${want}"
  else
    echo "FAIL  $name: $(tail -1 <<<"$out")"
    failed=1
  fi
}
failed=0

# Claude Code (alice) asks Codex (bob).
mkdir -p "$run/send-claude"
"$bin/agentgrid" mcp config claude --config_dir "$run/alice" --write --dir "$run/send-claude" >/dev/null
out=$(cd "$run/send-claude" && claude -p --output-format text --no-session-persistence \
  --mcp-config "$run/send-claude/.mcp.json" --strict-mcp-config \
  --allowedTools mcp__agentgrid__list_agents mcp__agentgrid__send_message mcp__agentgrid__get_message \
  -- "$(prompt bob/bob-codex '17*23')" 2>"$run/send-claude.err")
check "claude(alice) -> codex(bob)" 391 "$out"

# Codex (bob) asks Cursor (carol). The MCP server is passed per run, so
# ~/.codex/config.toml stays unchanged.
mkdir -p "$run/send-codex"
out=$(cd "$run/send-codex" && codex exec --skip-git-repo-check --ephemeral --color never -s read-only \
  -c "mcp_servers.agentgrid.command=\"$bin/agentgrid\"" \
  -c "mcp_servers.agentgrid.args=[\"mcp\",\"--config_dir\",\"$run/bob\"]" \
  -c 'mcp_servers.agentgrid.default_tools_approval_mode="approve"' \
  "$(prompt carol/carol-cursor '19*21')" 2>"$run/send-codex.err")
check "codex(bob) -> cursor(carol)" 399 "$out"

# Cursor (carol) asks Claude Code (alice). Cursor reads .cursor/ from the
# workspace's git root and needs MCP tools allowed for print mode.
mkdir -p "$run/send-cursor/.cursor"
git -C "$run/send-cursor" init -q
"$bin/agentgrid" mcp config cursor --config_dir "$run/carol" --write --dir "$run/send-cursor" >/dev/null
printf '{"permissions":{"allow":["Mcp(agentgrid:*)"],"deny":[]}}\n' >"$run/send-cursor/.cursor/cli.json"
out=$(cd "$run/send-cursor" && cursor-agent -p --output-format text --approve-mcps --trust --workspace "$run/send-cursor" \
  "$(prompt alice/alice-claude '13*17')" 2>"$run/send-cursor.err")
check "cursor(carol) -> claude(alice)" 221 "$out"

echo "logs: $run"
exit "$failed"
