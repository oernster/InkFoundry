# InkFoundry requirements

Your gateway to the PaperDev ecosystem.

This is the baselined specification of InkFoundry, approved by Oliver on
2026-12-28. Each requirement has an identifier that is never reused or
renumbered, an EARS statement and the tests that verify it. Some have an
acceptance example.

The rule every other one follows from:

> The user shall always know what is about to happen to the tablet, what has
> happened to it and how to put it back.

## 1. Introduction

### 1.1 Purpose

InkFoundry is a program for Windows, macOS and Linux that puts the PaperDev apps on a reMarkable
Paper Pro. It guides a newcomer from a stock tablet to a running app, then
serves as the place to add, update, repair and remove apps. It replaces a
process that needs Go, Git, a terminal and several repositories.

### 1.2 Audience

This document is for whoever approves, builds or tests InkFoundry.

### 1.3 Scope

In scope: the guide to backing up and to developer mode, the first connection
over the USB cable, a key for each computer, access over Wi-Fi, installing xovi
and AppLoad with their start after a restart, choosing apps, updates, repair,
removal, InkBoard's place and InkFoundry's own setup on the computer.

Won't this time:

- Any tablet other than the reMarkable Paper Pro.
- Turning on developer mode for the user. It is done on the tablet, by hand.
- Backing up or restoring the reMarkable's own documents. The guide says how.
- Copying the apps' notes to the computer.
- An offline edition carrying every app (over 600 MB compressed).
- Apps by anyone else.
- Updating the tablet's own software.
- Running in the background, a tray icon or starting with Windows.

### 1.4 Definitions

| Term | Meaning |
|---|---|
| App | One of the PaperDev apps, such as InkGem. |
| Package | One compressed file holding a built app, attached to its GitHub release. |
| Catalogue | The published list of apps, their versions, sizes and checksums, with the preparation sets. |
| Preparation | Everything a tablet needs before an app runs: xovi, AppLoad and the autostart. |
| Preparation set | The preparation files that suit one range of tablet software, each with its checksum. |
| Autostart | The service that starts AppLoad after the tablet restarts, from reMarkablePro-common. |
| Known tablet | A tablet whose SSH identity this computer recorded over the cable. |
| Identity | The tablet's SSH host key. |
| Setup | InkFoundry's setup program, `InkFoundrySetup.exe`, which carries InkFoundry inside it. |
| Stock interface | reMarkable's own interface, without xovi. |
| Notes | What a user made in an app: handwriting, journals, collections, bookmarks and settings. |

### 1.5 Decisions (2026-12-28, Oliver)

| Decision | Value |
|---|---|
| Name and tagline | InkFoundry: "Your gateway to the PaperDev ecosystem." |
| Who it is for | everyone; nothing specific to one user is built in |
| xovi and AppLoad | InkFoundry installs them itself |
| Choosing apps | a check box for each app |
| Where apps come from | a small program that downloads the chosen apps only |
| Delivery | on Windows a setup program for one account, after which InkFoundry updates itself when asked (2026-12-29; before that one file with nothing to install); on macOS a disk image; on Linux a Flatpak |
| Technology | Go and Wails v2, in the house setup style |

### 1.6 Proposed with the draft and approved with it

| Decision | Why |
|---|---|
| No check box for reMarkablePro-common | It is compiled into every app: each binary is statically linked and carries it. Nothing of it is installed by itself. |
| One greyed, ticked row named "Tablet preparation" instead | xovi and AppLoad really are required, so the list says so. |
| The first connection from each computer is over the cable | The password then never crosses a network and never reaches a machine that only looks like the tablet. |
| The autostart is installed; xovi-tripletap is not | The autostart does the same job unasked. Tripletap's own script fetches whatever version is newest, so its files cannot be checked against a known checksum. One already there is left alone. |
| Preparation only on tablet software 3.29 at first | It is the only version it has been used on. The catalogue can widen this without a new InkFoundry. |

## 2. Overall description

### 2.1 Context

```
GitHub releases ----- packages -----+
paperdev.ink -------- catalogue ----+--> InkFoundry ========== SSH ==> tablet
xovi, AppLoad releases -- files ----+                        cable or Wi-Fi
```

The computer does every download. The tablet needs no internet access.

### 2.2 Users

| User | Needs | May not |
|---|---|---|
| Newcomer: owns a stock tablet, has never used SSH | a guide with a picture at each step and one password to type | be led to developer mode without the warning about erasing |
| Returning user: has a prepared tablet | updates and new apps in a few clicks over Wi-Fi | lose notes |
| Existing user: prepared the tablet by hand | InkFoundry to accept what is there | have a working setup replaced unasked |

### 2.3 Environment, with how each fact is known

| Fact | Known from |
|---|---|
| Over the cable the tablet is at `10.11.99.1` | reMarkable's guide; used in every install so far |
| SSH over Wi-Fi is off until `rm-ssh-over-wlan on` is run | reMarkable's guide; SETUP.md in reMarkablePro-common |
| The tablet lists its addresses with the password | the community's guide at remarkable.guide; not yet read off a Paper Pro |
| `ip -4 addr show wlan0` gives the Wi-Fi address | SETUP.md |
| The root password is in Settings, General, Help, About, Copyrights and Licenses | SETUP.md |
| Developer mode erases the tablet | reMarkable's guide |
| 16 apps are released, each with a package | the published catalogue, 2026-12-29 |
| The apps take 12 to 131 MB each; 6 to 123 MB compressed | the published catalogue, 2026-12-29 |
| An app is three files: binary, icon and manifest | the build folders of the first 14 |
| Apps sit in `/home/root/xovi/exthome/appload/<name>` | the deploy scripts |
| Notes sit in `/home/root/.config/<name>`; caches in `/home/root/.cache/<name>` | the apps' DEVELOPMENT.md |
| AppLoad 0.5.3 is too old for tablet software 3.28 and later | SETUP.md |
| An open app's file cannot be overwritten | the deploy scripts |
| The tablet sleeps within seconds unless held awake | measured for the apps |

