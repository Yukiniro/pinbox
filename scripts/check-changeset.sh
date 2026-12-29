#!/usr/bin/env bash
# Fail a pull request that does not add or update a changeset.
# Empty changesets are allowed. Version Packages PRs are exempt.

set -euo pipefail

base_ref="${BASE_REF:-origin/main}"
pr_title="${PR_TITLE:-}"
head_ref="${HEAD_REF:-}"

is_version_pr=0
if [[ "$pr_title" == "Version Packages" || "$pr_title" == "chore: version packages" ]]; then
  is_version_pr=1
fi
if [[ "$head_ref" == changeset-release/* ]]; then
  is_version_pr=1
fi

if [[ "$is_version_pr" -eq 1 ]]; then
  echo "Version Packages PR: skip changeset check."
  exit 0
fi

if ! git rev-parse --verify "$base_ref" >/dev/null 2>&1; then
  echo "Cannot find base ref '$base_ref'." >&2
  echo "Fetch the base branch first, for example: git fetch origin main" >&2
  exit 1
fi

mapfile -t files < <(
  git diff --name-only --diff-filter=ACMR "$base_ref"...HEAD -- '.changeset/*.md' \
    | grep -v '^\.changeset/README\.md$' || true
)

if [[ ${#files[@]} -eq 0 ]]; then
  cat >&2 <<'EOF'
This pull request is missing a changeset.

Every PR must include a file under .changeset/ (empty changesets are allowed for infra-only work).

Add one:
  npx changeset
  # or, if this change should not bump the version:
  npx changeset --empty

Then commit the new .changeset/*.md file.
EOF
  exit 1
fi

echo "Found changeset file(s):"
printf '  %s\n' "${files[@]}"
