#!/bin/sh
set -eu
SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
. "$SCRIPT_DIR/common.sh"

if [ "$#" -lt 1 ]; then
  echo "Usage: build.sh SOURCE.cherri [OUTPUT.shortcut] [--signed|--unsigned [--release]] [--compiler=v2|--compiler=upstream-2.4|--compiler=upstream-3.0] [--contacts|--anyone] [--original=ORIGINAL.plist --allowed-delta=POLICY.json] [--scenarios=FILE.json] [--allow-debug-errors]" >&2
  exit 2
fi
SOURCE=$1
shift
OUTPUT=""
MODE=signed
RELEASE=0
COMPILER=v2
SHARE=anyone
ORIGINAL=""
POLICY=""
SCENARIOS=""
ALLOW_DEBUG_ERRORS=0

if [ "$#" -gt 0 ]; then
  case "$1" in
    --*) ;;
    *) OUTPUT=$1; shift ;;
  esac
fi
for arg in "$@"; do
  case "$arg" in
    --compiler=v2|--compiler=upstream-2.4|--compiler=upstream-3.0) COMPILER=${arg#--compiler=} ;;
    --signed) MODE=signed ;;
    --unsigned) MODE=unsigned ;;
    --release) RELEASE=1 ;;
    --contacts) SHARE=contacts ;;
    --anyone) SHARE=anyone ;;
    --original=*) ORIGINAL=${arg#--original=} ;;
    --allowed-delta=*) POLICY=${arg#--allowed-delta=} ;;
    --scenarios=*) SCENARIOS=${arg#--scenarios=} ;;
    --allow-debug-errors) ALLOW_DEBUG_ERRORS=1 ;;
    *) echo "Unknown option: $arg" >&2; exit 2 ;;
  esac
done

# What the user installs is always clean.
[ "$MODE" = unsigned ] || RELEASE=1

[ -z "$SCENARIOS" ] || [ -f "$SCENARIOS" ] || { echo "Scenarios not found: $SCENARIOS" >&2; exit 1; }
[ -f "$SOURCE" ] || { echo "Source not found: $SOURCE" >&2; exit 1; }
SOURCE_DIR=$(CDPATH= cd -- "$(dirname -- "$SOURCE")" && pwd)
SOURCE_ABS="$SOURCE_DIR/$(basename -- "$SOURCE")"
if [ -z "$OUTPUT" ]; then
  OUTPUT=${SOURCE_ABS%.*}.shortcut
fi
mkdir -p "$(dirname -- "$OUTPUT")"
OUTPUT_DIR=$(CDPATH= cd -- "$(dirname -- "$OUTPUT")" && pwd)
OUTPUT_ABS="$OUTPUT_DIR/$(basename -- "$OUTPUT")"
if [ "$SOURCE_ABS" = "$OUTPUT_ABS" ] || [ "$SOURCE_ABS" -ef "$OUTPUT_ABS" ]; then
  echo "[CHERRI_BUILD_INPUT_ALIAS] Output must not replace the source." >&2
  exit 2
fi
if [ -e "$OUTPUT_ABS" ] && [ ! -f "$OUTPUT_ABS" ]; then
  echo "[CHERRI_BUILD_OUTPUT_TYPE] Output is not a regular file." >&2
  exit 2
fi

# Prepared workspaces carry their own immutable original. Imported source copied
# elsewhere must name that original explicitly before the signing step.
if [ "$MODE" = signed ]; then
  if [ -z "$ORIGINAL" ] && [ -f "$SOURCE_DIR/../original/shortcut.plist" ]; then
    ORIGINAL="$SOURCE_DIR/../original/shortcut.plist"
  fi