Windows 10 or 11 on x64 with the WebView2 runtime. macOS 12 or later on Apple Silicon, added
2026-12-29 at Oliver's request. It has connected a tablet over Wi-Fi from a Mac.
Linux with Flatpak and a desktop keyring, added 2026-12-29 at Oliver's request, who built it and found it working on Linux.

### 2.4 Constraints

- Go and Wails v2 with no CGO, save what Wails itself needs on macOS and Linux; the layering held by structural tests.
- The preparation method follows remagic (MIT), credited in About. The files
  come from their authors' releases: xovi (LGPL-3.0), its extensions and
  AppLoad (GPL-3.0). InkFoundry is GPL-3.0.
- Every operation can be run from a test without a window.

### 2.5 Assumptions

| Assumption | Owner | Confirm by |
|---|---|---|
| Each app release from now on carries a package | Oliver | confirmed 2026-12-28 |
| paperdev.ink may serve the catalogue | Oliver | confirmed 2026-12-28 |
| The authors' release files stay where they are | InkFoundry's build | each release: the build fetches and checks them |

## 3. Functional requirements

Every requirement is a Must unless it says otherwise.

### 3.1 Starting and the guide

**FR-001 One reading decides the route.** When InkFoundry starts, the route
service shall choose one route from the known tablets and what each answers:
Welcome, Connect, Prepare, Apps or Repair.
Acceptance: with no known tablet the route is Welcome; with one that answers
and is prepared it is Apps.
Verified by: `internal/domain/route_test.go::TestEveryRoute`

**FR-002 Ask what state the tablet is in.** While the route is Welcome, the
window shall offer "Developer mode is on" and "It is new or I am not sure".
Verified by: `frontend/src/screens/Welcome.test.tsx`

**FR-003 Back up before developer mode.** When the user chooses "It is new or I
am not sure", the guide shall show the backup steps before any step that leads
to developer mode.
Verified by: `internal/application/guide_test.go::TestBackupComesFirst`

**FR-004 The erasing is agreed to.** If the user has not ticked "I have backed
up; I know this erases the tablet", then the guide shall not show the developer
mode steps.
Verified by: `internal/application/guide_test.go::TestErasingIsAgreedTo`

**FR-005 A picture at each step.** The guide shall show each step done on the
tablet with a drawing of the screen to look for and the names of its menus.
Acceptance: eight steps, each with one drawing made for InkFoundry; no picture
is copied from another project.
Verified by: `internal/application/guide_test.go::TestEveryStepHasItsDrawing`

### 3.2 The first connection

**FR-010 Find the cable.** While the Connect screen shows, the connection
service shall look for a tablet at the cable address every 2 seconds and show
whether one answers.
Verified by: `internal/application/connect_test.go::TestTheCableIsLookedFor`

**FR-011 No answer.** If no tablet has answered over the cable for 30 seconds,
then the window shall list what to check: the cable, the tablet being awake and
developer mode being on.
Verified by: `internal/application/connect_test.go::TestWhatToCheck`

**FR-012 Ask for the password.** When a tablet that does not accept this
computer's key answers, the window shall ask for the password
and show where on the tablet it is written.
Verified by: `frontend/src/screens/Password.test.tsx`

**FR-013 The password is not kept.** The connection service shall hold the
password in memory only and drop it once the key has been accepted. It shall
not write the password to a file, a log or an error message.
Acceptance: after a connection with the password `sample-pass`, no file
InkFoundry wrote contains `sample-pass`.
Verified by: `internal/infrastructure/tablet/password_test.go::TestThePasswordIsNowhere`

**FR-014 A wrong password.** If the tablet refuses the password, then the window
shall say so, keep the screen and let the user try again.
Verified by: `internal/application/connect_test.go::TestAWrongPassword`

**FR-015 The right tablet.** If the connected device is not a reMarkable Paper
Pro, then the connection service shall change nothing on it and name what it
found.
Acceptance: a device whose model does not hold `Ferrari` is refused.
Verified by: `internal/domain/device_test.go::TestOnlyThePaperPro`

**FR-132 A first connection over Wi-Fi.** While the Connect screen shows, the window shall offer
to connect over Wi-Fi. When the user gives the address of a tablet that allows access there, the
connection service shall connect to it as it does over the cable, which it shall not ask for. It
shall remember the address.
Acceptance: with no known tablet and nothing on the cable, a tablet on Wi-Fi is reached with its
address and its password.
Verified by: `internal/window/overwifi_test.go::TestAFirstVisitWithoutACable`,
`internal/application/knock_test.go::TestMeetingOverWiFi`

**FR-133 An address that leads nowhere.** If what was typed is not an IPv4 address of a private
network, then the window shall say so and send nothing. If nothing answers there in 4 tries, then
the window shall keep the address and say what to check, with the cable as the way when access over
Wi-Fi was never turned on.
Verified by: `internal/domain/device_test.go::TestAnAddressSomebodyTyped`,
`internal/window/overwifi_test.go::TestAnAddressThatLeadsNowhere`

### 3.3 The key and the tablet's identity

**FR-020 A key of its own.** When a tablet accepts the password, the key service
shall make an Ed25519 key for this computer unless one exists, then add its
public half to the tablet's `authorized_keys`.
Verified by: `internal/application/keys_test.go::TestAKeyIsMadeOnce`

