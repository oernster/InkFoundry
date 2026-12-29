# Development

How to build InkFoundry from source, make the apps' packages, publish the list of
apps and cut a release. Every command is PowerShell, run from the repository root; only the macOS
build runs on a Mac and the Linux one on Linux.

## Tools

| Tool | Needed for | Get it |
|---|---|---|
| Go, at the version `go.mod` names or later | everything | [go.dev/dl](https://go.dev/dl/) |
| Node.js with npm | the page | [nodejs.org](https://nodejs.org/) |
| Wails CLI v2 | the program | `go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.2` |
| WebView2 runtime | running it | ships with Windows 11 |
| Git for Windows | the tablet tests, which use its shell | [git-scm.com](https://git-scm.com/) |
| `reMarkablePro-common` in the folder beside this one | everything: the place lookup is its code | `test.ps1` fetches it when it is missing; pull it yourself after that |
| Python 3 with Pillow | making the icon again only | [python.org](https://www.python.org/downloads/) |

staticcheck is not installed: `test.ps1` runs it through `go run`. It also runs
`npm install` the first time, so a first build needs the internet. The code imports no C,
so no C compiler is needed.

## Building

```powershell
./build.ps1
```

In order, it:

1. Runs [`test.ps1`](TESTING.md), which also builds the page. A failure stops the
   build; there is no switch to skip it.
2. Reads `VERSION`, which must be `major.minor.patch`.
3. Writes the icon and the properties of InkFoundry into `build/windows`, then runs
   `wails build` with the version passed in through `-ldflags`.
4. Compresses that InkFoundry into `installer/payload.gz` and builds the setup program
   around it in the same way. The payload is emptied again whatever happens: it is
   committed empty, which a test holds.
5. Refuses either file when it is larger than 30 MB.

Only `build/bin/InkFoundrySetup.exe` ships. People download it; an installed InkFoundry fetches
it as well and updates itself with the InkFoundry inside it. `build/bin/InkFoundry.exe` is the
same InkFoundry on its own, for trying a build. `build/` is ignored by git.

## Building for macOS

On a Mac with Apple Silicon, with Go and Homebrew installed:

```bash
./builddmg.sh
```

It makes `InkFoundry.dmg` in the repository's root: a window with InkFoundry beside the Applications folder, to
drag it across. In order, it:

1. Looks for everything that can be missing: the tools, a Developer ID to sign with and the
   credential for Apple's check. Homebrew fetches Node.js and create-dmg when they are missing.
2. Builds the page and the app, with the version from `VERSION`.
3. Tells macOS what the app is called and why it wants the local network, which macOS asks the
   user about.
4. Signs the app, has Apple check it and attaches the answer.
5. Makes the disk image, then signs it and has it checked in the same way.

The credential is kept once, in the keychain; the command asks for what it needs, which is an
app-specific password rather than the one of the Apple account:

```bash
xcrun notarytool store-credentials InkFoundry
```

For a trial on the same Mac neither is needed. Never release the result:

```bash
ALLOW_UNNOTARIZED=1 ./builddmg.sh
```

It runs no tests: those are `test.ps1`'s, which also holds everything but the window to compile
for macOS.

On macOS the key is encrypted with a secret in the user's keychain, what InkFoundry knows is in
`~/Library/Application Support/InkFoundry` and a newer version is fetched by hand.

## Building for Linux

On Linux:

```bash
./build_flatpak.sh
```

It makes `InkFoundry.flatpak` in the repository's root and installs it for you. Neither Go nor Node.js is needed
on the computer: both come with the SDK. In order, it:

1. Installs git, Flatpak and flatpak-builder with the system's package manager when they are missing, which
   asks for your password. It fetches `reMarkablePro-common` beside this repository when that is missing.
2. Fetches the GNOME runtime and its SDK from Flathub, for your account only. That is more than a
   gigabyte the first time.
3. Writes the desktop file, the description and the manifest.
4. Builds the page and the program inside the sandbox, with the version from `VERSION`.
5. Makes the bundle.

Both repositories go into the sandbox side by side, as `go.mod` expects them. To uninstall it and delete what the
build made, keeping what InkFoundry knows:

```bash
./cleanup_flatpak.sh
```

It runs no tests either; `test.ps1` holds everything but the window to compile for Linux.

In the Flatpak the key is encrypted with a secret in the desktop's keyring, what InkFoundry knows is in
`~/.var/app/dev.paperdev.inkfoundry/config/InkFoundry` and a newer version is fetched by hand.

## Looking at a screen without a tablet

The page can be shown with the scenes the tests keep:

```powershell
npm --prefix frontend run dev
```

Then open `/preview.html` at the address it prints: all the screens on one sheet, else
one with `?scene=welcome&theme=light`. `?scene=installing&rows=16&at=12` shows a long install
with the thirteenth app under way.

Everything the program does is written to `%LOCALAPPDATA%\InkFoundry\InkFoundry.log`.
Read it first when something looks wrong. Setup's is
`%TEMP%\InkFoundrySetup\InkFoundrySetup.log`.

To see what InkFoundry reads from a real tablet, changing nothing there:

```powershell
go run ./cmd/tabletcheck -key <a private key that the tablet knows>
```

## Making an app's package

A package is `<id>-<version>.tar.gz`: one folder named after the app with its program,
`icon.png`, `external.manifest.json`, `LICENSE` plus `NOTICE.md` where the app has one.
Build the app from the commit its release is tagged at, then:

```powershell
go run ./cmd/package -out build/packages ../<the app's repository>
```

It reads the version from the app's `VERSION`, refuses a build that says another or
that is not made for the tablet, then opens the package again as InkFoundry would.
Attach the file to the app's release on GitHub. Without it InkFoundry goes on offering the
version before; the job below then fails and names the release.

## Publishing the list of apps

The list writes itself. A GitHub job in the paperdev.ink repository runs the command below twice an
hour, commits the list when a release has changed and has the site built. Its Actions page starts it
at once. A new app needs one line in `sources.json`, which can be there before its first release.

Two words there keep an app's size honest:

- `"grows": true` for an app that saves much of what it fetches.
- `"firstUse": <bytes>` for one that writes more of itself when it is first used, such as a program it
  carries packed. It is what stays on the tablet besides the unpacked package.

The command refuses a word it does not know, so a new one has to be on InkFoundry's main branch before
`sources.json` uses it. An InkFoundry from before 1.16.0 passes over `firstUse` and shows the size without it.

The same by hand:

```powershell
go run ./cmd/catalogue -sources ../paperdev.ink/inkfoundry/sources.json -out ../paperdev.ink/docs/inkfoundry/catalogue.json
```

It asks for the latest release of InkFoundry and of each app. A file the list does not name yet, by
address and checksum, is downloaded and checked; the others stand. Nothing is taken from a local build.
An app whose release has no package keeps the version already listed, else it is left out; the
command says so. With `-owed <file>` it also names each such release in that file. Delete the list first to have every file checked anew.

A new version of tablet software, xovi or AppLoad goes into `sources.json` only after a
trial on a tablet.

## The icon

`assets/app-icon.png` is the master. `tools/genicons.py` makes `assets/app-icon.ico`
and the sizes for Linux in `assets/linux` from it; the results are committed, so a clone builds without Python.

## Versioning

`VERSION` holds the only version string. The build carries it into the program and its
properties. The site names versions only in its release history.

## Cutting a release

1. Set `VERSION` and add the release to `docs/whats-new.html`.
2. Run `./build.ps1`.
3. Commit, tag `v<version>` and push.
4. Run `./builddmg.sh` on a Mac and `./build_flatpak.sh` on Linux, each from the tagged commit.
5. Create a GitHub release for the tag and attach `build/bin/InkFoundrySetup.exe`,
   `InkFoundry.dmg` and `InkFoundry.flatpak`. Keep it a draft until all
   three are there: the buttons of `docs/download.html` fetch the setup program, the disk image and
   the Flatpak by those names from the newest release.
6. Running copies ask GitHub for the newest release, so they hear of it once the draft is published. Those from
   before 1.14.0 hear of it from the list of apps, which follows by itself. Both fetch the setup program from
   the release, so it must keep the name `InkFoundrySetup.exe`.

## The site

`docs/` is the GitHub Pages site, published from the `main` branch. It is plain HTML
and CSS with no build step. It shows no dates.

## Standing rules

- No statement of the domain, the application or the window's conversation without a test.
- No source file over 400 lines; none between 381 and 399.
- Nothing of one particular user in the program.
- No file of someone else's without its checksum.
- Every command sent to the tablet may be run twice.

The reasons are in [DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md) and
[ARCHITECTURE.md](ARCHITECTURE.md); the checks are in
[TESTING.md](TESTING.md).
