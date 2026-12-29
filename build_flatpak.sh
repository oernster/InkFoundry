#!/usr/bin/env bash
# Builds InkFoundry for Linux as a Flatpak. Run it on Linux from anywhere:
#
#   ./build_flatpak.sh
#
# Output: InkFoundry.flatpak, in the folder of this script. It also installs InkFoundry for you.
#
# It installs the Flatpak tools when they are missing, fetches the GNOME runtime with the Go and
# Node.js extensions of its SDK, writes the desktop file, the description and the manifest, then
# builds the page and the program inside the sandbox. The first run fetches more than a gigabyte.
# The tests are the business of build.ps1, which runs on Windows for the same commit.
#
# The GNOME runtime is needed because Wails draws through webkit2gtk-4.1, which the freedesktop
# runtime does not have; hence the webkit2_41 tag.
#
# ./cleanup_flatpak.sh takes everything of this away again.
set -euo pipefail
cd "$(dirname "$0")"

NAME="InkFoundry"
# The same name as the instance in main.go: the desktop finds the window's icon by it.
APP_ID="dev.paperdev.inkfoundry"
# What Wails calls the one InkFoundry that may be open, made from that name.
INSTANCE_BUS="org.wails_app_${APP_ID//./_}.SingleInstance"
SUMMARY="Your gateway to the PaperDev ecosystem"
HOMEPAGE="https://ernster.dev/InkFoundry/"
RUNTIME="org.gnome.Platform"
SDK="org.gnome.Sdk"
RUNTIME_VERSION="50"
SDK_EXT_VERSION="25.08" # the freedesktop base of GNOME 50; extensions pair with it
GOLANG_EXT="org.freedesktop.Sdk.Extension.golang"
NODE_EXT="org.freedesktop.Sdk.Extension.node22"
FLATHUB="https://dl.flathub.org/repo/flathub.flatpakrepo"
BUILD_DIR=".flatpak-build"
REPO_DIR=".flatpak-repo"
PACKAGING_DIR="packaging"
BUNDLE="${NAME}.flatpak"
MANIFEST="${APP_ID}.yml"
ICONS="assets/linux"
SHARED="reMarkablePro-common"

section() { printf '\n\033[1m== %s ==\033[0m\n' "$1"; }
fail() { echo "error: $1" >&2; exit 1; }

# require installs a missing tool with the package manager of this Linux.
require() {
    command -v "$1" > /dev/null 2>&1 && return
    section "Installing $1"
    if command -v apt-get > /dev/null 2>&1; then sudo apt-get install -y "$1"
    elif command -v dnf > /dev/null 2>&1; then sudo dnf install -y "$1"
    elif command -v pacman > /dev/null 2>&1; then sudo pacman -S --noconfirm "$1"
    elif command -v zypper > /dev/null 2>&1; then sudo zypper install -y "$1"
    else fail "$1 is missing. Install it with your package manager, then run this again."
    fi
}