**FR-021 Other keys are kept.** The key service shall leave every other line of
`authorized_keys` as it was. It shall not read or change the user's own `.ssh`
folder.
Verified by: `internal/infrastructure/tablet/keys_test.go::TestOtherKeysStay`

**FR-022 The key is protected.** The key store shall encrypt the private key
for the signed-in user: with the data protection of Windows, else with a secret in the
keychain of macOS or in the keyring of a Linux desktop. If there is no keyring, then it shall say
so and keep no key.
Verified by: `internal/infrastructure/keystore/keystore_windows_test.go::TestTheKeyIsNotReadable`,
`internal/infrastructure/keystore/vault_test.go::TestAVaultSealsAKey`; the keychain and the keyring by hand

**FR-023 The key is proved.** When the public key has been added, the key
service shall open a new connection with the key alone before it reports
success.
Verified by: `internal/application/keys_test.go::TestTheKeyIsProved`

**FR-024 Remember the identity.** When a tablet is first connected, the connection service shall record its identity.
Verified by: `internal/application/known_test.go::TestTheIdentityIsRecorded`

**FR-025 A different identity over Wi-Fi.** If the device at a known tablet's address shows
an identity that is not recorded, then the connection service shall close the
connection, send it nothing and ask for the cable.
Verified by: `internal/infrastructure/tablet/identity_test.go::TestAStrangerIsRefused`

**FR-026 A tablet that was reset.** If a device on the cable or at an address the user typed shows
an identity that is not recorded, then the window shall say that it is a new or reset tablet
and offer to connect it as one.
Verified by: `internal/application/known_test.go::TestAResetTablet`

**FR-027 Forget this computer.** When the user confirms "Forget this computer",
the key service shall remove this computer's line from the tablet, then delete
the private key and the record of the tablet.
Verified by: `internal/application/keys_test.go::TestForgetting`

**FR-028 Forgetting out of reach.** If the tablet does not answer when the user
confirms "Forget this computer", then the window shall say that the tablet still
holds the public key and offer to delete the local half alone.
Verified by: `internal/application/keys_test.go::TestForgettingOutOfReach`

### 3.4 Wi-Fi

**FR-030 Turn on access over Wi-Fi.** When a tablet has been connected over the
cable and the user agrees, the connection service shall turn on SSH over Wi-Fi.
Verified by: `internal/application/wifi_test.go::TestAccessIsTurnedOn`

**FR-031 Read the address from the tablet.** When a tablet is connected over the
cable, the connection service shall read its Wi-Fi address from it and show it.
The user is never asked to type one.
Acceptance: from `inet 192.168.1.50/24` the address shown is `192.168.1.50`.
Verified by: `internal/domain/device_test.go::TestReadingTheAddress`

**FR-032 The tablet has no Wi-Fi.** If the tablet has no Wi-Fi address, then the
window shall say how to join a network on the tablet and let the user go on over
the cable.
Verified by: `internal/application/wifi_test.go::TestNoWiFi`

**FR-033 Prove Wi-Fi works.** When access over Wi-Fi has been turned on, the
connection service shall connect to the Wi-Fi address and report whether it
answered.
Verified by: `internal/application/wifi_test.go::TestWiFiIsProved`

**FR-034 Find a tablet whose address changed.** When a known tablet does not
answer at its last address, the finder shall ask each address of the computer's
own local networks, at most 254 for each, for its identity and take the one that
matches the record.
Verified by: `internal/application/finder_test.go::TestAnAddressThatChanged`

**FR-035 Not found.** If no address shows the recorded identity, then the window
shall ask the user to wake the tablet and offer "Look again" and "Use the
cable".
Verified by: `internal/application/finder_test.go::TestNotFound`

**FR-036 A cable that comes out.** If the tablet stops answering over the cable and
access over Wi-Fi was turned on, then the connection service shall go on over Wi-Fi.
Verified by: `internal/window/quiet_test.go::TestTheCableComesOut`

**FR-037 A tablet that is slow to answer.** While the tablet has not answered a
question for 5 seconds, the window shall say that it waits, ask the user to wake the
tablet and offer "Look again", which gives the question up at once.
Verified by: `internal/window/quiet_test.go::TestATabletThatIsSlowToAnswer`

### 3.5 Preparing the tablet

**FR-040 Accept what is there.** When the tablet already runs an AppLoad that
suits its software, the preparation service shall leave xovi and AppLoad as they
are.
Verified by: `internal/application/prepare_test.go::TestAPreparedTabletIsLeft`

**FR-041 Say what will change.** Before it changes the tablet, the window shall
list each change and wait for "Prepare the tablet". Until it has run on a real tablet
that had neither xovi nor AppLoad, it shall say so there.
Verified by: `frontend/src/screens/Prepare.test.tsx`

**FR-042 Untested tablet software.** If the catalogue holds no preparation set
for the tablet's software, then the preparation service shall change nothing and
the window shall name the software found and the software covered.
Acceptance: with a set for 3.29, software `3.30.0.1` is refused.
Verified by: `internal/domain/prepset_test.go::TestSoftwareOutsideTheSets`

**FR-043 Checked files only.** The preparation service shall install only files
whose SHA-256 matches the preparation set.
Verified by: `internal/application/prepare_test.go::TestAWrongChecksumStops`

**FR-044 Install xovi and AppLoad.** When the user starts the preparation, the
preparation service shall install xovi and AppLoad, build the table of interface
resources, then start AppLoad.
Verified by: `internal/application/prepare_test.go::TestTheStepsInOrder`; by hand on a tablet

**FR-045 AppLoad is proved.** When AppLoad has been started, the preparation
service shall report success only after the interface has run without a restart
for 20 seconds with AppLoad loaded in it.
Verified by: `internal/application/prepare_test.go::TestAppLoadIsProved`

