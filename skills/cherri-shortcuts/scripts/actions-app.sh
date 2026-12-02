#!/bin/sh
# Shared Actions metadata and opt-in authoring, also usable from an unpacked Skill.
set -eu
SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
SKILL_DIR=$(CDPATH= cd -- "$SCRIPT_DIR/.." && pwd)
ADAPTER="$SKILL_DIR/providers/actions-app/consumer.py"
if [ ! -f "$ADAPTER" ]; then
  # Source checkout: use the same tracked files that the package tool includes.
  ADAPTER="$SKILL_DIR/../../tools/actions-app/consumer.py"
fi
if [ ! -f "$ADAPTER" ]; then
  echo '[CHERRI_ACTIONS_UNAVAILABLE] The shared Actions adapter is missing.' >&2
  exit 1
fi
if ! command -v python3 >/dev/null 2>&1; then
  echo '[CHERRI_ACTIONS_PYTHON] Install Python 3 to use the Actions adapter.' >&2
  exit 1
fi
if [ "${1:-}" = compile ]; then
  shift
  . "$SCRIPT_DIR/common.sh"
  ensure_cherri
  exec python3 -I -B "$ADAPTER" compile "$@" --compiler "$CHERRI_BIN_RESOLVED"
fi
exec python3 -I -B "$ADAPTER" "$@"