fi
if [ -n "$ORIGINAL" ] || [ -n "$POLICY" ]; then
  if [ -z "$ORIGINAL" ] || [ -z "$POLICY" ] || [ ! -f "$ORIGINAL" ] || [ ! -f "$POLICY" ]; then
    echo "[CHERRI_EDIT_POLICY_REQUIRED] Provide an existing original and explicit allowed-delta policy." >&2
    exit 2
  fi
  if [ "$ORIGINAL" -ef "$OUTPUT_ABS" ] || [ "$POLICY" -ef "$OUTPUT_ABS" ]; then
    echo "[CHERRI_BUILD_INPUT_ALIAS] Output must not replace the original or edit policy." >&2
    exit 2
  fi
fi

if [ "$COMPILER" != v2 ]; then
  if [ "$MODE" != unsigned ] || [ -n "$ORIGINAL" ]; then
    echo "[CHERRI_UPSTREAM_UNSIGNED_ONLY] Signing and native edits require V2." >&2
    exit 2
  fi
  if [ -z "${CHERRI_UPSTREAM_BIN:-}" ]; then
    echo "Set CHERRI_UPSTREAM_BIN to the paired cherri-${COMPILER#upstream-} binary." >&2
    exit 2
  fi
fi
ensure_cherri
STAGE=$(mktemp -d "$OUTPUT_DIR/.cherri-build.XXXXXXXX")
trap 'rm -rf "$STAGE"' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
UNSIGNED="$STAGE/verified-unsigned.shortcut"

if [ "$COMPILER" != v2 ]; then
  # The original official CLI ignores --output when
  # unsigned. Check that the safe staging option exists before parsing.
  if [ "$("$CHERRI_UPSTREAM_BIN" --version --no-ansi)" != "Cherri Compiler v${COMPILER#upstream-}.0" ] ||
     ! "$CHERRI_UPSTREAM_BIN" --help | grep -q -e '--unsigned-output='; then
    echo "Rebuild the paired Cherri compiler with unsigned staging support." >&2
    exit 2
  fi
  "$CHERRI_UPSTREAM_BIN" "$SOURCE_ABS" --skip-sign "--unsigned-output=$UNSIGNED" --no-ansi
else
  # The explicit V2 compile command writes exactly this file. No sibling-file
  # discovery, preexisting output deletion, or second compilation is needed.
  # With no immutable original, the canonical session must prove this compilation
  # did not load native workflow provenance (including through local modules).
  # The decision comes from actual lowering, independent of source formatting.
  set -- compile "$SOURCE_ABS" --skip-sign "--output=$UNSIGNED" --no-ansi
  # Debugging calls belong to the versions an agent tests, never to the one the user installs.
  [ "$RELEASE" = 0 ] || set -- "$@" --build-profile=release
  if [ "$MODE" = signed ] && [ -z "$ORIGINAL" ]; then
    set -- "$@" --require-authored-workflow
  fi
  "$CHERRI_BIN_RESOLVED" "$@"
fi
[ -s "$UNSIGNED" ] || { echo "Unsigned compilation produced no Shortcut." >&2; exit 1; }
GATE="$STAGE/edit-verification.json"
if [ -n "$ORIGINAL" ]; then
  if ! "$CHERRI_BIN_RESOLVED" verify-edit "$ORIGINAL" "$UNSIGNED" "--allowed-delta=$POLICY" --json > "$GATE" 2>&1; then
    cat "$GATE" >&2
    echo "[CHERRI_EDIT_GATE_FAILED] Finalization stopped; original and previous output are preserved." >&2
    exit 1
  fi
else
  if ! "$CHERRI_BIN_RESOLVED" verify-edit "$UNSIGNED" "$UNSIGNED" --json > "$GATE" 2>&1; then
    cat "$GATE" >&2
    echo "[CHERRI_EDIT_GATE_FAILED] Compiler comparison entrypoint is required." >&2
    exit 1
  fi
