# Testing

How InkFoundry is tested, what the gate checks and what the suites prove. Every
command is PowerShell, run from the repository root.

## The gate

```powershell
./test.ps1
```

`build.ps1` runs it before building anything and cannot skip it. In order:

1. The page's tests (Vitest).
2. The page's build: eslint, the type checker, then the bundle the program carries.
3. gofmt must list nothing.
4. `go vet`, then again with the tags of the program that ships.
5. `go vet` for macOS and for Linux, which has everything but the window compile for them.
6. staticcheck must report nothing.
7. The whole Go suite, never from cache.
8. Coverage: no statement of the layers below may be left unrun.

It ends with `PASS`. Trust the exit code, not the text:

```powershell
./test.ps1; $LASTEXITCODE
```

If an anti-virus program quarantines a test's executable, allow the folder that
`go env GOTMPDIR` names, else Go's temporary folder. A quarantined one can pass for
an empty suite.

### The coverage floors

| Package | Floor | Why |
|---|---|---|
| `internal/domain` | 100 | Rules only: nothing there is out of reach. |
| `internal/application` | 100 | Everything outside comes through an interface. |
| `internal/window` | 100 | Every screen is a function that a test can walk. |
| the rest | none | It meets Windows, a tablet or the network. Its suites are below. |

The gate counts the unrun statements rather than reading the total, which rounds up.

## What the tests prove

- **Domain.** Every route a visit can take, the comparison of versions, what a
  selection adds up to and which lists of apps are refused.
- **Application.** Each service against the stand-in tablet, which refuses what a real
  one would. The preparation is made to fail at each of its steps in turn, with the
  stock interface found running afterwards. Connections are cut in the middle of a copy.
- **Window.** Whole visits by the names of the buttons: the first by cable or over Wi-Fi, later ones, the cable
  that comes out, the tablet that sleeps. The scenes they pass are kept in
  `frontend/src/testing/scenes.json`, so the page is tested with what the program
  really says.
- **Tablet.** The real commands, carried out by a shell behind a real SSH server on
  this computer, with a made-up tablet in a temporary folder.
- **Downloads and packages.** Checksums, sizes, archives that climb out of their folder
  and lists that are too long.
- **InkFoundry's own update.** A real program replaces its own file while it runs, opens
  the new one and ends; the new one waits for that, then deletes the old one.
- **Setup.** Its conversation against a stand-in computer, with each step made to fail.
  Then the real thing in temporary folders with a registry key of its own: install,
  repair, uninstall, a folder that holds somebody's file, a damaged setup, the version
  Windows lists. An InkFoundry that is open is played by the test program, with a small
  window outside the screen that closes when asked or refuses to.
- **The key and the log.** The key is sealed and read back through Windows. The encryption
  used on macOS and Linux is proved with a stand-in for the keychain or keyring. No password reaches a file or the log.
- **The commands.** `cmd/package` and `cmd/catalogue` against made-up repositories and
  a made-up GitHub, with everything that must be refused.
- **The page.** Each kind of screen, the keyboard, the screens that read themselves, the list
  of steps that follows the one under way.
- **The structure.** The invariants listed in [ARCHITECTURE.md](ARCHITECTURE.md).

## What the tests never do

- Reach a real tablet or the internet.
- Run on macOS: its keychain, its window and `builddmg.sh` are tried by hand on a Mac.
- Run on Linux: its keyring, its window and `build_flatpak.sh` are for trying by hand there.
- Open a window on the screen or a browser.
- Read or change the real `%LOCALAPPDATA%\InkFoundry`, an installed InkFoundry or its
  entry in Windows.

## Running part of the suite

```powershell
go test ./internal/window
go test -run TestTheCableComesOut -v ./internal/window
npm --prefix frontend test
```

After a change to what a screen says, write the kept scenes again, then look at the
difference before keeping it:

```powershell
go test ./internal/window -update
```

## Checked by hand

The window on a real desktop, a real install, a real tablet and the preparation of one need a person.
They are checked in a real build. The README says what has not yet been tried.

[ARCHITECTURE.md](ARCHITECTURE.md) covers why the code is shaped this way;
[DEVELOPMENT.md](DEVELOPMENT.md) covers building it.
