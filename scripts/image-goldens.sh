#!/usr/bin/env bash
# Replays testdata/goldens against an API image (Phase 5b OQ-1): api/tools/record-goldens/image-replay, run inside a
# container of that image as its own user, starts the image's /commsgun-api for each case and requires the recorded
# bytes after the recorder's normalisation.
#
#   scripts/image-goldens.sh IMAGE [GOLDENS_DIR] [-run PATTERN]
set -euo pipefail

image="${1:?usage: $0 IMAGE [GOLDENS_DIR] [-run PATTERN]}"
shift
root="$(cd "$(dirname "$0")/.." && pwd)"
goldens="$root/testdata/goldens"
if [ $# -gt 0 ] && [ "${1#-}" = "$1" ]; then
  goldens="$(cd "$1" && pwd)"
  shift
fi

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
(cd "$root/api" && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o "$work/image-replay" ./tools/record-goldens/image-replay)
# The image's user (10001) reads the program and the goldens.
chmod 0755 "$work"

# --network none: loopback only, so api.resend.com can only be the stand-in the program serves on 127.0.0.1:443.
# The entrypoint is image-replay, which execs the image's /commsgun-api (its ENTRYPOINT) with the image's
# environment; the user, the filesystem and DATA_DIR=/data are the image's.
docker run --rm --network none \
  --add-host api.resend.com:127.0.0.1 \
  --sysctl net.ipv4.ip_unprivileged_port_start=0 \
  -v "$work:/replay:ro" -v "$goldens:/goldens:ro" \
  --entrypoint /replay/image-replay \
  "$image" -goldens /goldens -api /commsgun-api "$@"
