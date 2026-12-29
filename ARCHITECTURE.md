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
| The tests REQUIREMENTS.md names exist. | [`TestTheRequirementsTests`](tests/structural/structural_test.go) |
| Every statement of the domain, the application and the window's conversation is run by a test. | [`test.ps1`](test.ps1), run first by `build.ps1` |

## Layers

```
main.go, app.go      puts InkFoundry together
installer/           puts the setup program together; carries InkFoundry inside it
frontend/            the page of both: draws the scene it is handed, says what was pressed
internal/bridge      the window of both: the page's calls in, scenes out
internal/window      the conversations: which screen is next and what it says
internal/application one service for each part of a visit, plus the interfaces they need
internal/domain      rules: the route, versions, the selection, the list of apps
internal/infrastructure/
    tablet           the tablet over SSH, with its own shell
    web              downloads over HTTPS, InkFoundry's own newest release
    machine          the clock and the local networks
    program          InkFoundry's own file, replaced by a newer one on Windows
    setup            the program folder, the shortcuts and the entry in Windows; nothing elsewhere
    home             the program's name and the folder of what it knows
    keystore         this computer's key, sealed for the user's account
    tablets          the tablets this computer has met
    pack             making and opening an app's package
    catalogue        the list of apps as JSON, read and written
    steplog          the log, on the disk before the next step begins
    files            small files written whole or not at all
internal/standin     a tablet, a network, stores and a computer in memory, for tests
cmd/package          makes the packages of the apps
cmd/catalogue        writes the published list of apps
cmd/tabletcheck      reads the facts of a real tablet, for development
tests/structural     the invariants above
```

Dependencies point inwards. Only the two `main.go` join the window to the infrastructure.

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

## How the risky steps are made safe

| Step | How |
|---|---|
| Restarting the tablet's interface | The step runs on the tablet by itself, since the connection may end with it. InkFoundry asks afterwards how far it came. |
| Replacing an app | It is copied to a holding folder, checked there, then swapped. A copy cut off halfway leaves the installed app untouched. |
| Losing the cable | A cable that no longer answers means trying Wi-Fi: pulling it out is what people do once Wi-Fi works. |
| Waiting for a sleeping tablet | After 5 seconds without an answer the window says that it waits. The user can wake the tablet or give up the question. |
| Replacing InkFoundry while it runs | Windows lets nobody write to a program that runs, though it may be renamed. The old file steps aside, the new one waits for it to end, then deletes it. |
| Replacing InkFoundry on macOS or Linux | On macOS it is one file of a signed app, so replacing it would break the signature. On Linux a Flatpak cannot write to itself. The download page is opened instead. |
| Listing the right version in Windows | An installed InkFoundry corrects its own entry when it starts, so an update stays one file. |

[DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md) records the choices behind the design and what each costs;
[TESTING.md](TESTING.md) covers how this is proved; [DEVELOPMENT.md](DEVELOPMENT.md)
covers building it.