fi
# Validate the original bytes before shell substitution can remove NULs. Only
# the exact top-level Boolean grants success; nested fields cannot authorize it.
if ! GATE_RESULT=$(json_file_is_valid_object "$GATE" ok project) || [ "$GATE_RESULT" != '{"ok":true}' ]; then
  echo "[CHERRI_EDIT_GATE_FAILED] Comparison returned no successful structured receipt." >&2
  exit 1
fi

# Every build is debugged. An installed compiler older than the debugger still
# builds, and says that this check did not run.
if "$CHERRI_BIN_RESOLVED" debug 2>&1 | grep -q CHERRI_DEBUG_USAGE; then
  REPORT="$STAGE/debug.json"
  if [ "$COMPILER" = v2 ]; then set -- debug "$SOURCE_ABS"; else set -- debug "$UNSIGNED"; fi
  [ -z "$SCENARIOS" ] || set -- "$@" "--scenarios=$SCENARIOS"
  DEBUG_CODE=0
  "$CHERRI_BIN_RESOLVED" "$@" > "$REPORT" || DEBUG_CODE=$?
  [ "$DEBUG_CODE" -le 1 ] || { echo "[CHERRI_DEBUG_FAILED] The debugger could not read its input." >&2; exit "$DEBUG_CODE"; }
  mv -f "$REPORT" "${OUTPUT_ABS%.*}.debug.json"
  if [ "$DEBUG_CODE" = 0 ]; then
    echo "Debugged. Read every step, output and warning: ${OUTPUT_ABS%.*}.debug.json" >&2
  else
    echo "[CHERRI_DEBUG_ERRORS] Debugging found errors: ${OUTPUT_ABS%.*}.debug.json" >&2
    # An imported Shortcut may carry its author's own faults, so only new work is stopped.
    if [ "$MODE" = signed ] && [ -z "$ORIGINAL" ] && [ "$ALLOW_DEBUG_ERRORS" = 0 ]; then
      echo "Signing stopped. Fix them, or pass --allow-debug-errors when the simulation itself is wrong." >&2
      exit 1
    fi
  fi
  if [ "$RELEASE" = 1 ]; then
    "$CHERRI_BIN_RESOLVED" debug "$UNSIGNED" --release > "$STAGE/release.json" || true
    if grep -q E_DEBUG_LEFTOVER "$STAGE/release.json"; then
      echo "[CHERRI_DEBUG_LEFTOVER] The final build still holds debugging actions." >&2
      exit 1
    fi
  fi
else
  [ -z "$SCENARIOS" ] || { echo "The installed compiler cannot run scenarios. Update it with setup.sh." >&2; exit 2; }
  echo "The installed compiler has no debugger, so only compilation was checked." >&2
fi

if [ "$MODE" = signed ]; then
  SIGNED="$STAGE/$(basename -- "$OUTPUT_ABS")"
  # Sign the same bytes that passed the complete document gate. The public sign
  # command retains its configured service selection and AEA1 validation.
  if [ -n "${CHERRI_SIGNING_SERVER:-}" ]; then
    "$CHERRI_BIN_RESOLVED" sign "$UNSIGNED" "--output=$SIGNED" "--source-file=$SOURCE_ABS" "--signing-server=$CHERRI_SIGNING_SERVER" "--share=$SHARE" --no-ansi
  else
    "$CHERRI_BIN_RESOLVED" sign "$UNSIGNED" "--output=$SIGNED" "--source-file=$SOURCE_ABS" --hubsign "--share=$SHARE" --no-ansi
  fi
  HEADER=$(dd if="$SIGNED" bs=1 count=4 2>/dev/null || true)
  if [ ! -s "$SIGNED" ] || [ "$HEADER" != AEA1 ]; then
    echo "[CHERRI_SIGN_INVALID] Signing did not produce an AEA1 Shortcut." >&2
    exit 1
  fi
  mv -f "$SIGNED" "$OUTPUT_ABS"
else
  mv -f "$UNSIGNED" "$OUTPUT_ABS"
fi
printf '%s\n' "$OUTPUT_ABS"
