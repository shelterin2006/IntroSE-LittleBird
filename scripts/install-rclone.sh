#!/usr/bin/env bash
set -euo pipefail

# Keep the version shell-local. RCLONE_VERSION configures rclone's --version flag.
# Ubuntu's packaged rclone 1.60.1 sends versioned HEAD requests after uploads.
archive_version=v1.76.0
archive_sha256=b00f00b3266c3764413afe599d3ec316f6f43b3e0ea8a0bc1d186d2133e46df7
asset="rclone-${archive_version}-linux-amd64"
install_dir="$(mktemp -d "${RUNNER_TEMP:?Missing RUNNER_TEMP}/rclone.XXXXXX")"
archive="$install_dir/$asset.zip"

download_archive() {
  curl --disable --fail --silent --show-error --location \
    --retry 3 --retry-all-errors --retry-max-time 90 --remove-on-error \
    --proto '=https' --proto-redir '=https' --connect-timeout 15 --max-time 90 \
    --output "$archive" "$1"
}

if ! download_archive "https://downloads.rclone.org/$archive_version/$asset.zip"; then
  printf '%s\n' 'rclone download failed; trying the official GitHub release.' >&2
  download_archive "https://github.com/rclone/rclone/releases/download/$archive_version/$asset.zip"
fi
printf '%s  %s\n' "$archive_sha256" "$archive" | sha256sum --check --strict
unzip -p "$archive" "$asset/rclone" > "$install_dir/rclone"
chmod 0755 "$install_dir/rclone"
"$install_dir/rclone" version
printf '%s\n' "$install_dir" >> "${GITHUB_PATH:?Missing GITHUB_PATH}"
