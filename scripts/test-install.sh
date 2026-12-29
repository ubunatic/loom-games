#!/usr/bin/env bash
# Install loom-doom on clean distributions in containers and check the result.
#
#   scripts/test-install.sh                  # the local sources
#   VERSION=latest scripts/test-install.sh   # what `go install` gets users
#
# IMAGES overrides the distributions, ENGINE the container tool.
set -euo pipefail

cd "$(dirname "$0")/.."
engine=${ENGINE:-$(command -v podman || command -v docker)} || { echo "❌ podman or docker is needed" >&2; exit 1; }
images=${IMAGES:-"docker.io/library/archlinux:latest docker.io/library/ubuntu:24.04 docker.io/library/alpine:latest"}
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir "$tmp/bin"

if [ -n "${VERSION:-}" ]; then
  # A fresh module cache proves the version can really be downloaded.
  GOWORK=off CGO_ENABLED=0 GOBIN="$tmp/bin" GOMODCACHE="$tmp/mod" GOFLAGS=-modcacherw \
    go install "ubunatic.com/loom-games/cmd/loom-doom@$VERSION"
else
  CGO_ENABLED=0 go build -o "$tmp/bin/loom-doom" ./cmd/loom-doom
fi
go version -m "$tmp/bin/loom-doom" | awk '$1 == "mod" {print "testing", $2, $3}'

cat > "$tmp/bin/check.sh" <<'CHECK'
set -eu
export HOME=/root DEBIAN_FRONTEND=noninteractive
# Container images ship without package lists; a desktop has them.
if command -v pacman >/dev/null; then pacman -Sy >/dev/null
elif command -v apk >/dev/null; then apk update -q
else apt-get update -qq && apt-get install -y -qq ca-certificates >/dev/null
fi
/w/loom-doom setup --yes
second=$(/w/loom-doom setup --yes)
echo "$second"
case "$second" in *"packages: nothing to install"*) ;; *) echo "setup is not idempotent"; exit 1 ;; esac
test -s "$HOME/.local/share/games/doom/doom1.wad"
if command -v apk >/dev/null; then
  test -s /usr/share/soundfonts/default.sf2
else
  ls /usr/share/soundfonts/*.sf2 /usr/share/sounds/sf2/*.sf2 2>/dev/null | grep -q FluidR3_GM
  ldconfig -p | grep -q 'libSDL[23]'
fi
# Without display and sound server the engine must run until it is stopped.
status=0
timeout -s INT 10 /w/loom-doom engine -map 1 || status=$?
# BusyBox timeout reports the signal or the engine's own clean exit.
case "$status" in 124) ;; 0|130) command -v apk >/dev/null ;; *) false ;; esac || { echo "engine exit=$status"; exit 1; }
CHECK

failed=0
for image in $images; do
  log="$tmp/log"
  if timeout 1500 "$engine" run --rm -v "$tmp/bin:/w:ro,z" "$image" sh /w/check.sh >"$log" 2>&1; then
    echo "✅ $image"
  else
    echo "❌ $image"
    tail -40 "$log"
    failed=1
  fi
done
exit $failed