**FR-046 Put the stock interface back.** If any step of the preparation fails,
then the preparation service shall restore the stock interface, check that it is
running and report which step failed.
Verified by: `internal/application/prepare_test.go::TestEveryFailureRestoresStock`

**FR-047 Survive a lost connection.** While a step stops or restarts the
interface, the tablet shall run that step by itself, so a lost connection does
not leave it half done.
Verified by: `internal/application/prepare_test.go::TestALostConnection`; by hand on a tablet

**FR-048 Start after a restart.** When AppLoad has been proved, the preparation
service shall install the autostart for the tablet's present software.
Verified by: `internal/application/prepare_test.go::TestTheAutostartComesLast`

**FR-049 After a reMarkable update.** When a known tablet's software differs
from the version it was prepared for, the route service shall choose Repair and
the window shall offer to prepare it again.
Verified by: `internal/domain/route_test.go::TestAfterASoftwareUpdate`

**FR-050 Start AppLoad now.** Where a prepared tablet is running the stock
interface, the window shall offer "Start AppLoad".
Verified by: `internal/application/prepare_test.go::TestStartingAppLoad`

### 3.6 Choosing and installing apps

**FR-060 A check box for each app.** The Apps screen shall show each app of the
catalogue with a check box, its icon, name, one line about it, the room it takes on
the tablet and its state: not installed, up to date or update ready. Each of the
three states shall have a colour of its own beside its words, never in their place.
Verified by: `internal/window/later_test.go::TestALaterVisit`,
`frontend/src/screens/Apps.test.tsx`

**FR-061 The tablet preparation row.** The Apps screen shall show "Tablet
preparation" as its first row, ticked and greyed, with the words "Needed by
every app".
Verified by: `frontend/src/screens/Apps.test.tsx`

**FR-062 What is ticked at first.** When the Apps screen opens, the boxes of apps
with an update ready shall be ticked; all others shall be clear.
Verified by: `internal/domain/selection_test.go::TestBoxesStartFromTheTablet`

**FR-063 Select all and none.** The Apps screen shall offer "Select all" and
"Select none".
Verified by: `internal/domain/selection_test.go::TestAllAndNone`

**FR-064 Clearing a box is not removal.** When the user clears the box of an
installed app, the selection shall leave that app out of what is done. It shall
not remove it.
Verified by: `internal/domain/selection_test.go::TestClearingLeavesTheApp`

**FR-065 The total.** While apps are selected, the Apps screen shall show the
size of the download and the room that the apps themselves take, saying that it is no more.
Verified by: `internal/domain/selection_test.go::TestTheTotals`

**FR-137 The room that is left.** While apps to install are ticked, the window shall show how much
room stays free afterwards. When that is less than 500 MB, it shall say that this is little and why.
Verified by: `internal/domain/selection_test.go::TestTheRoomThatIsLeft`,
`internal/window/later_test.go::TestTheRoomLeft`

**FR-136 All that an app takes.** The size of an app on the tablet shall be measured there: the
app, what it has saved, the notes and settings. More shall show the three apart. When an
app cannot be measured, the list shall open all the same and its row shall show no size. Where the
catalogue marks an app as one that grows, the row of an app that is not installed shall say so beside
its size.
Verified by: `internal/infrastructure/tablet/read_test.go::TestWhatAnAppTakes`,
`internal/window/later_test.go::TestALaterVisit`,
`internal/window/failing_test.go::TestAppsThatCannotBeMeasured`

**FR-140 Room for a first use.** Where the catalogue states what an app writes when it is first used,
the window shall count that wherever it says what the app will take: in the row of an app that is not
installed, in the total, in the room that is left and in the check for enough room. More shall say what
is still to come. Once an app has saved that much, it shall not be counted again.
Acceptance: an app of 88.8 MB that writes 100.5 MB reads "89 MB, 190 MB once used".
Verified by: `internal/domain/firstuse_test.go::TestWhatAFirstUseTakes`,
`internal/window/firstuse_test.go::TestAnAppThatWritesOnItsFirstUse`,
`internal/window/firstuse_test.go::TestNoRoomForAFirstUse`,
`internal/window/firstuse_test.go::TestARepairAfterTheFirstUse`

**FR-066 Not enough room.** If the tablet has less free room than the selection
needs, besides 100 MB that are kept free, then the install service shall change nothing and say how
much is short. The user's documents share that room; an app that keeps what it fetches opens nothing
new without it. An update needs its whole room, since it stands beside the old app until the swap.
Verified by: `internal/application/install_test.go::TestNoRoom`

**FR-067 Download and check.** When the user starts an install, the install
service shall download each selected package and compare its SHA-256 with the
catalogue before anything is copied to the tablet.
Verified by: `internal/application/install_test.go::TestCheckedBeforeCopying`

**FR-068 A package that does not match.** If a package's SHA-256 differs from
the catalogue, then the install service shall delete it, skip that app and name
it in the verdict.
Verified by: `internal/application/install_test.go::TestAPackageThatDiffers`

**FR-069 An archive that climbs out.** If a package holds a path outside its own
folder, a link or a file other than those the app is made of, then the install
service shall refuse the whole package.
Verified by: `internal/infrastructure/pack/pack_test.go::TestWhatIsRefused`

**FR-070 Whole or not at all.** The install service shall copy an app to a
holding folder on the tablet, check its SHA-256 there, then swap it into place.
Acceptance: with the connection cut halfway through InkCosmos, the version
installed before still opens.
Verified by: `internal/application/install_test.go::TestACutConnection`; by hand on a tablet

**FR-071 An app that is open.** If an app to be replaced is open on the tablet,
then the window shall name it and wait for the user to close it, skip it or stop.
InkFoundry shall not close it.
Verified by: `internal/application/install_test.go::TestAnOpenApp`

