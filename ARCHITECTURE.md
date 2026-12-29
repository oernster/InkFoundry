# Architecture

InkFoundry changes somebody's tablet over a connection that can end at any moment.
The design follows from that: every step can be repeated or undone, everything it
does can be run from a test without a tablet or a window. Every visit ends by saying
what happened.

[REQUIREMENTS.md](REQUIREMENTS.md) is the specification; the FR and NFR numbers
below refer to it.

## Invariants

Each is enforced by a test, not by convention.

| Invariant | Enforced by |
|---|---|
| The domain imports only itself and the standard library; the application adds only the domain. Neither reaches the disk, the network or a random source. | [`TestTheInnerLayers`](tests/structural/structural_test.go) |
| Neither reads the clock. | [`TestTheInnerLayersReadNoClock`](tests/structural/structural_test.go) |
| Only the packages `tablet`, `web` and `machine` reach the network; the shared module's place lookup is reached through `web`. | [`TestWhoMayReachTheNetwork`](tests/structural/network_test.go) |
| Nothing listens on a port; no connection accepts just any host or certificate. | [`TestNothingListensNorTrustsAnyone`](tests/structural/network_test.go) |
| The page reaches nothing outside the program and calls it through one file. | [`TestThePageReachesNothing`, `TestThePageCallsThroughOneFile`](tests/structural/page_test.go) |
| What the program sends the page and what the page expects are the same. | [`TestBothSidesOfTheWireAgree`, `TestThePageCallsWhatIsThere`](tests/structural/wire_test.go) |
| Every colour has one home and text stands out from what is behind it. | [`TestColoursHaveOneHome`](tests/structural/page_test.go), [`TestTextStandsOut`](tests/structural/contrast_test.go) |
| The autostart is the shared module's, byte for byte. | [`TestTheAutostartIsTheSharedOne`](tests/structural/network_test.go) |
| The stand-in tablet is for tests only. | [`TestTheStandInIsOnlyForTests`](tests/structural/structural_test.go) |
| No source file is over 400 lines or between 381 and 399. | [`TestModuleSize`](tests/structural/structural_test.go) |
| No data of one particular user is in the program. | [`TestNoUserSpecificData`](tests/structural/structural_test.go) |
| The tests REQUIREMENTS.md names for the built layers exist. | [`TestTheRequirementsTests`](tests/structural/structural_test.go) |
| Every statement of the domain, the application and the window's conversation is run by a test. | [`test.ps1`](test.ps1), run first by `build.ps1` |

## Layers

```
main.go, app.go      puts the parts together; the bridge to the page
frontend/            the page: draws the scene it is handed, says what was pressed
internal/window      the conversation: which screen is next and what it says
internal/application one service for each part of a visit, plus the interfaces they need
internal/domain      rules: the route, versions, the selection, the list of apps
internal/infrastructure/
    tablet           the tablet over SSH, with its own shell
    web              downloads over HTTPS
    machine          the clock and the local networks
    program          InkFoundry's own file, replaced by a newer one
    keystore         this computer's key, sealed for the Windows account
    tablets          the tablets this computer has met
    pack             making and opening an app's package
    catalogue        the list of apps as JSON, read and written
    steplog          the log, on the disk before the next step begins
    files            small files written whole or not at all
internal/standin     a tablet, a network and stores in memory, for tests
cmd/package          makes the packages of the apps
cmd/catalogue        writes the published list of apps
cmd/tabletcheck      reads the facts of a real tablet, for development
tests/structural     the invariants above
```

Dependencies point inwards. Only `main.go` joins the window to the infrastructure.

## How a visit runs

1. `main` opens the log, makes the parts and opens the window. A fault on the way is
   carried into the window and told there.
2. `Session.Run` runs one screen after another. A screen is a function that shows a
   scene, waits for a button and gives the next screen.
3. The page is handed a scene and draws it. It decides nothing, so a press that
   belongs to a scene already gone is ignored.
4. A service of the application asks the tablet through its interfaces. `Link` holds
   the connection: a lost one is made again and the question repeated, which is why
   every command may be run twice.
5. The last screen is a verdict: each app, what was done and what to do next.

## Decisions

| Decision | Why |
|---|---|
| Go owns the flow; the page only draws | Every path runs in a test with no window. |
| The first connection is over the cable | The password never crosses a network. The tablet's identity is recorded there, so a stranger at its old Wi-Fi address is refused. |
| A step that restarts the interface runs on the tablet by itself | The connection may end with it. InkFoundry asks afterwards how far it came. |
| A holding folder, then a swap | A copy cut off halfway leaves the installed app untouched. |
| A cable that no longer answers means trying Wi-Fi | Pulling the cable out is what people do once Wi-Fi works. |
| After 5 seconds without an answer the window says it waits | The tablet sleeps within seconds of the last touch and answers nothing then. The user can wake it or give up the question. |
| The list of apps is one published file | A new app needs no new InkFoundry. |
| A job on GitHub writes that file twice an hour | Nobody has to remember it after a release. It runs InkFoundry's own command, so the checks are the same. |
| InkFoundry learns of its own updates from that same file | One place is asked. It states the new program's checksum, so a wrong download is refused. |
| The running program steps aside under another name | Windows lets nobody write to a program that runs, though it may be renamed. The new one waits for the old one to end, then deletes it. |
| xovi and AppLoad are pinned by checksum to a software version | They are replaced only after a trial, never because something newer exists. |
| The lists' maker is InkFoundry's own code | The program that reads a package or a list also writes it, so the two cannot disagree. |

What the list does not protect against: whoever controlled its site could change it.
It is protected by HTTPS and is not signed.

[TESTING.md](TESTING.md) covers how this is proved; [DEVELOPMENT.md](DEVELOPMENT.md)
covers building it.
