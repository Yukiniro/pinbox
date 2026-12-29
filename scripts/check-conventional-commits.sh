#!/usr/bin/env bash
# Validate a PR title and every commit subject on the PR against Conventional Commits.
# Reuses .githooks/commit-msg so local hooks and CI share one rule.

set -euo pipefail

hook="$(cd "$(dirname "$0")/.." && pwd)/.githooks/commit-msg"
base_ref="${BASE_REF:-origin/main}"
pr_title="${PR_TITLE:-}"

if [[ ! -x "$hook" ]]; then
  echo "commit-msg hook is missing or not executable: $hook" >&2
  exit 1
fi

if [[ -z "$pr_title" ]]; then
  echo "PR_TITLE is empty; cannot validate the pull request title." >&2
  exit 1
fi

tmpdir="$(mktemp -d)"
trap 'rm -rf "$tmpdir"' EXIT

printf '%s\n' "$pr_title" > "$tmpdir/pr-title"
if ! "$hook" "$tmpdir/pr-title"; then
  echo >&2
  echo "PR title is invalid. Rename the pull request to Conventional Commits, for example:" >&2
  echo "  chore: initialize repository infrastructure and release workflow" >&2
  exit 1
fi
echo "PR title OK: $pr_title"

if ! git rev-parse --verify "$base_ref" >/dev/null 2>&1; then
  echo "Cannot find base ref '$base_ref'." >&2
  echo "Fetch the base branch first, for example: git fetch origin main" >&2
  exit 1
fi

failed=0
while IFS= read -r subject; do
  [[ -z "$subject" ]] && continue
  printf '%s\n' "$subject" > "$tmpdir/commit"
  if ! "$hook" "$tmpdir/commit"; then
    echo "Invalid commit subject: $subject" >&2
    failed=1
  else
    echo "Commit OK: $subject"
  fi
done < <(git log --format=%s "$base_ref"..HEAD)

if [[ "$failed" -ne 0 ]]; then
  echo >&2
  echo "One or more commits do not follow Conventional Commits." >&2
  echo "Rewrite the commit messages, then force-push the branch." >&2
  exit 1
fi