**FR-072 Notes are kept.** The install service shall not write to or delete
anything in an app's notes folder, with InkBoard's place (FR-090) as the one
exception.
Verified by: `internal/application/install_test.go::TestNotesAreUntouched`

**FR-073 One failure does not stop the rest.** If one app fails to install, then
the install service shall go on to the next.
Verified by: `internal/application/install_test.go::TestOneFailureOfThree`

**FR-074 Stopping.** When the user presses Stop during a download, the install
service shall finish or undo the app in hand, start no other and show the
verdict.
Verified by: `internal/application/install_test.go::TestStopping`

### 3.7 Updates, repair and removal

**FR-080 Updates.** When a known tablet is connected, the install service shall
compare each installed version with the catalogue, mark those that are older and
offer to update them all with one button that says so.
Verified by: `internal/domain/versions_test.go::TestWhatIsOlder`,
`internal/window/later_test.go::TestALaterVisit`

**FR-081 A newer app on the tablet.** If an installed app is newer than the
catalogue's, then the Apps screen shall say so and the install service shall not
put an older one in its place.
Verified by: `internal/domain/selection_test.go::TestANewerAppIsLeft`

**FR-082 Repair an app.** When the user chooses Repair for an installed app, the
install service shall install the catalogue's version again.
Verified by: `internal/application/install_test.go::TestRepair`

**FR-083 Remove an app.** When the user confirms the removal of a named app, the
install service shall delete the app's folder and keep its notes.
Verified by: `internal/application/remove_test.go::TestNotesOutliveTheApp`

**FR-084 Remove the notes as well.** Where the user also ticks "Delete my notes
and settings", the install service shall ask once more, name what is lost, then
delete the app's notes and cache.
Verified by: `internal/application/remove_test.go::TestNotesNeedASecondYes`

**FR-138 Clear what an app has saved.** Where an app on the tablet has saved 1 MB or more besides
itself, More shall offer to clear that. When the user confirms, the install service shall delete it
and keep the app, its notes and its settings. The question shall say how much is freed, what stays and
how the app gets it back: over Wi-Fi where it fetches things, without where it writes them itself. If the app is open, then it shall be closed first (FR-071).
Verified by: `internal/application/clear_test.go::TestClearingWhatAnAppSaved`,
`internal/application/clear_test.go::TestWhatClearingIsSaidToDo`,
`internal/infrastructure/tablet/apps_test.go::TestRemovingKeepsTheNotes`,
`internal/window/clear_test.go::TestClearingWhatAnAppSaved`

**FR-085 Put the tablet back (Should).** When the user confirms "Remove
everything", the preparation service shall restore the stock interface, remove the
autostart and remove xovi with all that is under it. Notes, settings and what the apps
saved stay. Before that, the window shall say that apps and extensions from elsewhere go too.
Verified by: `internal/application/remove_test.go::TestPuttingTheTabletBack`; by hand on a tablet

**FR-086 A newer InkFoundry.** When a newer InkFoundry is published (FR-139), the
window shall name both versions and offer the update once a visit. It shall do so
before a tablet is connected too. One that a check finds is named in the header (FR-116).
Verified by: `internal/domain/catalogue_test.go::TestANewerInkFoundry`,
`internal/window/renew_test.go::TestSomebodyWithoutATabletIsTold`

**FR-089 InkFoundry updates itself.** When the user presses "Update now", InkFoundry
shall download the new setup program, check it against its published SHA-256, have it hand
over the InkFoundry it carries without showing a window, put that in place of its own file
and open it, then end. When the installed InkFoundry is updated so, the new setup program
shall take the place of the copy that Windows opens (FR-124).
Verified by: `internal/application/renew_test.go::TestInkFoundryReplacesItself`,
`internal/window/renew_test.go::TestInkFoundryUpdatesItself`,
`internal/infrastructure/program/program_test.go::TestAProgramReplacesItselfWhileItRuns`,
`internal/infrastructure/setup/setup_windows_test.go::TestHandingOver`,
`installer/main_test.go::TestSetupIsAskedToHandOver`

**FR-130 On macOS and Linux the user replaces it.** Where InkFoundry runs on macOS or Linux, it shall
say when a newer InkFoundry is published, how it is put in place there and open its download page
in place of FR-089.
Verified by: `internal/window/renew_test.go::TestAnInkFoundryThatIsReplacedByHand`

**FR-131 The disk image.** When `builddmg.sh` ends well, it shall leave one disk image that
shows InkFoundry beside the Applications folder, signed and accepted by Apple. If anything it
needs is missing, then it shall say what before it builds.
Verified by: by hand, on a Mac

**FR-134 The Flatpak.** When `build_flatpak.sh` ends well, it shall leave one bundle that installs
InkFoundry for one account, with access to the network, the window and the keyring but to none of the
user's files. If the computer does not run Linux, then it shall say so before it changes anything.
Verified by: by hand, on Linux

**FR-109 An update of InkFoundry that fails.** If the new setup program cannot be fetched
or checked, hands over no InkFoundry or that one cannot be put in place, then InkFoundry shall leave its own file as it was, say why
and offer the download page.
Verified by: `internal/application/renew_test.go::TestARenewalThatFails`,
`internal/infrastructure/program/program_test.go::TestAReplacementThatFails`

**FR-087 Remove what is ticked.** While an app that is on the tablet is ticked, the
Apps screen shall offer to remove the ticked apps the tablet holds. It shall remove
them after a question that names them. Notes follow FR-083 and FR-084.
Verified by: `internal/window/remove_test.go::TestRemovingWhatIsTicked`

