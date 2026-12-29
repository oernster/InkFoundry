#!/usr/bin/env bash
# Builds InkFoundry for macOS as a disk image: a window with InkFoundry beside the Applications
# folder, to drag it across. For Apple Silicon; run it on such a Mac from anywhere:
#
#   ./builddmg.sh
#
# Output: InkFoundry.dmg, in the folder of this script
#
# It builds the page and the app, signs the app, has Apple check it (notarization), makes the
# image, then signs the image and has it checked too. The tests are the business of build.ps1,
# which runs on Windows for the same commit.
#
# Notarization is not optional for a release: macOS refuses a downloaded app that Apple has not
# checked, however well it is signed. Its credential is kept once in the keychain, under the name
# InkFoundry; notarytool asks for what it needs:
#
#   xcrun notarytool store-credentials InkFoundry
#
# Environment, all optional:
#   DEVELOPER_ID_APPLICATION   the signing identity; else the one in the keychain
#   APPLE_KEYCHAIN_PROFILE     the name of the kept credential; else InkFoundry
#   ALLOW_UNNOTARIZED=1        for a trial on this Mac: no check by Apple. Without a signing
#                              identity it also signs for this Mac alone. Never release the result.
set -euo pipefail
cd "$(dirname "$0")"

NAME="InkFoundry"
BUNDLE_ID="dev.paperdev.inkfoundry"
PLATFORM="darwin/arm64"
MINIMUM_MACOS="12.0" # the oldest that the Go in go.mod supports
NETWORK_REASON="InkFoundry connects to your reMarkable over its cable or your Wi-Fi."
APP="build/bin/${NAME}.app"
DMG="${NAME}.dmg"
VOLUME_ICON="${APP}/Contents/Resources/iconfile.icns"
PROFILE="${APPLE_KEYCHAIN_PROFILE:-${NAME}}"
THIS_MAC_ALONE="-" # codesign's name for a signature without an identity

NOTARIZING=1
if [ "${ALLOW_UNNOTARIZED:-}" = "1" ]; then NOTARIZING=0; fi

SCRATCH="$(mktemp -d)"
trap 'rm -rf "${SCRATCH}"' EXIT

section() { printf '\n\033[1m== %s ==\033[0m\n' "$1"; }
fail() { echo "error: $1" >&2; exit 1; }

# require installs a missing tool with Homebrew.
require() {
    command -v "$1" > /dev/null 2>&1 && return
    command -v brew > /dev/null 2>&1 || fail "$1 is missing. Install Homebrew from https://brew.sh, then run this again."
    section "Installing $1"
    brew install "$2"
}

# identities lists the Developer ID identities of the keychain by name.
identities() {
    security find-identity -v -p codesigning | sed -n 's/.*"\(Developer ID Application: .*\)"$/\1/p' | sort -u
}

# notarize sends a file to Apple and waits. A refusal ends the build.
notarize() { xcrun notarytool submit "$1" --keychain-profile "${PROFILE}" --wait; }

# plist sets a value of the app's Info.plist, which may not have it yet.
plist() {
    /usr/libexec/PlistBuddy -c "Set :$1 $2" "${APP}/Contents/Info.plist" 2> /dev/null \
        || /usr/libexec/PlistBuddy -c "Add :$1 string $2" "${APP}/Contents/Info.plist"
}

# stamp_icon gives the image itself InkFoundry's icon in Finder; create-dmg gives it only to the
# opened volume. It is decoration, so without Apple's tools for it the build goes on.
stamp_icon() {
    local tool
    for tool in sips DeRez Rez SetFile; do
        command -v "${tool}" > /dev/null 2>&1 || { echo "warning: ${tool} is missing, so the image keeps the plain icon" >&2; return 0; }
    done
    cp "${VOLUME_ICON}" "${SCRATCH}/icon.icns"
    sips -i "${SCRATCH}/icon.icns" > /dev/null
    DeRez -only icns "${SCRATCH}/icon.icns" > "${SCRATCH}/icon.rsrc"
    Rez -append "${SCRATCH}/icon.rsrc" -o "${DMG}"
    SetFile -a C "${DMG}"
}

