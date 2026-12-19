#!/usr/bin/env bash
set -euo pipefail
repo=yoskeoka/reversi-ai-arena
viewer=654b81ef39f3d540c2eb955a72cb241526ab66dc
tmp=$(mktemp -d)
case "$1" in
capture)
  git diff --quiet HEAD || { echo 'Commit generator changes first' >&2; exit 1; }
  release=https://github.com/$repo/releases/download/v1.1.0
  game=5e558d38353daf762a61acc674e92242e40fb03f148ba3d9d24dd749f00fdb08
  ai=90f04c979060821ad6fe118c3b7adf4af870cd3efabe262f7d6afe6a70f954ad
  mkdir "$tmp/public"
  gh release download v1.1.0 -R "$repo" -D "$tmp" -p SHA256SUMS -p '*.arena.zip'
  verify() {
    local name="reversi-$1-v1.1.0.arena.zip"
    grep -Fx "$2  $name" "$tmp/SHA256SUMS" | (cd "$tmp" && sha256sum -c -)
    mv "$tmp/$name" "$tmp/$3.zip"
  }
  verify game "$game" game
  verify rust-reference-ai "$ai" ai
  commit=$(git rev-parse HEAD)
  CAPTURE_DIR="$tmp" go test -tags reversicapture ./internal/platform/service -run '^TestCaptureReversi$' -count=1
  cd "$tmp/public"
  jq --arg source "$release" --arg game "$game" --arg ai "$ai" --arg platform "$commit" --arg viewer "$viewer" \
    --argjson hashes "$(sha256sum -- *.json | jq -Rn '[inputs|split("  ")|{key:.[1],value:.[0]}]|from_entries')" \
    '{source:$source,release:"v1.1.0",game_zip_sha256:$game,rust_reference_ai_zip_sha256:$ai,
      seats:.participants,seed:"",ruleset:.game.ruleset_version,platform_commit:$platform,
      viewer_commit:$viewer,command:"make capture-reversi-fixture",match_id,selected_run_id,sha256:$hashes}' detail.json > manifest.json
  echo "$PWD"
  ;;
viewer)
  trap 'rm -rf "$tmp"' EXIT
  export FIXTURE_DIR="${FIXTURE_DIR:-$PWD/fixtures/public/reversi/v1}"
  viewer=$(jq -er '.viewer_commit | strings | select(test("^[0-9a-f]{40}$"))' "$FIXTURE_DIR/manifest.json")
  git -C "$tmp" init -q
  git -C "$tmp" fetch --depth=1 "https://github.com/$repo.git" "$viewer"
  git -C "$tmp" checkout -q --detach "$viewer"
  cp tools/dev/reversi-viewer.test.ts "$tmp/visualizer/src/"
  cd "$tmp/visualizer"
  npm ci
  ./node_modules/.bin/vitest run src/reversi-viewer.test.ts
  ;;
*) exit 2 ;;
esac