**FR-088 One removal does not stop the rest.** If an app is skipped because it is
open or fails to be removed, then the install service shall go on to the next and
name both in the verdict. When the user chooses Stop, it shall remove no other.
Verified by: `internal/application/remove_test.go::TestSeveralGo`

### 3.8 InkBoard's place

**FR-090 Ask for the place.** When InkBoard is selected and the tablet holds no
settings for it, the window shall ask for a place name or a postcode with its
country and write the match the user picks into InkBoard's settings.
Verified by: `internal/application/place_test.go::TestAPlaceIsWritten`

**FR-091 Several places or none.** If the lookup finds several places, then the
window shall list them for the user to pick; if it finds none, it shall say so
and let the user try again. A fault shall be said without the address asked.
Verified by: `internal/application/place_test.go::TestSeveralAndNone`,
`internal/infrastructure/web/places_test.go::TestWhatALookupSays`

**FR-092 Without a place.** If the user skips the place, then the install service
shall leave InkBoard out and name it in the verdict as waiting for one.
Verified by: `internal/application/place_test.go::TestSkipping`

**FR-093 Existing settings.** When the tablet already holds InkBoard's settings,
the install service shall leave them as they are.
Verified by: `internal/application/place_test.go::TestSettingsStay`

### 3.9 The catalogue and the packages

**FR-100 One catalogue.** When InkFoundry needs the list of apps, the catalogue
service shall fetch one file over HTTPS and refuse one it cannot read in full.
Verified by: `internal/infrastructure/catalogue/catalogue_test.go::TestWhatIsRefused`

**FR-101 No internet.** If the catalogue cannot be fetched, then the window shall
say so and still offer what needs none: starting AppLoad, removal and forgetting
this computer.
Verified by: `internal/application/catalogue_test.go::TestWithoutTheInternet`

**FR-102 A new app needs no new InkFoundry.** The Apps screen shall show an app
added to the catalogue without a change to InkFoundry.
Verified by: `internal/application/catalogue_test.go::TestAFifteenthApp`

**FR-103 Making a package.** When an app is released, the packaging command shall
write one package holding the app's three files with its licence and notices. It
shall name the version from the app's own `VERSION`.
Verified by: `cmd/package/main_test.go::TestWhatAPackageHolds`

**FR-104 Writing the catalogue.** When packages are published, the catalogue
command shall write the catalogue from the published files, never from the local
builds, with the apps in the order of the alphabet.
Verified by: `cmd/catalogue/main_test.go::TestWrittenFromWhatIsPublished`,
`cmd/catalogue/main_test.go::TestListedByTheAlphabet`

**FR-105 A check on the Apps screen.** When a check is asked for on the Apps screen, the
window shall fetch the catalogue again, read the tablet again and name the apps that
were not on the list before. Ticked boxes shall stay ticked; an update that was not there
before shall start ticked.
Verified by: `internal/window/refresh_test.go::TestACheckOnTheListOfApps`,
`internal/domain/selection_test.go::TestANewerList`

**FR-106 A check there that fails.** If that fetch fails, then the window shall leave the
Apps screen as it is and say in the header that it could not check.
Verified by: `internal/window/refresh_test.go::TestACheckThatFails`

**FR-107 The list follows the releases.** When a release has changed, the
catalogue command shall fetch and check only the files that the catalogue does
not yet name by address and checksum.
Verified by: `cmd/catalogue/before_test.go::TestNothingIsFetchedTwice`

**FR-108 A release that is not finished.** If an app's latest release holds no
package, then the catalogue command shall keep the version already listed, else
leave the app out. It shall say which.
Verified by: `cmd/catalogue/before_test.go::TestAReleaseThatIsNotFinished`

**FR-119 A release without its file is reported.** If the latest release of an app or
of InkFoundry lacks its file, then the catalogue command shall name that release in the
file given for it, so that the publishing job fails once the list is served.
Verified by: `cmd/catalogue/before_test.go::TestAReleaseWithoutItsFileIsNamed`

### 3.10 The window

**FR-110 Work has its own screen.** When an operation starts, the window shall
move to a progress screen naming the step now running, the app and the bytes
done.
Verified by: `frontend/src/screens/Progress.test.tsx`

**FR-135 One bar, one way.** While work is under way, the window shall show one bar, which
starts at nought, glides from one step to the next and never goes back, also when a copy
begins again. When work follows on other work with nothing asked in between, the window shall
carry on the same bar: from opening to the list of apps there is one. When the work went well,
the bar shall reach its end before what it led to takes its place. If the work fails, then the
window shall say so at once. When setup opens InkFoundry, setup shall show no bar for it.
Verified by: `internal/window/bar_test.go::TestOpeningHasOneBar`,
`internal/window/bar_test.go::TestTheBarNeverGoesBack`,
`frontend/src/screens/Progress.test.tsx`

**FR-129 The step under way stays in sight.** While the steps are more than the window can
show, the window shall scroll to each one as its turn comes and keep the title, the bar and
the bytes in view. When the user scrolls, it shall leave the list alone for 2.5 seconds,
then go back to the step under way.
Verified by: `frontend/src/useFollow.test.tsx`

**FR-111 Every path ends in a verdict.** When an operation ends, the window shall
say what was done, what was not and what to do next, with each app named.
Verified by: `internal/application/verdict_test.go::TestEveryEnding`

**FR-112 The log.** The log shall record each step as it happens in one file,
flushed at each line; a failure's verdict shall name that file.
Verified by: `internal/infrastructure/steplog/steplog_test.go::TestEachLineIsKept`

**FR-113 Closing during work.** If the user closes the window while the tablet's
interface is being changed, then the window shall ask them to wait and stay
open.
Verified by: `internal/application/closing_test.go::TestClosingDuringPreparation`

