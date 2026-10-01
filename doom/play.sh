#!/usr/bin/env bash
set -euo pipefail

script_dir=$(dirname -- "${BASH_SOURCE[0]}")
wad_file="${script_dir}/freedoom1.wad"

if ! command -v chocolate-doom >/dev/null 2>&1
then
   printf 'ERROR: Chocolate Doom is not installed. Run doom/install.sh first.\n' >&2
   exit 1
fi

if test ! -s "$wad_file"
then
   printf 'ERROR: Freedoom data is missing. Run doom/install.sh first.\n' >&2
   exit 1
fi

exec chocolate-doom -iwad "$wad_file" "$@"
