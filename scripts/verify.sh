#!/usr/bin/env bash
# trunkq runs this for every land: vet, tests (parity with the goldens included), and a build through the
# post-build gate. Contract: the last stdout line is `VERIFY {json}` with verdict pass or fail.
set -uo pipefail
cd "$(dirname "$0")/.."
step() {
  local name="$1"; shift
  if ! "$@"; then
    echo "VERIFY {\"verdict\":\"fail\",\"failed\":\"$name\"}"
    exit 1
  fi
}
out="$(mktemp -d)"
trap 'rm -rf "$out"' EXIT
step vet go vet ./...
step test go test ./...
step build go run ./cmd/sitegen --out "$out"
if [[ -n "${PIGGY_TOKENS_UPSTREAM:-}" ]]; then
  step token-parity go run ./cmd/sitegen tokens --check "$PIGGY_TOKENS_UPSTREAM"
else
  echo "verify: SKIPPED token parity (PIGGY_TOKENS_UPSTREAM unset on this host)" >&2
fi
echo 'VERIFY {"verdict":"pass","gates":3}'