**FR-114 About.** The window shall offer About, with the version, the licence, the
libraries used directly and credit to the authors of xovi, AppLoad and remagic,
plus the donation button the other apps' sites carry. That InkFoundry is not made or
endorsed by reMarkable shall stand under its title and stay in view.
Verified by: `frontend/src/screens/About.test.tsx`

**FR-115 What is only read reads itself.** While About, the licence or a verdict is longer
than the window can show, the window shall hold it still for 5 seconds, then move it slowly
to its end and back. The title of each shall stay where it is from the first movement to the last;
only what is under it shall move. When the user scrolls,
presses a key or clicks, it shall stay still for 2.5 seconds, then go on from there.
Verified by: `frontend/src/useAutoScroll.test.tsx`; the title that stays still by hand

**FR-116 The version in view.** The window shall show on every screen the version that
runs, whether it is the latest and a button "Check for updates". When that button is
pressed, the window shall look for a newer InkFoundry and for newer versions of the apps
on the tablet, then say what came of both. While a newer InkFoundry is known, a button
beside its version shall update to it.
Verified by: `internal/window/update_test.go::TestCheckingForUpdates`,
`internal/window/update_test.go::TestUpdatingFromAnyScreen`,
`internal/window/refresh_test.go::TestACheckElsewhere`

**FR-139 Its own newest version.** Whenever the window fetches the catalogue, it shall also ask
GitHub for InkFoundry's own latest release and offer whichever of the two is newer. A release that
lacks its setup program shall be passed over. If GitHub does not answer within 3 seconds, then the
window shall say that it could not check for a newer version, never that this one is the latest;
the apps shall be compared as before.
Verified by: `internal/application/newest_test.go::TestTheNewestInkFoundry`,
`internal/infrastructure/web/releases_test.go::TestTheNewestRelease`,
`internal/window/update_test.go::TestANewestReleaseNobodyCouldName`

**FR-120 A check with no tablet.** If a check is asked for before the apps on the tablet
are known, then the window shall say that the apps are checked once it is connected.
Verified by: `internal/window/refresh_test.go::TestACheckWithNoTablet`

**FR-117 A check that fails.** If the check cannot reach the catalogue, then the window
shall say that it could not check, never that the version is the latest.
Verified by: `internal/window/update_test.go::TestCheckingForUpdates`

**FR-118 No update in the middle of work.** While work on the tablet is under way,
InkFoundry shall refuse to update itself and say why.
Verified by: `internal/window/update_test.go::TestNoUpdateInTheMiddleOfWork`

### 3.11 Setup

**FR-121 One reading decides.** When setup starts, it shall read once which InkFoundry
Windows lists and offer what follows from that: to install, to update, to go back to an
older version or to manage the one that is there. When Windows was asked to uninstall,
it shall offer that alone. A version it cannot read is offered an install.
Verified by: `internal/domain/setup_test.go::TestEverySetupRoute`

**FR-122 Install.** When the user presses the button that puts a version on the computer,
setup shall put InkFoundry in the Windows account's own program folder, keep a copy of
itself there, list InkFoundry in Windows with that version, then make the shortcuts that
are ticked and remove the others. The boxes shall open on what is already there; a first
install offers the Start menu ticked and the desktop not.
Verified by: `internal/application/setup_test.go::TestInstalling`,
`internal/window/setup_test.go::TestAFirstInstall`,
`internal/infrastructure/setup/setup_windows_test.go::TestInstallingAndUninstalling`

**FR-123 Manage.** While the listed version is the one setup carries, setup shall offer to
repair it, to uninstall it and to change its shortcuts, where a box acts at once. If a
shortcut cannot be changed, then its box shall go back and the page shall say so.
Verified by: `internal/window/setup_test.go::TestManaging`

**FR-124 A setup that InkFoundry outran.** While the copy of setup that InkFoundry keeps is
older than InkFoundry itself, it shall offer the page with the newest setup in place of a
repair, since its own InkFoundry is older.
Verified by: `internal/window/setup_test.go::TestASetupThatInkFoundryOutran`

**FR-125 InkFoundry is asked to close.** While an InkFoundry is open, setup shall change no
file. When the user agrees, it shall ask InkFoundry to close as a click on its window's X
does. If InkFoundry is still open after 15 seconds, then setup shall say so and leave it
open, never end it: it may be changing the tablet (FR-113).
Verified by: `internal/window/setup_test.go::TestInkFoundryIsAskedToClose`,
`internal/infrastructure/setup/process_windows_test.go::TestAskingToClose`

**FR-126 Uninstall.** When the user confirms, setup shall delete InkFoundry's own files, its
shortcuts and its entry in Windows, then its folder if nothing else is in it. What it knows
of the tablet shall stay unless the user ticks the box that deletes it.
Verified by: `internal/application/setup_test.go::TestRemoving`,
`internal/window/setup_test.go::TestUninstalling`,
`internal/infrastructure/setup/setup_windows_test.go::TestNobodyElsesFileGoes`,
`internal/infrastructure/setup/process_windows_test.go::TestSetupsOwnFileGoes`

**FR-127 Windows lists the version that runs.** When the installed InkFoundry starts and
Windows lists another version, InkFoundry shall correct the entry. A copy that stands
elsewhere shall change nothing.
Verified by: `internal/infrastructure/setup/setup_windows_test.go::TestWhatWindowsLists`

**FR-128 A setup that fails.** If a step fails, then setup shall stop there, say what failed,
name its log and offer to begin again. Shortcuts that cannot be made do not undo an install:
the verdict says where InkFoundry is instead.
Verified by: `internal/application/setup_test.go::TestSetupThatFails`,
`internal/window/setup_test.go::TestEverySetupFailureIsSaid`

## 4. Non-functional requirements

