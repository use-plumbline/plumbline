#!/usr/bin/env bash
#
# Asserts that the three places the maintainer-owned path list appears all name
# the same set of paths:
#
#   .github/maintainer-owned-paths.txt   the source of truth; the gate reads it
#   docs/maintainer-owned-areas.md       the table a contributor reads
#   .github/pull_request_template.md     the checkbox the gate's gate 3 reads
#
# The list lived in three hand-synced copies before this existed, and the gate's
# own comment said so. Hand-syncing a list that decides what merges without
# review is the kind of thing that is correct until the day it is not.
#
# Also asserts the entries are shapes the gate's pattern builder can handle,
# since it escapes "." and nothing else.
#
# Run by CI. Exit 0 on agreement, 1 on drift.

set -euo pipefail

HERE=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
ROOT=$(cd "$HERE/../.." && pwd)

LIST="$ROOT/.github/maintainer-owned-paths.txt"
DOC="$ROOT/docs/maintainer-owned-areas.md"
TEMPLATE="$ROOT/.github/pull_request_template.md"

BEGIN='maintainer-owned-paths:begin'
END='maintainer-owned-paths:end'

fail=0
note() { echo "owned-paths: $*" >&2; fail=1; }

for f in "$LIST" "$DOC" "$TEMPLATE"; do
  [ -r "$f" ] || { echo "owned-paths: cannot read $f" >&2; exit 1; }
done

# --- the source of truth -------------------------------------------------
# Same filter the gate applies: drop comments and blank lines.
list_paths=$(grep -vE '^[[:space:]]*(#|$)' "$LIST" | sort -u)

if [ -z "$list_paths" ]; then
  echo "owned-paths: $LIST lists no paths" >&2
  exit 1
fi

# --- shape check ---------------------------------------------------------
# The gate escapes "." and nothing else, so any other regex metacharacter in
# an entry would silently change what the pattern matches.
# Stated as an allow-list rather than as a list of regex metacharacters to
# reject. Enumerating the metacharacters means writing a bracket expression
# full of backslashes whose meaning differs between a shell glob and a POSIX
# bracket expression — the kind of cleverness this check exists to prevent
# elsewhere. A path entry has no business containing anything but these.
allowed='A-Za-z0-9._/-'

while IFS= read -r p; do
  if printf '%s' "$p" | LC_ALL=C grep -q "[^$allowed]"; then
    note "entry has a character outside [$allowed], which the gate's pattern builder does not escape: $p"
  fi
  case $p in
    /*) note "entry must not start with / (the gate anchors at the repo root): $p" ;;
  esac
done <<<"$list_paths"

# --- extract between the markers ----------------------------------------
# Each file states its set inside the marker comments. Backticked tokens
# within that region are the paths; prose outside it is free to say anything.
between() {
  awk -v b="$BEGIN" -v e="$END" '
    index($0, b) { inside = 1; next }
    index($0, e) { inside = 0 }
    inside       { print }
  ' "$1"
}

backticked() {
  # shellcheck disable=SC2016  # the backticks are literal markdown, not a
  # command substitution to expand: the markers delimit a region whose paths
  # are written as `code` spans in both files.
  grep -oE '`[^`]+`' | tr -d '`' | sort -u
}

doc_region=$(between "$DOC")
tpl_region=$(between "$TEMPLATE")

[ -n "$doc_region" ] || note "no $BEGIN/$END region found in $DOC"
[ -n "$tpl_region" ] || note "no $BEGIN/$END region found in $TEMPLATE"

# In the doc the region is a table; take only the first cell of each row, so
# that a "why" column mentioning another path in backticks is not mistaken for
# a list entry.
doc_paths=$(printf '%s\n' "$doc_region" \
  | grep -E '^\|' \
  | awk -F'|' '{ print $2 }' \
  | backticked)
tpl_paths=$(printf '%s\n' "$tpl_region" | backticked)

compare() {
  local label=$1 got=$2
  local missing extra
  missing=$(comm -23 <(printf '%s\n' "$list_paths") <(printf '%s\n' "$got"))
  extra=$(comm -13 <(printf '%s\n' "$list_paths") <(printf '%s\n' "$got"))
  [ -n "$missing" ] && note "$label is missing: $(tr '\n' ' ' <<<"$missing")"
  [ -n "$extra" ] && note "$label names paths not in the list: $(tr '\n' ' ' <<<"$extra")"
  return 0
}

compare "$DOC" "$doc_paths"
compare "$TEMPLATE" "$tpl_paths"

if [ "$fail" -ne 0 ]; then
  echo "owned-paths: the list is the source of truth; update the others to match it." >&2
  exit 1
fi

echo "owned-paths: $(wc -l <<<"$list_paths") paths, and all three copies agree"
