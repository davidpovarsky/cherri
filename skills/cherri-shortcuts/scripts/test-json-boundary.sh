#!/bin/sh
set -eu
SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
. "$SCRIPT_DIR/common.sh"

# Execute the actual portable parser with original byte files. These are
# explicitly synthetic parser controls, not compiler or installed-package proof.
CONTROL_DIR=$(umask 077; mktemp -d "${TMPDIR:-/tmp}/cherri-json-controls.XXXXXX")
trap 'rm -rf "$CONTROL_DIR"' 0
trap 'exit 129' HUP
trap 'exit 130' INT
trap 'exit 143' TERM
CONTROL_FILE="$CONTROL_DIR/value.json"
CONTROL_COUNT=0

reject_control() {
  if json_file_is_valid_object "$CONTROL_FILE"; then
    echo "[CHERRI_JSON_CONTROL_FAILED] Accepted $1" >&2
    exit 1
  fi
  CONTROL_COUNT=$((CONTROL_COUNT + 1))
}

printf '%s' '{"field":"עברית🙂","empty":"","nested":[true,false,null,0,-2.5e+3,{"text":"line\nbreak","astral":"\ud83d\ude42"}]}' > "$CONTROL_FILE"
json_file_is_valid_object "$CONTROL_FILE"
[ "$(json_parse_object field < "$CONTROL_FILE")" = 'עברית🙂' ]
json_parse_object empty exists < "$CONTROL_FILE"
[ -z "$(json_parse_object empty < "$CONTROL_FILE")" ]
CONTROL_COUNT=$((CONTROL_COUNT + 1))

printf '{"field":"valid"}\000' > "$CONTROL_FILE"
reject_control raw_nul_after_object
printf '{"field":"a\000b"}' > "$CONTROL_FILE"
reject_control raw_nul_in_string
printf '{"field":"\377"}' > "$CONTROL_FILE"
reject_control invalid_utf8
printf '%s' '{"field":1,"\u0066ield":2}' > "$CONTROL_FILE"
reject_control escaped_duplicate_key
printf '%s' '{"field":"value" "other":0}' > "$CONTROL_FILE"
reject_control missing_comma
printf '%s' '{"field":01}' > "$CONTROL_FILE"
reject_control invalid_number
printf '%s' '{"field":"\ud800"}' > "$CONTROL_FILE"
reject_control unpaired_surrogate
printf '%s' '{"field":"one"}{"field":"two"}' > "$CONTROL_FILE"
reject_control concatenated_objects
printf '%s' '{"field":"\x"}' > "$CONTROL_FILE"
reject_control invalid_escape

printf 'CHERRI_JSON_BOUNDARY_CONTROLS pass=%s scope=synthetic_parser_only\n' "$CONTROL_COUNT"

# Projection uses the same complete parser before returning selected raw JSON
# values. Unselected fields still participate in every validity check.
PROJECTION_COUNT=0
assert_projection() {
  _projected=$(json_file_is_valid_object "$CONTROL_FILE" "$1" project) || {
    echo '[CHERRI_JSON_PROJECTION_FAILED] Valid object was rejected' >&2
    exit 1
  }
  if [ "$_projected" != "$2" ]; then
    echo '[CHERRI_JSON_PROJECTION_FAILED] Types, values, presence or order changed' >&2
    exit 1
  fi
  PROJECTION_COUNT=$((PROJECTION_COUNT + 1))
}
reject_projection() {
  if json_file_is_valid_object "$CONTROL_FILE" "${2:-field}" project > "$CONTROL_DIR/projected.json"; then
    echo "[CHERRI_JSON_PROJECTION_FAILED] Accepted $1" >&2
    exit 1
  fi
  if [ -s "$CONTROL_DIR/projected.json" ]; then
    echo "[CHERRI_JSON_PROJECTION_FAILED] Emitted partial data before rejecting $1" >&2
    exit 1
  fi
  PROJECTION_COUNT=$((PROJECTION_COUNT + 1))
}

printf '%s' '{"ignored":{"field":"shadow"},"field":"עברית🙂","empty":"","number":-0.0,"flag":false,"none":null,"object":{"k":[1,true]},"array":["x",2],"shell":"$(exit 84); `exit 85`"}' > "$CONTROL_FILE"
assert_projection 'field,empty,number,flag,none,object,array,shell,missing' '{"field":"עברית🙂","empty":"","number":-0.0,"flag":false,"none":null,"object":{"k":[1,true]},"array":["x",2],"shell":"$(exit 84); `exit 85`"}'
assert_projection 'missing,empty' '{"empty":""}'
assert_projection 'array,field' '{"array":["x",2],"field":"עברית🙂"}'
_projected=$(json_file_is_valid_object "$CONTROL_FILE" 'empty,number,flag,none,missing' project)
for _field in empty number flag none; do
  json_has_field "$_projected" "$_field"
  [ -z "$(json_extract_string "$_projected" "$_field")" ]
