#!/usr/bin/env bash
# Uninstalls the InkFoundry that build_flatpak.sh installed and deletes what it made here:
#
#   ./cleanup_flatpak.sh
#
# It leaves alone what the other builds made (build/, InkFoundry.dmg), the runtime and the SDK,
# which other Flatpaks may use, as well as what InkFoundry knows: its key and the tablets it has
# met are in ~/.var/app/dev.paperdev.inkfoundry.
set -euo pipefail
cd "$(dirname "$0")"

NAME="InkFoundry"
APP_ID="dev.paperdev.inkfoundry"

section() { printf '\n\033[1m== %s ==\033[0m\n' "$1"; }

section "Uninstalling ${NAME}"
if command -v flatpak > /dev/null 2>&1 && flatpak info --user "${APP_ID}" > /dev/null 2>&1; then
    flatpak uninstall --user -y "${APP_ID}"
else
    echo "It is not installed."
fi

section "Deleting what the build made"
rm -f "${NAME}.flatpak" "${APP_ID}.yml"
rm -rf .flatpak-build .flatpak-repo .flatpak-builder packaging

section "Done"
