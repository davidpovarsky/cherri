#!/bin/sh
set -eu
# Usage: test-compiler-pair.sh [2.4|3.0]
version=${1:-2.4}
case "$version" in
  2.4) other=3.0 ;;
  3.0) other=2.4 ;;
  *) echo "Unknown official version: $version" >&2; exit 2 ;;
esac
: "${CHERRI_UPSTREAM_BIN:?Set CHERRI_UPSTREAM_BIN to the absolute cherri-$version path}"
dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"
printf '%s\n' '@name = "Official"' 'show(@name)' > official.cherri
printf '%s\n' 'show("Default")' > default.cherri
printf '%s\n' 'show(' > invalid.cherri
printf '%s\n' 'untouched' > official_unsigned.shortcut
sh "$dir/build.sh" official.cherri "verified file.shortcut" --unsigned "--compiler=upstream-$version"
[ -s "verified file.shortcut" ]
sh "$dir/build.sh" default.cherri default.shortcut --unsigned
[ -s default.shortcut ]
cp "verified file.shortcut" saved
reject() {
  if "$@" > rejected.log 2>&1; then
    echo "Unexpected success: $*" >&2
    exit 1
  fi
  cmp "verified file.shortcut" saved
  [ "$(cat official_unsigned.shortcut)" = untouched ]
}
reject env CHERRI_UPSTREAM_BIN=/dev/null sh "$dir/build.sh" official.cherri "verified file.shortcut" --unsigned "--compiler=upstream-$version"
reject sh "$dir/build.sh" invalid.cherri "verified file.shortcut" --unsigned "--compiler=upstream-$version"
reject sh "$dir/build.sh" official.cherri "verified file.shortcut" --signed "--compiler=upstream-$version"
grep -q CHERRI_UPSTREAM_UNSIGNED_ONLY rejected.log
# The binary must be the version the caller named.
reject sh "$dir/build.sh" official.cherri "verified file.shortcut" --unsigned "--compiler=upstream-$other"
grep -q "Rebuild the paired Cherri compiler" rejected.log
reject sh "$dir/build.sh" official.cherri "verified file.shortcut" --unsigned
reject "$CHERRI_UPSTREAM_BIN" official.cherri --skip-sign "--unsigned-output=verified file.shortcut"
echo "Paired compiler integration passed for $version."
