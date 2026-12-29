# Decisions and trade-offs

The deliberate choices InkFoundry rests on: what was chosen, what it costs and why. Detail lives in
[ARCHITECTURE.md](ARCHITECTURE.md) and [REQUIREMENTS.md](REQUIREMENTS.md). What the apps themselves share is
recorded in their
[shared module](https://github.com/oernster/reMarkablePro-common/blob/main/DECISIONS-TRADEOFFS.md).

## The product

**One program for the whole visit**, from an untouched tablet to updates and removal, rather than a script for
each part. Nobody needs a terminal, Git or the source. It has to know about things that go wrong only once in a
tablet's life.

**Windows first, for one tablet.** It refuses any tablet but the reMarkable Paper Pro. A narrow promise can be
tested. It is offered for macOS and Linux from the same source: on Apple Silicon only for the one, as a Flatpak for the other.

**Developer mode is turned on by hand.** Turning it on erases the tablet, so InkFoundry shows how, begins with
backing up and will not go on until the user says it is done. It cannot check that the backup was made.

**A window that is opened when wanted.** Nothing runs in the background and nothing starts with Windows. An update
is therefore found only when somebody opens it.

**It accepts what is there.** A tablet prepared by hand is used as it is. InkFoundry then relies on work it did not
do and can only check that it runs.

**Free, with nothing held back behind a donation.** The code is GPL-3.0; a separate commercial licence covers the
author's own code only.

## Changing somebody's tablet

**Say first, then do, then say what was done.** Changes to the tablet's own software are listed before they are made
and every visit ends in a verdict naming each app. It takes more screens than a bare progress bar would.

**Whole or not at all.** An app is copied beside the old one, checked there, then swapped in. The tablet needs room
for both for a moment; a lost connection leaves the old one working.

**The stock interface has the last word.** If a step of the preparation fails, the normal reMarkable screen is put
back. The preparation is slower for it, since each start is watched before it counts.

**Only tablet software that was tried.** The preparation refuses any other version. After a reMarkable update
people wait until somebody has tried it, rather than find out for themselves.

**xovi and AppLoad at known versions.** Their files come from their authors and are held to a recorded checksum. A
newer version reaches nobody until it has been tried here.

**The tablet downloads nothing.** The computer fetches and checks every file, so the tablet needs no internet. Each
file travels twice.

**An open app is never closed.** InkFoundry names it and waits, since something may be half written in it. The user
has to walk to the tablet.

**Notes are kept unless asked for twice.** Removing an app leaves what was written and saved in it on the tablet,
where it takes room until somebody deletes it.

**What an app saved can be cleared by itself.** Freeing room never has to cost the notes. All that one app saved
for itself goes at once; articles are fetched again as they are then, not as they were read.

**Some room is always left.** No install fills the tablet: the user's documents and what the apps save need room too.
A nearly full tablet may refuse an app that would just have fitted.

**Never an older app over a newer one.** What the tablet holds stays, even when the list knows only an earlier
version.

## Reaching the tablet

**The first meeting is over the cable, else over Wi-Fi where access is on already.** The cable needs nothing typed
and the password crosses no network, so it is looked for first. Over Wi-Fi the user reads the address off the tablet;
only an address of a private network is taken. The password goes there encrypted, yet the first time nothing but
that address says that it is the tablet. After either, its identity is recorded and a stranger there is refused.

**The password once, then a key.** The password is held in memory only. The key is the computer's own, sealed for
the user's account, so another account or computer has to be introduced to the tablet afresh.

**A known tablet is looked for, never typed in.** When its address has changed, InkFoundry asks the addresses of the
computer's own networks which of them it is. A network owner may see those questions; a very large network is
searched only in part.

**A silent tablet is waited for in words.** It sleeps soon after the last touch, so after a few seconds the window
says that it waits and how to wake it. It cannot tell a sleeping tablet from one that is gone.

## The list of apps

**One published list, not one built in.** A new app or version reaches everybody without a new InkFoundry. Without
the internet nothing can be installed; removing and starting AppLoad still work.

**The list writes itself from the releases.** A job looks twice an hour, so nobody has to remember it. A release is
offered a little after it is made.

**InkFoundry asks GitHub for its own newest version.** The list alone would call an older InkFoundry the latest until
the next look. That is one more question at each start and check, which GitHub may refuse when many come from one
address; the window then says that it could not check. The apps still wait for the list, whose job checks each package.

**An unfinished release holds up nothing.** An app whose release lacks its package keeps its earlier version. The
job then fails on purpose, so that the publisher hears of it.

**Protected by HTTPS and checksums, not signed.** A damaged or swapped file is refused. Whoever controlled the
list's own site could still change it.

**A size is measured on the tablet, not taken from the list.** What an app saves as it is used can be many times the
app itself. An app that is not there has only its published size, so one that grows says so beside it. One that writes more when it is first used states
that figure too. Its publisher has to work it out and keep it right, since no package tells it.

**One list to install, update and remove.** What is ticked is what the buttons act on. Only updates start ticked, so
nothing is removed that nobody chose.

## InkFoundry on the computer

**A setup program for one Windows account.** Windows asks for no administrator and InkFoundry may replace its own
file. Each account on a computer has a copy of its own.

**Setup is InkFoundry's own page and conversation.** Both look and behave alike and are written once. Setup is
larger than a plain one, since it carries the whole program.

**Setup asks InkFoundry to close and never ends it.** It may be changing a tablet. Setup gives up rather than
force it.

**It updates itself when told to, from the setup program people download.** The user presses the button. A release
then needs one file for Windows, not a second one that only running copies fetch. The new setup hands over the
program it carries and becomes the copy that Windows opens. The cost: InkFoundry runs a program it has just
fetched, which is why its checksum is checked first.

**What it knows stands apart from the program.** The key and the tablets outlive an update, a repair and an
uninstall. Somebody who wants them gone has to say so.

**Not signed for Windows.** A certificate costs money every year for a free program. Windows may warn before the
first run.

**On macOS a signed disk image in place of a setup program.** Dragging an app to Applications is what a Mac
user expects, so nothing had to be written for it. A new version is fetched by hand, since an app that changes
itself loses its signature.

**On macOS the key opens with a secret from the keychain.** Only the key's file is InkFoundry's own. A locked or
lost keychain means giving the tablet's password again.

**On Linux a Flatpak.** One file runs on any distribution and sees none of the user's files. It brings a runtime
far larger than the program. A new version is fetched by hand, since a Flatpak cannot write to itself.

**On Linux the key opens with a secret from the desktop's keyring.** A desktop with no keyring keeps no key, which
InkFoundry says. Keeping the secret in a file beside the key would have protected nothing.

## Privacy

**No account, name or usage figure is sent.** InkFoundry asks for the list and the files. InkBoard's place
is looked up as well. Nobody learns how it is used, so faults are known only when somebody reports them.

**A plain log on the user's own computer.** It holds no password, key or place, so it can go with a report. It is
never sent by itself.

## Engineering

**The program decides and the page only draws.** Every path runs in a test without a window. Each new screen needs
work on both sides, with a test that they agree.

**Go with a web page for a window, no C code.** One language covers the tablet, the network and Windows. It relies
on the browser each system brings; on macOS and Linux the window itself needs that system's own compiler.

**A stand-in tablet that refuses what a real one would.** Every step can be made to fail, which nobody would do to
their own tablet. It proves only what is known of the real one, so the documents say what has not been tried.

**Every statement of the rules, the services and the conversations is run by a test.** What meets Windows, a tablet
or a network has tests of its own and no figure. One untested statement stops a build.

**One maker for the packages and the list.** The program that reads them also writes them, so the two cannot
disagree. Publishing needs InkFoundry's own source.
