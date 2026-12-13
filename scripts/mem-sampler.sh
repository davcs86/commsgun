#!/usr/bin/env bash
# The memory sampler of the migration spec's §7.3: follows one container by name, across restarts and recreates, and
# samples its cgroup's anonymous memory plus swap (cgroup v2: memory.stat anon + memory.swap.current; v1: memory.stat
# total_rss + total_swap), the peak decision 25 gates. Used by scripts/import-smoke.sh and scripts/soak.sh, and by the
# runbook's rehearsal and rollback window. Needs Linux, bash 5 and a Docker daemon; it only reads.
#
#   mem-sampler.sh [--interval <seconds>] [--once] [--ids <file>] <container-name>
#
# It samples until SIGTERM or SIGINT (with --once, also until the container exits), then prints one summary line:
#   mem-sampler: peak_bytes=<n> peak_mib=<n.n> cgroup=<v1|v2> samples=<n> containers=<n> restarts=<n> oom_kills=<n>
#     gaps=<n> gap_seconds=<n.n>
# A gap is a stretch longer than three intervals with no sample (the container down, restarting or recreated, or the
# sampler starved); with --once the container's own exit ends the run and is no gap. containers counts the container
# ids seen; --ids appends each new one to <file> (the runbook matches them to the kernel log's OOM kills, which stay
# authoritative: this sampler only sees the kills of a cgroup it read, from memory.events or memory.oom_control, and
# Docker's OOMKilled on an exit it saw). It prints nothing else, and never a container id.
set -euo pipefail

INTERVAL=1
ONCE=""
IDS=""
while [ "$#" -gt 1 ]; do
  case "$1" in
  --interval) INTERVAL="${2:?--interval needs seconds}"; shift 2 ;;
  --once) ONCE=1; shift ;;
  --ids) IDS="${2:?--ids needs a file}"; shift 2 ;;
  *) break ;;
  esac
done
[ "$#" -eq 1 ] || { echo "usage: mem-sampler.sh [--interval <seconds>] [--once] [--ids <file>] <container-name>" >&2; exit 2; }
NAME="$1"
case "$INTERVAL" in "" | *[!0-9.]* | .* | *.*.*) echo "mem-sampler: --interval must be a number of seconds" >&2; exit 2 ;; esac

# Microseconds since the epoch, without a fork; EPOCHREALTIME's separator follows the locale.
now_us() { local t="${EPOCHREALTIME//[!0-9]/}"; echo "$((10#$t))"; }
# The interval in microseconds, from a decimal number of seconds.
interval_us() {
  local whole="${INTERVAL%%.*}" frac=""
  case "$INTERVAL" in *.*) frac="${INTERVAL#*.}" ;; esac
  frac="${frac}000000"
  echo "$((10#${whole:-0} * 1000000 + 10#${frac:0:6}))"
}
GAP_US=$(($(interval_us) * 3))

stop=""
trap 'stop=1' TERM INT

peak=0 samples=0 restarts=0 recreates=0 ooms=0 gaps=0 gap_us=0
version="" stat="" swapfile="" oomfile="" anon_key="" swap_key="" pid="" id="" oom_seen=0
declare -A seen=()
last_us="$(now_us)"
had_sample=""