section "Checking this computer"
[ "$(uname -s)" = "Linux" ] || fail "this script must run on Linux"
VERSION="$(tr -d '[:space:]' < VERSION)"
[[ "${VERSION}" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || fail "VERSION holds '${VERSION}', not major.minor.patch"
RELEASE_DATE="$(date +%F)"
command -v git > /dev/null 2>&1 || require git
require flatpak
require flatpak-builder
# The shared module is fetched beside this repository when it is missing.
bash ./common.sh > /dev/null

section "Fetching the runtime and the SDK"
flatpak remote-add --if-not-exists --user flathub "${FLATHUB}"
flatpak install --user --noninteractive flathub \
    "${RUNTIME}//${RUNTIME_VERSION}" \
    "${SDK}//${RUNTIME_VERSION}" \
    "${GOLANG_EXT}//${SDK_EXT_VERSION}" \
    "${NODE_EXT}//${SDK_EXT_VERSION}"

section "Writing the packaging files"
mkdir -p "${PACKAGING_DIR}"

cat > "${PACKAGING_DIR}/${APP_ID}.desktop" << DESKTOP
[Desktop Entry]
Name=${NAME}
Comment=${SUMMARY}
Exec=${NAME}
Icon=${APP_ID}
Terminal=false
Type=Application
Categories=Utility;
StartupWMClass=${APP_ID}
DESKTOP

cat > "${PACKAGING_DIR}/${APP_ID}.metainfo.xml" << METAINFO
<?xml version="1.0" encoding="UTF-8"?>
<component type="desktop-application">
  <id>${APP_ID}</id>
  <name>${NAME}</name>
  <summary>${SUMMARY}</summary>
  <metadata_license>CC0-1.0</metadata_license>
  <project_license>GPL-3.0-only</project_license>
  <description>
    <p>
      Puts the PaperDev apps on a reMarkable Paper Pro. It guides you through the first
      connection, prepares the tablet, installs the apps you tick and updates them over Wi-Fi.
      Not made or endorsed by reMarkable.
    </p>
  </description>
  <launchable type="desktop-id">${APP_ID}.desktop</launchable>
  <url type="homepage">${HOMEPAGE}</url>
  <content_rating type="oars-1.1"/>
  <releases>
    <release version="${VERSION}" date="${RELEASE_DATE}"/>
  </releases>
</component>
METAINFO

ICON_COMMANDS=""
for icon in "${ICONS}"/*.png; do
    [ -f "${icon}" ] || fail "${ICONS} holds no icons"
    size="$(basename "${icon}" .png)"
    ICON_COMMANDS="${ICON_COMMANDS}      - install -Dm644 ${NAME}/${icon} /app/share/icons/hicolor/${size}x${size}/apps/${APP_ID}.png
"
done

# Both repositories go into the sandbox side by side, as go.mod expects them.
#
# What it may do outside the sandbox: show a window, reach the network (the tablet, the list of
# apps and their files), use the keyring that protects its key and hold the name that keeps a
# second InkFoundry from opening. It sees none of the user's files.
#
# This text is unquoted, so the shell reads it: never a backtick or a dollar sign in its comments.
cat > "${MANIFEST}" << MANIFEST_END
app-id: ${APP_ID}
runtime: ${RUNTIME}
runtime-version: '${RUNTIME_VERSION}'
sdk: ${SDK}
sdk-extensions:
  - ${GOLANG_EXT}
  - ${NODE_EXT}
command: ${NAME}
finish-args:
  - --share=ipc
  - --socket=fallback-x11
  - --socket=wayland
  - --device=dri
  - --share=network
  - --talk-name=org.freedesktop.secrets
  - --own-name=${INSTANCE_BUS}
build-options:
  append-path: /usr/lib/sdk/golang/bin:/usr/lib/sdk/node22/bin
  build-args:
    - --share=network
  env:
    GOPATH: /run/build/${NAME}/gopath
    GOCACHE: /run/build/${NAME}/gocache
    # The extension's Go fetches the one go.mod names when it is older.
    GOTOOLCHAIN: auto
    GOFLAGS: -buildvcs=false
    npm_config_cache: /run/build/${NAME}/npm-cache
modules:
  - name: ${NAME}
    buildsystem: simple
    build-commands:
      # The same two npm commands as wails.json, which the other systems build by.
      - cd ${NAME}/frontend && npm install --no-audit --no-fund && npm run build
      - cd ${NAME} && go build -trimpath -tags desktop,production,webkit2_41 -ldflags "-s -w -X main.version=${VERSION}" -o ../${NAME}.bin .
      - install -Dm755 ${NAME}.bin /app/bin/${NAME}
      # Go leaves its fetched modules read-only, which would stop the clearing up.
      - chmod -R u+w gopath gocache
      - install -Dm644 ${NAME}/${PACKAGING_DIR}/${APP_ID}.desktop /app/share/applications/${APP_ID}.desktop
      - install -Dm644 ${NAME}/${PACKAGING_DIR}/${APP_ID}.metainfo.xml /app/share/metainfo/${APP_ID}.metainfo.xml
${ICON_COMMANDS}    sources:
      - type: dir
        path: .
        dest: ${NAME}
        skip:
          - .git
          - ${BUILD_DIR}
          - ${REPO_DIR}
          - .flatpak-builder
          - ${BUNDLE}
          - build
          - frontend/node_modules
          - frontend/dist
      - type: dir
        path: ../${SHARED}
        dest: ${SHARED}
        skip:
          - .git
MANIFEST_END

section "Building ${NAME} ${VERSION}"
flatpak-builder --user --install --force-clean \
    --install-deps-from=flathub \
    --repo="${REPO_DIR}" \
    "${BUILD_DIR}" "${MANIFEST}"

section "Making the bundle"
flatpak build-bundle --runtime-repo="${FLATHUB}" "${REPO_DIR}" "${BUNDLE}" "${APP_ID}"

section "Done"
echo "${BUNDLE}, ${NAME} ${VERSION}"
echo "It is installed for you as well: flatpak run ${APP_ID}"