section "Checking this Mac"
[ "$(uname -s)" = "Darwin" ] || fail "this script must run on macOS"
[ "$(uname -m)" = "arm64" ] || fail "this script builds for Apple Silicon and must run on it"
VERSION="$(tr -d '[:space:]' < VERSION)"
[[ "${VERSION}" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || fail "VERSION holds '${VERSION}', not major.minor.patch"
command -v go > /dev/null 2>&1 || fail "Go is missing. Get it from https://go.dev/dl/"
require npm node
require create-dmg create-dmg

# Everything that can be missing is looked for now rather than after a long build.
IDENTITY="${DEVELOPER_ID_APPLICATION:-}"
if [ -z "${IDENTITY}" ]; then
    FOUND="$(identities)"
    case "$(printf '%s' "${FOUND}" | grep -c .)" in
        0)
            [ "${NOTARIZING}" -eq 0 ] || fail "the keychain holds no Developer ID Application identity to sign with"
            IDENTITY="${THIS_MAC_ALONE}"
            ;;
        1) IDENTITY="${FOUND}" ;;
        *) fail "the keychain holds several identities; name one in DEVELOPER_ID_APPLICATION:
${FOUND}" ;;
    esac
fi
if [ "${NOTARIZING}" -eq 1 ]; then
    xcrun notarytool history --keychain-profile "${PROFILE}" > /dev/null \
        || fail "Apple did not accept the credential '${PROFILE}'. Keep one with: xcrun notarytool store-credentials ${PROFILE}"
else
    echo "warning: for a trial on this Mac only, do not release the result" >&2
fi
echo "Signing as: ${IDENTITY}"

section "Building ${NAME} ${VERSION} for ${PLATFORM}"
bash ./common.sh > /dev/null
# Wails makes the app's icon from this file and would put its own there if it were missing.
mkdir -p build
cp assets/app-icon.png build/appicon.png
# The Wails tool runs at the version of the library in go.mod, whatever is installed.
WAILS="$(go list -m -f '{{.Version}}' github.com/wailsapp/wails/v2)"
# Nothing uses the bindings Wails writes (-skipbindings); go.mod stays as committed (-m, -nosyncgomod).
go run "github.com/wailsapp/wails/v2/cmd/wails@${WAILS}" build -clean -platform "${PLATFORM}" \
    -m -nosyncgomod -skipbindings -trimpath -ldflags "-s -w -X main.version=${VERSION}"
[ -d "${APP}" ] || fail "${APP} was not made"

section "Describing the app to macOS"
plist CFBundleIdentifier "${BUNDLE_ID}"
plist CFBundleShortVersionString "${VERSION}"
plist CFBundleVersion "${VERSION}"
plist LSMinimumSystemVersion "${MINIMUM_MACOS}"
# macOS asks the user before an app may reach the local network and shows this reason.
plist NSLocalNetworkUsageDescription "${NETWORK_REASON}"

section "Signing the app"
codesign --force --deep --options runtime --sign "${IDENTITY}" "${APP}"
codesign --verify --deep --strict "${APP}"

# The app is checked before it goes into the image: it then carries Apple's answer with it and
# opens on a Mac that is offline.
if [ "${NOTARIZING}" -eq 1 ]; then
    section "Having Apple check the app (this can take minutes)"
    ditto -c -k --keepParent "${APP}" "${SCRATCH}/${NAME}.zip"
    notarize "${SCRATCH}/${NAME}.zip"
    xcrun stapler staple "${APP}"
fi

section "Making the disk image"
rm -f "${DMG}"
mkdir "${SCRATCH}/stage"
# ditto keeps the links and the metadata that the signature covers.
ditto "${APP}" "${SCRATCH}/stage/${NAME}.app"
STATUS=0
create-dmg --volname "${NAME}" --volicon "${VOLUME_ICON}" --window-size 540 380 --icon-size 128 \
    --icon "${NAME}.app" 140 190 --app-drop-link 400 190 "${DMG}" "${SCRATCH}/stage" || STATUS=$?
# With 2 it made the image and could not arrange its window, as happens with nobody signed in.
[ "${STATUS}" -eq 0 ] || [ "${STATUS}" -eq 2 ] || fail "create-dmg ended with ${STATUS}"
[ -f "${DMG}" ] || fail "${DMG} was not made"

# The icon is written into the image, so this comes before the signature.
stamp_icon

section "Signing the disk image"
codesign --force --sign "${IDENTITY}" "${DMG}"
codesign --verify "${DMG}"
if [ "${NOTARIZING}" -eq 1 ]; then
    section "Having Apple check the disk image (this can take minutes)"
    notarize "${DMG}"
    xcrun stapler staple "${DMG}"
    # What a downloader's Mac will ask: is the answer attached and does macOS accept it?
    xcrun stapler validate "${DMG}"
    spctl --assess --type open --context context:primary-signature -vv "${DMG}"
fi

section "Done"
echo "${DMG}, ${NAME} ${VERSION}"
[ "${NOTARIZING}" -eq 1 ] || echo "For a trial on this Mac only: Apple has not checked it."
