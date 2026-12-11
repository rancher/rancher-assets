#!/usr/bin/env bash
# Tests of the branches that a tag is pushed to (VERSION_BRANCH_MAP of common.sh): no network, no clone. Run it from anywhere:
#   .github/workflows/push-to-rancher/tests/branch_map_test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
COMMON="$HERE/../common.sh"
failures=0

check() { # check <name> <expected> <actual>
  if [ "$2" = "$3" ]; then
    echo "ok   - $1"
  else
    echo "FAIL - $1"
    echo "       expected: $2"
    echo "       actual:   $3"
    failures=$((failures + 1))
  fi
}

# branches <tag> -> sets $OUT (the branches) and $EXIT. A subshell, because the function exits on an error.
branches() {
  EXIT=0
  OUT=$(
    export RANCHER_BRANCHES_OVERRIDE="${OVERRIDE:-}"
    # shellcheck source=../common.sh
    source "$COMMON"
    filter_branches_for_tag "$1" 2>/dev/null
  ) || EXIT=$?
}

# 1. each line goes to its own Rancher branch: the 2.17 line is main, and 2.16 is not pushed to main any more
branches v2.17-20261211T1200Z-dev
check "2.17 dev image: only main" "main" "$OUT"
check "2.17 dev image: exit 0" 0 "$EXIT"

branches v2.16-20261211T1200Z-dev
check "2.16 dev image: only release/v2.16" "release/v2.16" "$OUT"
check "2.16 dev image: exit 0" 0 "$EXIT"

branches v2.16-20261211T1200Z
check "2.16 prod image: only release/v2.16" "release/v2.16" "$OUT"

# 2. a line that is not in the map is an error, and it says so
branches v2.18-20261211T1200Z-dev
check "a minor that is not in the map: exit 1" 1 "$EXIT"
check "a minor that is not in the map: nothing is printed to stdout" "" "$OUT"

branches not-a-tag
check "a tag without a minor: exit 1" 1 "$EXIT"

# 3. the override replaces the map
OVERRIDE="release/v2.16,main"; branches v2.16-20261211T1200Z-dev
check "override: comma separated list becomes space separated" "release/v2.16 main" "$OUT"
OVERRIDE=""

if [ "$failures" -ne 0 ]; then
  echo "$failures check(s) failed"
  exit 1
fi
echo "all checks passed"
