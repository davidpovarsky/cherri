#!/bin/sh
# Reads a request from `cherri debug` on standard input, runs it in this Mac's
# Shortcuts engine, and prints one JSON answer. Nothing is imported or signed.
set -eu
here=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
[ "$(uname)" = Darwin ] || { echo '{"unavailable":"not a Mac"}'; exit 3; }
library="$here/.build/engine-$(sw_vers -buildVersion)-$(shasum -a 256 "$here/engine.m" | cut -c1-16).dylib"
if [ ! -f "$library" ]; then
  mkdir -p "$here/.build"
  clang -dynamiclib -fobjc-arc -arch arm64 -arch arm64e -framework Foundation "$here/engine.m" -o "$library.$$" >&2
  codesign -s - -f "$library.$$" 2>/dev/null
  mv -f "$library.$$" "$library"
fi
request=$(mktemp -t cherri-run)
trap 'rm -f "$request"' EXIT
cat > "$request"
# mktemp answers with the /var link, and the sandbox knows only the real path.
request=$(cd "$(dirname "$request")" && pwd -P)/$(basename "$request")
CHERRI_RUN_INPUT="$request" CHERRI_RUN_SECONDS="${CHERRI_RUN_SECONDS:-20}" /usr/bin/sandbox-exec -D HERE="$here" -D REQUEST="$request" -f "$here/engine.sb" /usr/bin/perl "$here/run.pl" "$library" -AppleLocale "${CHERRI_RUN_LOCALE:-en_US}" -AppleLanguages "(en)"
