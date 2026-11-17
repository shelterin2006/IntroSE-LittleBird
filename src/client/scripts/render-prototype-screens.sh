#!/usr/bin/env bash
# Re-export the 11 screens of public/prototype/story.html to docs/analysis-and-design/ui-design/images:
#   story-NN-<screen>.png      colour mockup
#   wireframe-NN-<screen>.png  grayscale wireframe (?mode=wire)
# Usage: bash src/client/scripts/render-prototype-screens.sh [path-to-chrome]
set -euo pipefail

cd "$(dirname "$0")"
CHROME="${1:-${CHROME:-/c/Program Files/Google/Chrome/Application/chrome.exe}}"
ROOT="$(cd ../public/prototype && (pwd -W 2>/dev/null || pwd))"
OUT="$(cd ../../../docs/analysis-and-design/ui-design/images && (pwd -W 2>/dev/null || pwd))"

shoot() { # $1 = page, $2 = output file, $3 = query string
  local page="$ROOT/$1"
  "$CHROME" --headless=new --disable-gpu --hide-scrollbars --window-size=1280,800 \
    --virtual-time-budget=5000 --screenshot="$OUT/$2" "file:///${page// /%20}?$3" >/dev/null 2>&1
}

STORY_SCREENS=(landing onboarding placement world-map zone scene result tower hero words birdie)
for i in "${!STORY_SCREENS[@]}"; do
  n=$(printf "%02d" $((i + 1))); s="${STORY_SCREENS[$i]}"
  shoot story.html "story-$n-$s.png" "screen=$s"
  shoot story.html "wireframe-$n-$s.png" "screen=$s&mode=wire"
  echo "rendered $n $s"
done
