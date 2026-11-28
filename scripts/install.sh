#!/bin/sh
set -eu

if [ -n "${IMECTL_BIN:-}" ]; then
	printf '%s\n' "$IMECTL_BIN"
	exit 0
fi

root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
version=${IMECTL_VERSION:-v$(tr -d '[:space:]' <"$root/version.txt")}
data=${XDG_DATA_HOME:-$HOME/.local/share}/imectl
bin=$data/$version/imectl

if [ "${1:-}" = --cached ]; then
	[ -x "$bin" ]
	exit
fi

download() {
	os=$(uname -s | tr '[:upper:]' '[:lower:]')
	case $(uname -m) in
	x86_64 | amd64) arch=amd64 ;;
	arm64 | aarch64) arch=arm64 ;;
	*) echo "imectl: unsupported architecture: $(uname -m)" >&2 && return 1 ;;
	esac
	asset=imectl-$os-$arch
	url=https://github.com/ToshihiroOgino/imectl/releases/download/$version

	mkdir -p "$data" || return 1
	tmp=$(mktemp -d "$data/download.XXXXXX") || return 1
	trap 'rm -rf "$tmp"' EXIT
	for file in "$asset" checksums.txt; do
		curl -fsSL --connect-timeout 5 --max-time 60 -o "$tmp/$file" "$url/$file" || return 1
	done

	expected=$(awk -v name="$asset" '$2 == name { print $1 }' "$tmp/checksums.txt")
	if command -v sha256sum >/dev/null 2>&1; then
		actual=$(sha256sum "$tmp/$asset")
	else
		actual=$(shasum -a 256 "$tmp/$asset")
	fi
	if [ -z "$expected" ] || [ "${actual%% *}" != "$expected" ]; then
		echo "imectl: checksum mismatch: $asset" >&2
		return 1
	fi
	chmod +x "$tmp/$asset" && mkdir -p "$data/$version" && mv -f "$tmp/$asset" "$bin"
}

if [ ! -x "$bin" ] && ! download; then
	bin=$(for file in "$data"/v*/imectl; do
		if [ -x "$file" ]; then printf '%s\n' "$file"; fi
	done | sort -V | tail -n 1)
	[ -n "$bin" ] || exit 1
	echo "imectl: failed to download $version, using $bin" >&2
fi
printf '%s\n' "$bin"
