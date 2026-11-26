#!/usr/bin/env bash
# Scale acceptance run against the real binaries:
#   - 30 agents (10 clients x 3 agents) stay connected for DURATION seconds,
#     sampled every 30 s, with the server's memory and CPU recorded;
#   - 50 channels are created and managed (members, invitations, listing,
#     deletion).
#
#   test/acceptance/scale.sh             # DURATION=600 by default
set -euo pipefail

repo=$(cd "$(dirname "$0")/../.." && pwd)
port=${AGENTGRID_TEST_PORT:-18096}
duration=${DURATION:-600}
server="http://127.0.0.1:${port}"
run="${repo}/dist/scale/$(date +%Y%m%d-%H%M%S)"
mkdir -p "$run"
pids=()
cleanup() {
  for pid in "${pids[@]}"; do kill "$pid" 2>/dev/null || true; done
  wait 2>/dev/null || true
}
trap cleanup EXIT

make -C "$repo" build >/dev/null
bin="${repo}/dist"
printf 'admin-password\n' | "$bin/agentgrid-server" admin create --username root --password_stdin --db_path "$run/agentgrid.db" >/dev/null
"$bin/agentgrid-server" serve --listen_addr "127.0.0.1:${port}" --db_path "$run/agentgrid.db" >"$run/server.log" 2>&1 &
server_pid=$!
pids+=("$server_pid")
for _ in $(seq 50); do curl -fs "$server/healthz" >/dev/null && break; sleep 0.1; done

api() { # api <cookie-jar> <method> <path> [json]
  curl -fsS -b "$1" -c "$1" -X "$2" -H 'Content-Type: application/json' ${4:+-d "$4"} "$server$3"
}
root="$run/root.jar"
api "$root" POST /api/v1/auth/login '{"username":"root","password":"admin-password"}' >/dev/null

# 10 users, one client each, three echo agents per client.
for u in $(seq -w 1 10); do
  user="user$u"
  api "$root" POST /api/v1/users "{\"username\":\"$user\",\"password\":\"password-$user\"}" >/dev/null
  printf 'password-%s\n' "$user" | "$bin/agentgrid" connect "$server" --username "$user" --password_stdin --config_dir "$run/$user" >/dev/null
  for a in 1 2 3; do
    "$bin/agentgrid" agent add --config_dir "$run/$user" --name "agent$a" --description "echo agent" -- cat >/dev/null
  done
  "$bin/agentgrid" run --config_dir "$run/$user" >"$run/$user.log" 2>&1 &
  pids+=($!)
done

online() { api "$root" GET '/api/v1/agents?status=online' | python3 -c 'import json,sys; print(len(json.load(sys.stdin)["agents"]))'; }
rss_kib() { awk '/VmRSS/ {print $2}' "/proc/$server_pid/status"; }
cpu_ticks() { awk '{print $14+$15}' "/proc/$server_pid/stat"; }

sleep 5
echo "time_s online server_rss_mib" | tee "$run/presence.txt"
start=$(date +%s)
ticks0=$(cpu_ticks)
min_online=30
while :; do
  elapsed=$(( $(date +%s) - start ))
  n=$(online)
  (( n < min_online )) && min_online=$n
  printf '%d %d %.1f\n' "$elapsed" "$n" "$(echo "$(rss_kib)/1024" | bc -l)" | tee -a "$run/presence.txt"
  (( elapsed >= duration )) && break
  sleep 30
done
ticks1=$(cpu_ticks)
hz=$(getconf CLK_TCK)
cpu_pct=$(echo "100 * ($ticks1 - $ticks0) / $hz / $duration" | bc -l)

# 50 channels: user01 creates them, adds an own agent, and invites user02's
# agent; user02 accepts half of the invitations.
u1="$run/user01.jar" u2="$run/user02.jar"
api "$u1" POST /api/v1/auth/login '{"username":"user01","password":"password-user01"}' >/dev/null
api "$u2" POST /api/v1/auth/login '{"username":"user02","password":"password-user02"}' >/dev/null
for i in $(seq -w 1 50); do
  api "$u1" POST /api/v1/channels "{\"slug\":\"team-$i\",\"description\":\"scale channel $i\"}" >/dev/null
  api "$u1" POST "/api/v1/channels/user01%2Fteam-$i/members" '{"agent":"user01/agent1"}' >/dev/null
  api "$u1" POST "/api/v1/channels/user01%2Fteam-$i/members" '{"agent":"user02/agent1"}' >/dev/null
done
pending=$(api "$u2" GET '/api/v1/invitations?status=pending' | python3 -c 'import json,sys; print(" ".join(i["id"] for i in json.load(sys.stdin)["invitations"]))')
count=0
for id in $pending; do
  (( count % 2 == 0 )) && api "$u2" POST "/api/v1/invitations/$id/accept" >/dev/null
  count=$((count + 1))
done
channels=$(api "$u1" GET '/api/v1/channels?related=true' | python3 -c 'import json,sys; c=json.load(sys.stdin)["channels"]; print(len([x for x in c if x["name"].startswith("user01/team-")]), sum(x["member_count"] for x in c if x["name"].startswith("user01/team-")))')
memberships=$(api "$u1" GET /api/v1/agents/user01%2Fagent1 >/dev/null && echo ok)
for i in $(seq -w 26 50); do api "$u1" DELETE "/api/v1/channels/user01%2Fteam-$i" >/dev/null; done
left=$(api "$u1" GET '/api/v1/channels?related=true' | python3 -c 'import json,sys; print(len([x for x in json.load(sys.stdin)["channels"] if x["name"].startswith("user01/team-")]))')

read -r created members <<<"$channels"
echo
echo "30 agents for ${duration}s: lowest online count ${min_online}/30; server CPU $(printf '%.2f' "$cpu_pct")%; RSS $(tail -1 "$run/presence.txt" | awk '{print $3}') MiB"
echo "50 channels: created ${created}, members ${members} (expected 75: 50 own + 25 accepted invitations), ${left} left after deleting 25; agent lookup ${memberships}"
status=0
(( min_online == 30 )) || { echo "FAIL presence"; status=1; }
(( created == 50 && members == 75 && left == 25 )) || { echo "FAIL channels"; status=1; }
(( status == 0 )) && echo "PASS"
echo "logs: $run"
exit "$status"
