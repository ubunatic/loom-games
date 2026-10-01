#!/usr/bin/env bash
set -euo pipefail

freedoom_version="0.13.0"
freedoom_sha256="3f9b264f3e3ce503b4fb7f6bdcb1f419d93c7b546f4df3e874dd878db9688f59"
download_url="https://github.com/freedoom/freedoom/releases/download/v${freedoom_version}/freedoom-${freedoom_version}.zip"
install_dir="${XDG_DATA_HOME:-${HOME}/.local/share}/loom-doom"
bin_dir="${HOME}/.local/bin"

fail() {
   printf 'ERROR: %s\n' "$*" >&2
   exit 1
}

for tool in curl unzip sha256sum awk; do
   if ! command -v "$tool" >/dev/null 2>&1
   then fail "Required command not found: ${tool}"
   fi
done

if ! command -v chocolate-doom >/dev/null 2>&1
then
   if ! command -v sudo >/dev/null 2>&1
   then fail "Install Chocolate Doom with your package manager, then rerun this installer."
   fi

   if command -v apt-get >/dev/null 2>&1
   then sudo apt-get install chocolate-doom
   elif command -v dnf >/dev/null 2>&1
   then sudo dnf install chocolate-doom
   elif command -v pacman >/dev/null 2>&1
   then sudo pacman -S --needed chocolate-doom
   elif command -v zypper >/dev/null 2>&1
   then sudo zypper install chocolate-doom
   else fail "Install Chocolate Doom with your package manager, then rerun this installer."
   fi
fi

tmp_dir=$(mktemp -d)
trap 'rm -rf "$tmp_dir"' EXIT
archive="${tmp_dir}/freedoom.zip"

printf 'Downloading Freedoom %s...\n' "$freedoom_version"
curl --fail --silent --show-error --location --max-time 120 "$download_url" -o "$archive"
printf '%s  %s\n' "$freedoom_sha256" "$archive" | sha256sum --check --status || fail "Freedoom archive checksum mismatch."

wad_entry=$(unzip -Z1 "$archive" | awk '(^|/)freedoom1\.wad$ { print; exit }')
if test -z "$wad_entry"
then fail "freedoom1.wad was not found in the downloaded archive."
fi

mkdir -p "$install_dir" "$bin_dir"
unzip -p "$archive" "$wad_entry" > "${install_dir}/freedoom1.wad"
if test ! -s "${install_dir}/freedoom1.wad"
then fail "Downloaded Freedoom data is empty."
fi

script_dir=$(dirname -- "${BASH_SOURCE[0]}")
install -m 755 "${script_dir}/play.sh" "${install_dir}/play.sh"
ln -sfn "${install_dir}/play.sh" "${bin_dir}/chocolate-freedoom"

printf 'Freedoom data is installed. Launching Freedoom Phase 1 with Chocolate Doom...\n'
"${bin_dir}/chocolate-freedoom"
