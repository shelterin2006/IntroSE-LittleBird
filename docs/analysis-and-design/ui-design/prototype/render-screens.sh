#!/usr/bin/env bash
# Re-export every prototype screen to ../images:
#   index.html     -> mockup-*.png and wireframe-*.png
#   rpg/index.html -> rpg-mockup-*.png
#   rpg/design-system.html -> design-system-*.png
#   rpg/story.html -> story-*.png
# Usage: bash render-screens.sh [path-to-chrome]
set -euo pipefail

cd "$(dirname "$0")"
CHROME="${1:-${CHROME:-/c/Program Files/Google/Chrome/Application/chrome.exe}}"
ROOT="$(pwd -W 2>/dev/null || pwd)"
OUT="$(cd ../images && (pwd -W 2>/dev/null || pwd))"

shoot() { # $1 = page, $2 = output file, $3 = query string
  local page="$ROOT/$1"
  "$CHROME" --headless=new --disable-gpu --hide-scrollbars --window-size=1280,800 \
    --virtual-time-budget=5000 --screenshot="$OUT/$2" "file:///${page// /%20}?$3" >/dev/null 2>&1
}

BASE_SCREENS=(landing auth onboarding placement world-map scene result mock-test progress)
for i in "${!BASE_SCREENS[@]}"; do
  n=$(printf "%02d" $((i + 1))); s="${BASE_SCREENS[$i]}"
  shoot index.html "mockup-$n-$s.png" "screen=$s"
  shoot index.html "wireframe-$n-$s.png" "screen=$s&mode=wire"
  echo "rendered $n $s"
done

RPG_SCREENS=(world-map scene result)
for i in "${!RPG_SCREENS[@]}"; do
  n=$(printf "%02d" $((i + 1))); s="${RPG_SCREENS[$i]}"
  shoot rpg/index.html "rpg-mockup-$n-$s.png" "screen=$s"
  echo "rendered rpg $n $s"
done

DS_SHEETS=(tokens components)
for i in "${!DS_SHEETS[@]}"; do
  n=$(printf "%02d" $((i + 1))); s="${DS_SHEETS[$i]}"
  shoot rpg/design-system.html "design-system-$n-$s.png" "screen=$s"
  echo "rendered design system $n $s"
done

STORY_SCREENS=(landing onboarding placement world-map zone scene result tower hero words birdie)
for i in "${!STORY_SCREENS[@]}"; do
  n=$(printf "%02d" $((i + 1))); s="${STORY_SCREENS[$i]}"
  shoot rpg/story.html "story-$n-$s.png" "screen=$s"
  echo "rendered story $n $s"
done