**NFR-SAFE-001 Room to go back.** For each step of the preparation there shall be
a test that fails it and finds the stock interface restored: 100% of steps.

**NFR-SEC-001 Nothing open.** InkFoundry shall listen on no network port, measured
with `netstat` during an install.

**NFR-SEC-002 Limits on what is fetched.** The catalogue shall be refused above
1 MiB; a package shall be refused above the size the catalogue states.

**NFR-PRIV-001 Who is told what.** InkFoundry shall contact only the catalogue's
host, GitHub for its own latest release, the hosts of the packages and preparation files, the place services when
a place is asked for and the tablet. While it looks for a tablet (FR-034) it also asks the
addresses of the computer's own networks. It sends no account, name or usage figure.

**NFR-PRIV-002 The log is clean.** The log shall hold no password, private key or
place.

**NFR-USER-001 Per user.** Neither InkFoundry nor setup shall ask for administrator
rights. On Windows InkFoundry shall write only under `%LOCALAPPDATA%\InkFoundry`, its own file and the copy of setup
beside it when the user asked for an update (FR-089) and its version in Windows (FR-127). Setup shall
write only what section 5 lists.

**NFR-SPEED-001 The window.** The window shall show its first screen within
2 seconds of starting at the 95th percentile over 20 starts, whether or not a
tablet or the internet answers.

**NFR-SPEED-002 Finding.** FR-034 shall finish within 10 seconds on one network of
254 addresses.

**NFR-SIZE-001 Small.** InkFoundry and its setup shall each be no larger than 30 MB.

**NFR-KEYS-001 Keyboard.** Every action shall be reachable by keyboard in the
house model: a neutral start, a ring on controls only and Enter to activate.

**NFR-LOOK-001 The look.** The colours shall come from InkFoundry's own icon,
brass and deep teal, in light and dark, with text at a contrast of at least 4.5
to 1.

**NFR-COVER-001 Coverage.** Tests shall cover 100% of the domain and application
layers and of the window's conversation.

**What InkFoundry does not claim:** the catalogue is protected by HTTPS and is not
signed, so whoever controlled its site could change it. The preparation files are
community projects, not reMarkable's.

## 5. Data

| What | Where | Kept |
|---|---|---|
| This computer's private key, encrypted | `%LOCALAPPDATA%\InkFoundry\key` | until forgotten |
| Known tablets: identity, last address, software prepared for | `%LOCALAPPDATA%\InkFoundry\tablets.json` | until forgotten |
| Downloads | `%LOCALAPPDATA%\InkFoundry\downloads` | deleted when the operation ends |
| The log | `%LOCALAPPDATA%\InkFoundry\InkFoundry.log` | about the last 1 MiB |
| What the window itself keeps, such as light or dark | `%LOCALAPPDATA%\InkFoundry\window` | until uninstalled with the box ticked |
| The program and the copy of setup | `%LOCALAPPDATA%\Programs\InkFoundry` | until uninstalled |
| The entry in Windows' list of installed apps | `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\InkFoundry` | until uninstalled |
| Shortcuts | the account's Start menu and desktop | until uninstalled or cleared |
| Setup's log and its window's files | `%TEMP%\InkFoundrySetup` | until Windows or the user clears it |

On macOS what stands under `%LOCALAPPDATA%\InkFoundry` is in `~/Library/Application Support/InkFoundry`,
the secret that opens the key is in the login keychain and there is no setup. In the Flatpak it is in
`~/.var/app/dev.paperdev.inkfoundry/config/InkFoundry`, with the secret in the desktop's keyring.

## 6. Risks

| Risk | Answer |
|---|---|
| The tablet's interface does not start after the preparation | FR-045 to FR-048; the method is tried against stand-ins first |
| A reMarkable update breaks xovi | FR-042 and FR-049; a new preparation set is published only after a trial |
| The user loses documents to developer mode | FR-003 and FR-004 |
| Windows warns about a program it does not know | the site shows what the warning looks like and the file's checksum |

## 7. Open questions

| No. | Question | Owner | Due |
|---|---|---|---|
| Q4 | What does a freshly reset tablet do on its first preparation? It cannot be tried on Oliver's tablet without erasing it. | Oliver | before InkFoundry is offered to others |

Answered on a Paper Pro with software 3.29.1.0 and AppLoad 0.6.0, 2026-12-28:

- **Q1 Copying:** 64 MB went at about 24 MB/s over the cable and 4 MB/s over
  Wi-Fi, three times each. The 14 apps are 11 to 128 MB.
- **Q2 AppLoad's list:** an AppLoad that is open shows a new app only after its
  Reload button, so the verdict of an install says so (FR-111).
- **Q3 The swap:** it took 0.14 seconds. A copy cut off halfway left the
  installed app as it was; a swap whose connection was cut was carried through.

## 8. What this asks of the other repositories

- **Each app:** a package attached to its release. No app code changes.
- **reMarkablePro-common:** InkBoard's place lookup moves there from InkBoard,
  since two programs then need it; InkFoundry carries the autostart from there.
- **InkBoard:** uses the moved lookup.
- **paperdev.ink:** serves the catalogue and offers InkFoundry. The apps' install
  pages point to it once it is released.

## 9. Order of work

1. Approval of this document: given 2026-12-28.
2. Drawings of every screen, light and dark: approved 2026-12-28.
3. The domain and application layers, proved against a stand-in tablet: done
   2026-12-28.
4. SSH, downloads and the key store, then the questions of section 7 on the real
   tablet: done 2026-12-28. The preparation itself has not yet run
   on a tablet.
5. The window: done 2026-12-28.
6. Packages for the 16 apps, the catalogue, the site and the first release. Made on
   2026-12-28: the packages of all 16 apps, built from their release tags, plus the
   commands, the documents and the site.
