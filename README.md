# <img width="128" height="128" alt="The InkFoundry icon" src="docs/inkfoundry-512.png" /> InkFoundry

Your gateway to the PaperDev ecosystem.

> **Commercial licences available.** InkFoundry is free and open source under
> GPL-3.0. If those terms do not suit what you are building, such as a
> closed-source product, a commercial licence can be bought from me
> separately. It covers my own code; third-party libraries keep their own
> licences. See
> [commercial licensing](https://ernster.dev/commercial-licensing.html).

---

InkFoundry is a program for Windows, macOS and Linux that puts the [PaperDev apps](https://paperdev.ink/)
on a reMarkable Paper Pro. It guides you through the first connection, by cable or over Wi-Fi,
asks for the tablet's password once, prepares the tablet, installs the apps you
tick and updates them over Wi-Fi.

Site: [ernster.dev/InkFoundry](https://ernster.dev/InkFoundry/)

![The list of apps, each with a check box, its icon and its size](docs/inkfoundry-apps-dark.png)

## Who it is for

- Anyone with a reMarkable Paper Pro and a computer with Windows, macOS or Linux who wants the
  apps without building them. Only Linux needs a command, to install InkFoundry itself.
- Anyone who already prepared a tablet by hand. What is there is accepted as it is.

## Who it is not for

- Owners of any other reMarkable tablet: it refuses to change one.
- Anyone with an Intel Mac: the download for macOS is for Apple Silicon.
- Anyone who does not want developer mode: the apps need it and turning it on
  **erases the tablet**. InkFoundry shows how to back up first.

## What it does

- **Guides.** From an untouched tablet to the first app, with a drawing of the
  screen to look for at each step.
- **Connects.** The password is used once, over the cable or your Wi-Fi. It is never saved. The
  computer then has a key of its own, encrypted for your account.
- **Finds.** It reads the tablet's Wi-Fi address and looks for it again when it
  changes.
- **Prepares.** It installs xovi and AppLoad, two community projects the apps run
  in, after saying what will change.
- **Installs.** Every file is checked against its published SHA-256. An app is
  swapped into place whole or not at all.
- **Updates and repairs** each app. Those with a newer version are ticked already, so
  one press updates them all.
- **Checks for updates.** The top of the window shows its version, whether that is the
  latest and how many apps have an update. Check for updates looks again for both.
- **Installs like any other program.** On Windows it is for your account only: no
  administrator is asked for. Windows lists it, where it can be repaired or uninstalled.
  On macOS it is dragged to Applications. On Linux it is a Flatpak.
- **Updates itself.** When a newer InkFoundry is out, one press downloads it, checks it,
  puts it in place and opens it. On macOS and Linux it opens the download page instead.
- **Removes** one app or several at once. Notes and what the apps saved are kept unless you ask twice.
- **Says what room it takes.** The size of an app on the tablet counts what it has saved. Before an install
  it says how much room stays free; it never takes the last 100 MB. What an app writes on its first use is counted.
- **Clears what an app has saved** to free its room. The app, its notes and settings stay. The question
  says how the app gets it back and whether that needs Wi-Fi.
- **Asks where InkBoard is for**, by town or postcode, then writes its settings.
- **Finds new apps.** Check for updates names those added to the list as well.

## What it does not do

- **The preparation has not yet run on a real tablet that had neither xovi nor
  AppLoad.** Each of its steps has been tried against a stand-in, with each made
  to fail in turn.
- It prepares software 3.29 only. On another version it changes nothing and says so.
- The list of apps is protected by HTTPS and is not signed.
- It is not signed for Windows, which may therefore warn before the first run.
- It cannot put back everything: developer mode stays on. Put back removes xovi's whole folder, with
  anything you put there yourself.
- It sends no name, no account and no usage figures. GitHub, where the files are, counts how often each is
  downloaded. It contacts the list of apps, GitHub to ask for its own newest version,
  the places the files are published and your tablet. When the tablet's address has
  changed, it asks the addresses of your own network which of them is the tablet. For
  InkBoard it also sends the place you type to a lookup.

## Run it

### Windows

Download [InkFoundrySetup.exe](https://github.com/oernster/InkFoundry/releases/latest/download/InkFoundrySetup.exe)
and run it.
It puts InkFoundry in `%LOCALAPPDATA%\Programs\InkFoundry`, in the Start menu and on
the desktop if you like. It needs Windows 10 or 11 on x64 with the WebView2 runtime,
which Windows 11 includes.

If you ran an older version as the single file `InkFoundry.exe`, run the setup once: it finds
your tablet and its key where they are; the file can then be deleted.

What InkFoundry knows is in `%LOCALAPPDATA%\InkFoundry`: its key, the tablets it has met
and `InkFoundry.log`. To be rid of it, press Tablet, then Forget, which takes the key off
the tablet. Then uninstall InkFoundry in Windows' settings and tick the box that deletes
what it knows.

### macOS

Download [InkFoundry.dmg](https://github.com/oernster/InkFoundry/releases/latest/download/InkFoundry.dmg), open it and drag
InkFoundry to Applications. It needs macOS 12 or later on Apple Silicon. macOS may ask
whether InkFoundry may reach your local network, which is where the tablet is: allow it.

What InkFoundry knows is in `~/Library/Application Support/InkFoundry`; the secret that
opens its key is in your keychain. To be rid of it, press Tablet, then Forget, then delete
InkFoundry from Applications with that folder.

### Linux

Download [InkFoundry.flatpak](https://github.com/oernster/InkFoundry/releases/latest/download/InkFoundry.flatpak), then in the folder it was saved to:

```bash
flatpak install --user InkFoundry.flatpak
flatpak run dev.paperdev.inkfoundry
```

It needs a 64-bit PC, [Flatpak](https://flatpak.org/setup/) and a desktop with a keyring, such as GNOME's or
KDE's, to protect the tablet's key. The first install also fetches the GNOME runtime it uses. The same command
puts a newer version in place.

What InkFoundry knows is in `~/.var/app/dev.paperdev.inkfoundry`. To be rid of it, press Tablet, then Forget, then:

```bash
flatpak uninstall --user --delete-data dev.paperdev.inkfoundry
```

## Stack

| Part | What |
|---|---|
| Language | Go; on Windows no C compiler is needed |
| Window | Wails v2 with a React and TypeScript page |
| The tablet | SSH, from Go's own `x/crypto` library |
| Tests | Go's `testing`, Vitest, gofmt, go vet, staticcheck, eslint |
| Build | `build.ps1` and `test.ps1` in PowerShell; `builddmg.sh` for macOS, `build_flatpak.sh` for Linux |

## Build and test

```powershell
./build.ps1
```

That runs the whole gate, then writes `InkFoundrySetup.exe` to `build/bin`, with the
`InkFoundry.exe` it carries beside it. The gate alone is `./test.ps1`.

## Documents

- [REQUIREMENTS.md](REQUIREMENTS.md): every requirement with the test that verifies it.
- [ARCHITECTURE.md](ARCHITECTURE.md): the layers and the rules that tests enforce.
- [DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md): what was chosen, why and what it costs.
- [TESTING.md](TESTING.md): the gate and what the suites prove.
- [DEVELOPMENT.md](DEVELOPMENT.md): building, making packages and releasing.

## Supporting the project

InkFoundry and the apps are free and stay free. Nothing is withheld behind a
donation.

<a href="https://www.paypal.com/ncp/payment/M7XJUDDW6MMA8"><img src="docs/donate-large.png" alt="Donate to the PaperDev apps" width="120"></a>

## Licence

Distributed under the GNU General Public License v3.0; see [LICENSE](LICENSE).

A commercial licence for my own code is also available, separately from the
open-source licence: see
[commercial licensing](https://ernster.dev/commercial-licensing.html).

### Credits

Installed on the tablet, from their authors' own releases:

- **xovi** by asivery: LGPL-3.0.
- **AppLoad** and the **xovi extensions** by asivery: GPL-3.0.

A place for InkBoard is looked up at **Open-Meteo**, **postcodes.io** and
**Zippopotam.us**.

The way of preparing the tablet follows **remagic** by Maxime (MIT).

Built with **Wails** by Lea Anthony (MIT), Go's **crypto** and **sys** libraries
(BSD-3-Clause), **go-ole** by Yasuhiro Matsumoto (MIT), **go-keyring** by Zalando (MIT) and
**React** by Meta (MIT).

InkFoundry is not made or endorsed by reMarkable.
