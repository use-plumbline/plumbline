#!/usr/bin/env bash
#
# Reconcile corpus/classification.tsv against the last corpus run and print the
# tables docs/corpus-run.md publishes.
#
#   ./corpus/classify.sh            print the per-rule and per-repository tables
#   ./corpus/classify.sh --check    exit non-zero if the hand classification and
#                                   the tool disagree about how many findings
#                                   there are
#
# Why this exists: the precision figures in docs/corpus-run.md are the one set
# of numbers in this repository that a command cannot produce on its own. They
# come from reading each finding against its source line, which is a human
# judgement stored in classification.tsv. What a command *can* do is prove that
# the judgement covers every finding the tool reported and nothing else — so a
# finding added by a rule change, or a row left behind by a corpus pin moving,
# shows up instead of quietly skewing a published percentage.
#
# Precision here is tp / (tp + fp). Undecidable rows are excluded from the
# denominator rather than counted as either: a finding whose status depends on a
# threat model the rule cannot see is not evidence for or against the rule.
# Their count is printed so the exclusion is visible.

set -euo pipefail

root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
tsv="$root/corpus/classification.tsv"
summary="$root/corpus/checkouts/.summary"

check=false
[ "${1:-}" = "--check" ] && check=true

for f in "$tsv" "$summary"; do
  if [ ! -f "$f" ]; then
    echo "classify: $f not found" >&2
    [ "$f" = "$summary" ] && echo "classify: run 'make corpus' first" >&2
    exit 1
  fi
done

# Every rule the tool reported on, in the summary's own order.
rules=$(awk -F'\t' '$2 != "files" && $2 != "unparsed" { print $2 }' "$summary" | sort -u)

status=0

echo "Per rule"
echo
echo "| Rule | Findings | True positive | False positive | Undecidable | Precision |"
echo "| --- | --- | --- | --- | --- | --- |"
for rid in $rules; do
  reported=$(awk -F'\t' -v r="$rid" '$2 == r { s += $3 } END { print s + 0 }' "$summary")
  tp=$(awk -F'\t' -v r="$rid" 'NR > 1 && $1 !~ /^#/ && $2 == r && $5 == "tp"' "$tsv" | wc -l)
  fp=$(awk -F'\t' -v r="$rid" 'NR > 1 && $1 !~ /^#/ && $2 == r && $5 == "fp"' "$tsv" | wc -l)
  ud=$(awk -F'\t' -v r="$rid" 'NR > 1 && $1 !~ /^#/ && $2 == r && $5 == "undecidable"' "$tsv" | wc -l)
  classified=$((tp + fp + ud))

  precision=$(awk -v t="$tp" -v f="$fp" 'BEGIN {
    if (t + f > 0) printf "%.0f%% (n=%d)", 100 * t / (t + f), t + f; else printf "n/a"
  }')

  # The backticks in these formats are markdown, not command substitution,
  # which is why they are single-quoted and why SC2016 is wrong about them.
  # shellcheck disable=SC2016
  if [ "$reported" -ne "$classified" ]; then
    printf '| `%s` | %d | %d | %d | %d | **UNRECONCILED** |\n' \
      "$rid" "$reported" "$tp" "$fp" "$ud"
    echo "classify: $rid: tool reported $reported findings, classification has $classified" >&2
    status=1
  else
    printf '| `%s` | %d | %d | %d | %d | %s |\n' \
      "$rid" "$reported" "$tp" "$fp" "$ud" "$precision"
  fi
done

echo
echo "Per repository"
echo
echo "| Repository | Files linted | Could not parse | Findings |"
echo "| --- | --- | --- | --- |"
awk -F'\t' '
  $2 == "files"    { files[$1] = $3; order[++n] = $1 }
  $2 == "unparsed" { unparsed[$1] = $3 }
  $2 != "files" && $2 != "unparsed" { found[$1] += $3 }
  END {
    for (i = 1; i <= n; i++) {
      r = order[i]
      printf "| `%s` | %d | %d | %d |\n", r, files[r], unparsed[r] + 0, found[r] + 0
      tf += files[r]; tu += unparsed[r] + 0; tfound += found[r] + 0
    }
    printf "| **Total** | **%d** | **%d** | **%d** |\n", tf, tu, tfound
  }
' "$summary"

if [ "$status" -ne 0 ]; then
  cat >&2 <<'MSG'

classify: the hand classification and the tool disagree.

Either a rule changed what it reports, or a corpus pin moved, and
corpus/classification.tsv was not updated to match. Re-read the findings that
changed and add or remove rows, then re-run. A precision figure computed over a
classification that does not cover the findings is not a measurement.
MSG
  exit 1
fi

$check && echo && echo "classify: classification covers every reported finding"
exit 0