done
if json_has_field "$_projected" missing; then
  echo '[CHERRI_JSON_PROJECTION_FAILED] Missing field gained presence' >&2
  exit 1
fi
PROJECTION_COUNT=$((PROJECTION_COUNT + 1))

printf '%s' '{"\u0066ield":"\ud83d\ude42","unused":"line\nbreak"}' > "$CONTROL_FILE"
assert_projection field '{"field":"\ud83d\ude42"}'
printf '%s' '{"unused":{"field":"nested only"}}' > "$CONTROL_FILE"
assert_projection field '{}'

# A decoded NUL must not turn a different key into a contract selector on
# awk implementations that cannot retain NUL in their string values.
printf '%s' '{"fi\u0000eld":"wrong name"}' > "$CONTROL_FILE"
assert_projection field '{}'
if json_parse_object field exists < "$CONTROL_FILE"; then
  echo '[CHERRI_JSON_PROJECTION_FAILED] Control-bearing key aliased the selector' >&2
  exit 1
fi
[ -z "$(json_parse_object field < "$CONTROL_FILE")" ]
PROJECTION_COUNT=$((PROJECTION_COUNT + 1))

# NUL-bearing keys retain their complete identity for duplicate detection.
# Different NUL positions and an ordinary key must remain distinct.
printf '%s' '{"a\u0000b":1,"ab\u0000":2,"ab":3,"a\u0000\u0000b":4,"a\u0000b\u0000":5,"field":"present","unused":"a\u0000b"}' > "$CONTROL_FILE"
json_file_is_valid_object "$CONTROL_FILE"
assert_projection field '{"field":"present"}'
printf '%s' '{"field":"present","unused":{"a\u0000b":1,"ab\u0000":2,"ab":3}}' > "$CONTROL_FILE"
assert_projection 'field,unused' '{"field":"present","unused":{"a\u0000b":1,"ab\u0000":2,"ab":3}}'
printf '%s' '{"field":"present","a\u0000b":1,"\u0061\u0000\u0062":2}' > "$CONTROL_FILE"
reject_projection identical_escaped_nul_keys
printf '%s' '{"field":"present","unused":{"é\u0000x":1,"\u00e9\u0000x":2}}' > "$CONTROL_FILE"
reject_projection identical_utf8_nul_keys

for _escaped_control in '\n' '\r' '\t' '\b' '\f' '\u0000'; do
  printf '{"field":"a%sb","unused":0}' "$_escaped_control" > "$CONTROL_FILE"
  _projected=$(json_file_is_valid_object "$CONTROL_FILE" field project)
  if json_extract_string "$_projected" field > "$CONTROL_DIR/selected.txt"; then
    echo '[CHERRI_JSON_PROJECTION_FAILED] Selected control character accepted' >&2
    exit 1
  fi
  [ ! -s "$CONTROL_DIR/selected.txt" ]
  PROJECTION_COUNT=$((PROJECTION_COUNT + 1))
done

printf '%s' '{"field":"first","unused":[true,]}' > "$CONTROL_FILE"
reject_projection malformed_unselected_tail
printf '%s' '{"field":"first","unused":{"k":1,"\u006b":2}}' > "$CONTROL_FILE"
reject_projection nested_duplicate_unselected
printf '%s' '{"field":"first","\u0066ield":"second"}' > "$CONTROL_FILE"
reject_projection selected_escaped_duplicate
printf '%s' '{"field":"first","unused":"\ud800"}' > "$CONTROL_FILE"
reject_projection unselected_unpaired_surrogate
printf '{"field":"first","unused":"\377"}' > "$CONTROL_FILE"
reject_projection unselected_invalid_utf8
printf '{"field":"first"}\000' > "$CONTROL_FILE"
reject_projection raw_nul_after_object
printf '{"field":"a\000b"}' > "$CONTROL_FILE"
reject_projection raw_nul_in_string
printf '%s' '{"field":"first"}{"other":0}' > "$CONTROL_FILE"
reject_projection concatenated_object
printf '%s' '{"field":"first","unused":01}' > "$CONTROL_FILE"
reject_projection unselected_invalid_number
printf '%s' '{"field":"first","unused":' > "$CONTROL_FILE"
_depth=0
while [ "$_depth" -lt 66 ]; do
  printf '[' >> "$CONTROL_FILE"
  _depth=$((_depth + 1))
done
printf '0' >> "$CONTROL_FILE"
while [ "$_depth" -gt 0 ]; do
  printf ']' >> "$CONTROL_FILE"
  _depth=$((_depth - 1))
done
printf '}' >> "$CONTROL_FILE"
reject_projection unselected_excessive_depth
printf '%s' '{"field":"first"}' > "$CONTROL_FILE"
reject_projection duplicate_projection_request 'field,field'
reject_projection invalid_projection_request 'field,"injected"'

printf 'CHERRI_JSON_PROJECTION_CONTROLS pass=%s scope=synthetic_parser_only\n' "$PROJECTION_COUNT"
