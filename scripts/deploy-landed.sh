#!/usr/bin/env bash
# deploy-landed.sh <before> <sha>: runs after a commit lands on hee-haw. Builds that exact commit with the Go
# generator, deploys it with wk deploy, and fails unless the live site serves it. No Node anywhere.
#
# Deploys only when <sha> is GitHub's hee-haw tip right now; an overtaken land is skipped
# (the newer land deploys itself). wk deploy reads Cloudflare credentials from the environment or `bf`.
set -euo pipefail
export PATH="$HOME/.local/bin:$PATH"
for tool in git go wk curl; do
  command -v "$tool" >/dev/null || { echo "deploy-landed: $tool is not on PATH ($PATH)" >&2; exit 1; }
done

before="${1:?usage: deploy-landed.sh <before> <sha>}"
sha="${2:?usage: deploy-landed.sh <before> <sha>}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
REPO="https://github.com/unlicensedthought/unlicensed-thought"
LIVE="https://unlicensedthought.com"

full="$(git -C "$ROOT" rev-parse --verify -q "$sha^{commit}")" \
  || { echo "deploy-landed: $sha is not a commit in this checkout" >&2; exit 1; }
[ "$(git -C "$ROOT" rev-parse HEAD)" = "$full" ] \
  || { echo "deploy-landed: checkout is not at $sha" >&2; exit 1; }
tip="$(git -C "$ROOT" ls-remote "$REPO" refs/heads/hee-haw | cut -f1)"
[ "$tip" = "$full" ] \
  || { echo "deploy-landed: $full is not trunk's tip on GitHub (tip is ${tip:-unreadable}); not deploying" >&2; exit 1; }
[ -z "$(git -C "$ROOT" status --porcelain --untracked-files=all)" ] \
  || { echo "deploy-landed: checkout has uncommitted or untracked files; only committed content ships" >&2; exit 1; }
echo "deploy-landed: deploying $full (trunk was $before)"

cd "$ROOT"
# The build runs with no Cloudflare credentials in its environment; only wk deploy sees them.
env -u CLOUDFLARE_API_TOKEN -u CLOUDFLARE_ACCOUNT_ID -u CF_WORKERS_TOKEN go run ./cmd/sitegen --out build --commit "$full"
[ "$(cat build/build.txt)" = "$full" ] \
  || { echo "deploy-landed: build/build.txt does not name $full" >&2; exit 1; }

# The build takes a moment; a newer land may have reached trunk meanwhile. It deploys itself.
tip="$(git -C "$ROOT" ls-remote "$REPO" refs/heads/hee-haw | cut -f1)"
[ "$tip" = "$full" ] \
  || { echo "deploy-landed: trunk moved to ${tip:-unreadable} during the build; not deploying $full" >&2; exit 1; }
# wk deploy refuses a dirty tree, so build/ must stay ignored. It checks /health build_commit and rolls back on a miss.
wk deploy --tag "$full" --health-url "$LIVE/health" .

got=""
for _ in $(seq 1 30); do
  code="$(curl -sS -o /dev/null -w '%{http_code}' -m 10 "$LIVE/" || true)"
  got="$(curl -fsS -m 10 -H 'Cache-Control: no-cache' "$LIVE/build.txt" 2>/dev/null || true)"
  if [ "$code" = "200" ] && [ "$got" = "$full" ]; then
    echo "deploy-landed: live / is 200 and build.txt is $got"
    exit 0
  fi
  sleep 5
done
echo "deploy-landed: live / is '${code:-none}', build.txt is '${got:-unreadable}', expected $full" >&2
exit 1
