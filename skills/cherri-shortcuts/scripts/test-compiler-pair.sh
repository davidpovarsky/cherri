#!/bin/sh
set -eu
: "${CHERRI_UPSTREAM_BIN:?Set CHERRI_UPSTREAM_BIN to the absolute cherri-2.4 path}"
dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"
printf '%s\n' '@name = "Official"' 'show(@name)' > official.cherri
printf '%s\n' 'show("Default")' > default.cherri
printf '%s\n' 'show(' > invalid.cherri
printf '%s\n' 'untouched' > official_unsigned.shortcut
sh "$dir/build.sh" official.cherri "verified file.shortcut" --unsigned --compiler=upstream-2.4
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
reject env CHERRI_UPSTREAM_BIN=/dev/null sh "$dir/build.sh" official.cherri "verified file.shortcut" --unsigned --compiler=upstream-2.4
reject sh "$dir/build.sh" invalid.cherri "verified file.shortcut" --unsigned --compiler=upstream-2.4
reject sh "$dir/build.sh" official.cherri "verified file.shortcut" --signed --compiler=upstream-2.4
grep -q CHERRI_UPSTREAM_UNSIGNED_ONLY rejected.log
reject sh "$dir/build.sh" official.cherri "verified file.shortcut" --unsigned
reject "$CHERRI_UPSTREAM_BIN" official.cherri --skip-sign "--unsigned-output=verified file.shortcut"
echo "Paired compiler integration passed."
