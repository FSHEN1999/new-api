#!/usr/bin/env bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
tag=${1:?Provide an official version tag}
[[ "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+([.-][A-Za-z0-9]+)*$ ]] || exit 2
[[ "$(git branch --show-current)" == fshen && -z "$(git status --porcelain)" ]] || {
  echo "Switch to a clean fshen branch first." >&2
  exit 1
}
git fetch --no-tags https://github.com/QuantumNous/new-api.git "refs/tags/$tag"
target=$(git rev-parse 'FETCH_HEAD^{commit}')
if git merge-base --is-ancestor "$target" HEAD; then
  echo "Already included: $tag"
  exit 0
fi
git merge --no-ff --no-commit "$target" || {
  echo "Resolve conflicts and update FSHEN_BASE manually, or run git merge --abort." >&2
  exit 1
}
echo "$tag" > FSHEN_BASE
git add FSHEN_BASE
echo "Review git diff --cached, test, commit and push fshen."