# resolve finds the container's current process and cgroup files; it fails while the container is not running.
resolve() {
  local out new_id new_pid running oomkilled line cg
  out="$(docker inspect --format '{{.Id}} {{.State.Pid}} {{.State.Running}} {{.State.OOMKilled}}' "$NAME" 2>/dev/null)" ||
    return 1
  read -r new_id new_pid running oomkilled <<<"$out"
  if [ -n "$id" ] && [ "$new_id" != "$id" ]; then
    recreates=$((recreates + 1))
  elif [ -n "$pid" ] && [ "$new_pid" != "$pid" ] && [ "$new_pid" != 0 ]; then
    restarts=$((restarts + 1))
  fi
  # Docker's flag for an exit this sampler saw (it is cleared when the container starts again), unless the cgroup's
  # own counter already counted that run's kill.
  if [ "$oomkilled" = true ] && [ "$running" != true ] && [ "${oom_flagged:-}" != "$new_id" ] && [ "$oom_seen" = 0 ]; then
    ooms=$((ooms + 1))
    oom_flagged="$new_id"
  fi
  id="$new_id"
  if [ -z "${seen[$id]:-}" ]; then
    seen[$id]=1
    [ -z "$IDS" ] || printf '%s\n' "$id" >>"$IDS"
  fi
  if [ "$running" != true ] || [ "$new_pid" = 0 ]; then return 1; fi
  [ "$new_pid" = "$pid" ] || oom_flagged=""
  pid="$new_pid"
  stat="" swapfile="" oomfile=""
  # The process can be gone by now: a file that vanished fails quietly, and the loop resolves again.
  { while IFS= read -r line; do
    case "$line" in
    0::*)
      cg="/sys/fs/cgroup${line#0::}"
      if [ -f "${cg}/memory.stat" ]; then
        version=v2 stat="${cg}/memory.stat" anon_key=anon swap_key="" oomfile="${cg}/memory.events"
        [ ! -f "${cg}/memory.swap.current" ] || swapfile="${cg}/memory.swap.current"
      fi
      ;;
    *:memory:*)
      cg="/sys/fs/cgroup/memory${line#*:memory:}"
      if [ -z "$stat" ] && [ -f "${cg}/memory.stat" ]; then
        version=v1 stat="${cg}/memory.stat" anon_key=total_rss swap_key=total_swap oomfile="${cg}/memory.oom_control"
      fi
      ;;
    esac
  done <"/proc/${pid}/cgroup"; } 2>/dev/null || return 1
  [ -n "$stat" ] || return 1
  oom_seen=0
}

# sample reads the current anon + swap into $now; it fails when the cgroup is gone.
sample() {
  local k v anon="" swap=0
  [ -d "/proc/${pid}" ] || return 1
  { while read -r k v; do
    if [ "$k" = "$anon_key" ]; then anon="$v"; fi
    if [ -n "$swap_key" ] && [ "$k" = "$swap_key" ]; then swap="$v"; fi
  done <"$stat"; } 2>/dev/null || return 1
  [ -n "$anon" ] || return 1
  if [ -n "$swapfile" ]; then { read -r swap <"$swapfile"; } 2>/dev/null || return 1; fi
  now=$((anon + swap))
}

# oom_count folds the cgroup's own OOM-kill counter (oom_kill) into the total, once per cgroup.
oom_count() {
  local k v n=0
  if [ -z "$oomfile" ] || [ ! -f "$oomfile" ]; then return 0; fi
  { while read -r k v; do
    if [ "$k" = oom_kill ]; then n="$v"; fi
  done <"$oomfile"; } 2>/dev/null || return 0
  if [ "$n" -gt "$oom_seen" ]; then
    ooms=$((ooms + n - oom_seen))
    oom_seen="$n"
  fi
}

tick=0
up=""
while [ -z "$stop" ]; do
  if [ -n "$up" ] && sample; then
    t="$(now_us)"
    if [ $((t - last_us)) -gt "$GAP_US" ] && [ -n "$had_sample" ]; then
      gaps=$((gaps + 1))
      gap_us=$((gap_us + t - last_us))
    fi
    last_us="$t" had_sample=1
    [ "$now" -le "$peak" ] || peak="$now"
    samples=$((samples + 1))
    tick=$((tick + 1))
    [ $((tick % 20)) -ne 0 ] || oom_count
  else
    [ -z "$up" ] || oom_count
    up=""
    if resolve; then
      up=1
      continue
    fi
    # --once: the container ran and is gone or stopped, so the run is over.
    if [ -n "$ONCE" ] && [ -n "$id" ]; then break; fi
  fi
  sleep "$INTERVAL"
done
[ -z "$up" ] || oom_count
# Following a container until told to stop, a stretch without samples at the end is a gap too.
t="$(now_us)"
if [ -z "$ONCE" ] && [ -n "$had_sample" ] && [ $((t - last_us)) -gt "$GAP_US" ]; then
  gaps=$((gaps + 1))
  gap_us=$((gap_us + t - last_us))
fi

mib="$((peak * 10 / 1048576))"
gs="$((gap_us / 100000))"
echo "mem-sampler: peak_bytes=${peak} peak_mib=$((mib / 10)).$((mib % 10)) cgroup=${version:-none} samples=${samples}" \
  "containers=${#seen[@]} restarts=${restarts} recreates=${recreates} oom_kills=${ooms} gaps=${gaps}" \
  "gap_seconds=$((gs / 10)).$((gs % 10))"
