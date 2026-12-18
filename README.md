<p align="center">
  <img src="docs/images/signin-window.png" alt="The Vundu_USBKey sign-in window: the site name, its own Mandelbrot picture, and big Yes and No buttons" width="300">
</p>

# Vundu_USBKey       [![Ask DeepWiki](https://deepwiki.com/badge.svg)](https://deepwiki.com/MindFarter/Vundu_USBKey)

**Turn any ordinary USB stick into a passkey key.** Plug it in, unlock it with a 4-digit PIN (or by clicking your own pictures), and websites and apps let you in with a passkey. No passwords to remember.

Version **0.0.2** · MIT licence · Linux · [Changelog](CHANGELOG.md) · [Interactive project map](docs/floorplan.html) · Made by [MindFarter](https://github.com/MindFarter)

Made for people who find passwords hard: memory problems, older people, anyone who just wants to plug something in and be signed in. It is meant for **use at home**, on your own computer.

> **Tested on real hardware.** Built and tested with a real 32GB SanDisk Cruzer Blade USB stick on Ubuntu 26.04 LTS with Google Chrome. A passkey was created on the stick, signing in worked with the stick in, failed with the stick out, and worked again when the stick was plugged back in. The background helper that opens the PIN window by itself was tested the same way. Details in [What was tested](#what-was-tested).

---

## Contents

1. [How it works](#how-it-works)
2. [What you see](#what-you-see)
3. [What you need](#what-you-need)
4. [Quick start](#quick-start)
5. [Starting by itself (systemctl)](#starting-by-itself-systemctl)
6. [Making another stick](#making-another-stick)
7. [Using it with websites and apps](#using-it-with-websites-and-apps)
8. [Commands](#commands)
9. [Security: what it does and does not protect](#security-what-it-does-and-does-not-protect)
10. [Algorithms](#algorithms)
11. [What was tested](#what-was-tested)
12. [Troubleshooting](#troubleshooting)
13. [How the project is built](#how-the-project-is-built)
14. [Credits and licence](#credits-and-licence)

---

## How it works

A normal USB stick is just a disk. It has no little computer inside that can pretend to be a security key. So Vundu_USBKey splits the job in two:

| Part | Where it lives | What it does |
|---|---|---|
| **The vault** | On the stick (`vundu/vault.bin`) | Your passkeys, in one encrypted file. Without the stick there are no passkeys. |
| **The program** | On your computer (`~/.local/bin/vundu-usbkey`) | Notices the stick, asks for your PIN, and then makes your computer believe a real USB security key is plugged in. |

```
  plug in the stick
        │
        ▼
  background helper notices a stick named VUNDU
        │
        ▼
  PIN pad (or picture grids) opens by itself ──► wrong 5 times: locked until you replug
        │ right PIN
        ▼
  vault opens, a "virtual USB security key" appears
        │
        ▼
  a website asks for your passkey ──► window: site name + its own Mandelbrot picture ──► Yes / No
        │ Yes                                                              (no answer in 60 s = No)
        ▼
  the key signs the answer, the site lets you in
        │
  pull the stick out ──► the virtual key disappears
```

The computer sees a standard **FIDO2 / WebAuthn** security key, so anything that supports security keys works with it, with nothing extra to install in the browser.

**Why the Mandelbrot pictures?** Recognising a familiar picture is much easier than remembering a password. Every site gets its own picture, made from its name. A fake site with a look-alike name (`g00gle.com` instead of `google.com`) gets a completely different picture, so you notice. The picture is made from the site's real domain, not from the name the site gives itself.

## What you see

| Sign in | PIN pad | Picture unlock |
|---|---|---|
| <img src="docs/images/signin-window.png" width="220" alt="Sign-in window"> | <img src="docs/images/pin-window.png" width="220" alt="PIN pad"> | <img src="docs/images/picture-window.png" width="260" alt="Grid of Mandelbrot pictures to click"> |
| The site and its own picture, with Yes and No. | Big buttons. It shows how many tries are left. | Click your own picture in three grids in a row. |

These are real pictures of the program's own windows (the pictures in the example are for a made-up site, `example.com`).

**Two ways to unlock the stick** (you choose when you set it up):

- **PIN:** four digits, typed on the big on-screen keypad (or your keyboard).
- **Pictures:** three grids of nine Mandelbrot pictures. You click *your* picture in each grid. The pictures stay the same, but their positions are shuffled every time, so you remember the picture, not a place. The pictures are unique to your stick.

## What you need

- **Linux** with a desktop (developed on Ubuntu 26.04, GNOME). Windows and Mac are not supported yet.
- **A USB stick.** Any size. It will be **erased** when you set it up.
- **Go** (to build the program): <https://go.dev/dl/>
- **python3 with Tk**, which draws the windows: `sudo apt install python3-tk`
- **A browser or app that supports security keys.** Chrome was tested.
- `sudo` once, during install.

## Quick start

**1. Get the code and install** (from a normal terminal, not an editor's "run" button, because it asks for your password):

```bash
git clone https://github.com/MindFarter/Vundu_USBKey.git
cd Vundu_USBKey
./scripts/install.sh
```

The install script:

- builds the program and puts it in `~/.local/bin/vundu-usbkey`;
- installs a small permission rule (`/etc/udev/rules.d/70-vundu-usbkey.rules`) so your user may create the virtual key. This is why it asks for `sudo` once;
- starts a **background helper** that opens the PIN window whenever the stick is plugged in (see [Starting by itself](#starting-by-itself-systemctl)).

**2. Prepare a stick.** This **erases it**. Find its name with `lsblk` first (it is the removable one, for example `/dev/sdb`):

```bash
lsblk
./scripts/format-stick.sh /dev/sdb
```

The script shows the device and makes you type its name before it does anything. It refuses a device that is not removable or that holds your system. It makes a FAT32 stick labelled `VUNDU`. When it says "Done", unplug the stick and plug it back in.

**3. Set your PIN (once per stick):**

```bash
~/.local/bin/vundu-usbkey init                 # choose a 4-digit PIN, typed twice
~/.local/bin/vundu-usbkey init --method image  # or: choose pictures instead
```

**4. Use it.** From now on, just plug the stick in. The PIN window opens by itself. Unlock it, then sign in to a site and choose **security key** when your browser asks. There is no command to type.

> If `vundu-usbkey` is "command not found" in your terminal, log out and in once (so `~/.local/bin` is on your path), or use the full path as above.

## Starting by itself (systemctl)

This is the part to remember. The helper that waits for your stick is a **user service** called `vundu-usbkey.service`. The install script turns it on, so it starts whenever you log in to your desktop and you never have to type anything. These are the commands for looking after it. They are all for **your user**, so they use `--user` and **no `sudo`**:

```bash
systemctl --user status  vundu-usbkey.service   # is it running?
systemctl --user start   vundu-usbkey.service   # start it now
systemctl --user stop    vundu-usbkey.service   # stop it (the key stops working)
systemctl --user restart vundu-usbkey.service   # after updating the program
systemctl --user enable  vundu-usbkey.service   # start at every login
systemctl --user disable vundu-usbkey.service   # do not start at login
journalctl --user -u vundu-usbkey.service -n 30 # last 30 lines of what it said
```

Things worth knowing:

- **Only one key at a time.** If you run `vundu-usbkey run` by hand while the service is running, you get two PIN windows and two virtual keys. Stop the service first (or just use the service).
- **After you rebuild or update the program**, run `systemctl --user restart vundu-usbkey.service`, because the running copy is the old one. Re-running `./scripts/install.sh` does this for you.
- **Remember the `s`.** It is `systemctl`, not `ystemctl`.
- The service runs the command `vundu-usbkey watch`. It never opens a window until a stick named `VUNDU` that has been set up is plugged in.
- To remove everything: `./scripts/uninstall.sh`. It leaves your stick alone.

## Making another stick

Every stick is independent, with its own PIN and its own passkeys. To make another one (for another person, or a spare):

1. Plug in the new stick and find its name: `lsblk`.
2. **Erase and prepare it:** `./scripts/format-stick.sh /dev/sdX` (use *its* name, and double-check, because it erases the stick).
3. Unplug and replug it.
4. `~/.local/bin/vundu-usbkey init` and choose a PIN (or `--method image`).

That is all. You do **not** need to run `install.sh` again. The program on the computer is shared by every stick. Anyone can do the same on their own Linux computer by cloning this repository.

A second person using the same computer just needs their own stick. Only one stick is used at a time.

**Spare copy:** the vault is the folder `vundu/` on the stick (`config.json` and `vault.bin`). It is encrypted. Copying that folder to another stick labelled `VUNDU` should give you a spare with the same PIN. I have not tested this yet.

**Forgot the PIN?** There is no recovery. That is what makes it safe, and it also means the passkeys on that stick are gone. You would format the stick and register again on each site (use the site's other sign-in method first).

## Using it with websites and apps

1. Make sure the stick is in and **unlocked** (you typed your PIN).
2. On a site's "add a passkey / security key" page, create one. When the browser asks where to save it, **choose "security key"** (or "USB security key"), not "this device" and not a Google or Apple account.
3. My window opens showing the site name and its picture. Click **Yes**.
4. To sign in later, the site asks again, you click **Yes** again.

A good place to try it first is <https://webauthn.io>.

**Vundu Docker Studio** and other apps with passkey sign-in should work the same way, as they use the ordinary browser passkey system. Passkeys are tied to the exact address, so use `http://localhost:3000` (or your HTTPS address) consistently. *Not yet tested with Vundu Docker Studio.*

**Chrome keeps offering your Google account?** That means Chrome could not find the key. See [Troubleshooting](#troubleshooting).

## Commands

```
vundu-usbkey init [--method pin|image] [--mount DIR]   set up the stick (first time only; never overwrites a vault)
vundu-usbkey run [--mount DIR]                         unlock now and act as a key until unplugged
vundu-usbkey watch                                     do "run" automatically whenever the stick is plugged in (the service uses this)
vundu-usbkey list [--mount DIR]                        show the saved passkeys (asks for your PIN)
vundu-usbkey remove N [--mount DIR]                    delete saved passkey number N from `list`
vundu-usbkey version
```

`VUNDU_STICK=/some/folder` makes the program use a folder instead of looking for a stick (handy for testing). `VUNDU_DEBUG=1` prints the detailed protocol log, which can include site names. It is off by default.

## Security: what it does and does not protect

Vundu_USBKey is built for **home use**. It is deliberately simple, and it is **not enterprise or theft-grade security**. Please read this section once.

**What it protects well**

- Phishing. A passkey only works for the real site it was made for, and the picture changes for a look-alike address.
- Remote attackers. Nobody on the internet can use the key. It only exists while your stick is in your computer, and each sign-in needs your Yes.
- Casual use. Someone at your computer without the stick, or with the stick but not the PIN, cannot sign in.

**What it does not protect against**

- **Someone who steals the stick and works on it at leisure.** A real hardware security key counts wrong PINs and locks itself. A plain USB stick cannot, so a thief could copy `vault.bin` and try all 10,000 four-digit PINs on their own computer in a short time. The picture unlock has 9×9×9 = 729 combinations, which is even fewer. If this matters to you, use a bigger secret or a dedicated hardware key. Keep the stick somewhere safe, as you would a house key.
- **Malware already on your computer.** While the stick is unlocked, a program running as you could ask the key to sign.
- **Losing the stick.** If you have no spare and no other way into a site, you are locked out. Keep a second sign-in method on important accounts.

**How the vault is protected:** the passkey list is encrypted with AES-256-GCM, using a random key that is itself locked with a key made from your PIN or pictures by scrypt (N=32768, r=8, p=1). The vault file is written to a temporary file, flushed, then renamed, so pulling the stick out in the middle of a save cannot leave a half-written vault. Five wrong tries in a row close the window until you replug the stick (this limit is in the program, not the stick).

**User verification:** the key tells websites that the person was verified, because unlocking the stick with the PIN or pictures *is* the verification. That lets sites that require it (such as Chrome with "user verification required") work without the key's own PIN prompt.

## Algorithms

| Algorithm | Used when |
|---|---|
| **ES256** (ECDSA P-256) | Almost every site today. |
| **ML-DSA-44 / 65 / 87** (FIPS 204, post-quantum; COSE IDs -48 / -49 / -50) | A site lists it **before** other choices in its request. |

A site asks for a list of algorithms, best first. The key takes the **first one it supports**, so a site that already offers ML-DSA gets ML-DSA, and every other site gets ES256. Browsers and sites mostly do not offer ML-DSA yet, so today you will almost always see ES256.

ML-DSA keys are stored as small 32-byte seeds. ML-DSA passkeys use "none" attestation, because no certificate format exists for them yet. The ML-DSA maths comes from [Cloudflare CIRCL](https://github.com/cloudflare/circl).

## What was tested

**On real hardware** (SanDisk Cruzer Blade 32GB, Ubuntu 26.04 LTS, Google Chrome):

- formatting the stick, `init` with a 4-digit PIN, unlock;
- creating a passkey on the stick with a passkey test website, choosing "security key";
- signing in with the stick in: worked;
- signing in with the stick out: did not work, as it should;
- plugging the stick back in: the background helper opened the PIN window by itself, and signing in worked again;
- the vault on the stick grew when the passkey was saved (it really is stored on the stick).

**By automated tests only** (`go test ./...`, no hardware): ML-DSA-44/65/87 signing and key storage; registering with an ML-DSA-first site and signing in with the registered key; refusing algorithms the key does not support; wrong-PIN limits; never overwriting an existing vault; Mandelbrot pictures being repeatable and different for look-alike names.

**Not tested yet:** ML-DSA with a real site (browsers do not offer it yet), the picture unlock on real hardware, Vundu Docker Studio, Firefox, snap-packaged browsers, other Linux distributions, copying the vault to a second stick.

## Troubleshooting

**Chrome offers my Google account / "save passkey" instead of the key.**
Chrome could not find the virtual key, so it fell back to its own passkey storage. Check, in order:

```bash
systemctl --user status vundu-usbkey.service   # should say "active (running)"
ls -l /dev/uhid                                # should say "crw-rw---- 1 root plugdev"
id -nG | grep plugdev                          # you must be in the plugdev group
```

If `/dev/uhid` says `root root`, the permission rule has not been applied. Run `sudo udevadm trigger --name-match=uhid --action=add`, or as a stop-gap `sudo chgrp plugdev /dev/uhid && sudo chmod 660 /dev/uhid`. If you only just joined `plugdev`, log out and in. The key must also be **unlocked** (PIN typed) before you open the site.

**No PIN window when I plug the stick in.**
Is the stick labelled `VUNDU` (`lsblk -o NAME,LABEL`) and has it been through `init`? Is the service running (above)? Read `journalctl --user -u vundu-usbkey.service -n 30`.

**"cannot open /dev/uhid (run scripts/install.sh once)".** Same permission fix as above.

**"python3 with Tk is needed".** `sudo apt install python3-tk`.

**Two PIN windows.** The service and a hand-started `vundu-usbkey run` are both running. Press `Ctrl+C` in the terminal that is running `run`.

**The window did not appear on screen.** The windows need a desktop. The service starts with your graphical session; it will not work from a plain text login or over SSH.

**Snap-packaged browsers (Firefox, Chromium from the Snap store).** They may not be allowed to talk to USB security keys. Google Chrome (the `.deb`) was the one tested.

## How the project is built

An **interactive map** of the whole project, with every part and file described in plain words and a guided "plug in and sign in" walkthrough, is in **[docs/floorplan.html](docs/floorplan.html)**. Download it and open it in a browser. It is made with the Floorplan tool.

```
Vundu_USBKey/
├── cmd/vundu-usbkey/        the program: init, run, watch, list, remove, version
├── internal/
│   ├── server/              unlock + act as the key until the stick is pulled out
│   ├── stick/               find the stick, config, the encrypted vault, safe saving
│   ├── ui/                  the windows (ui.go starts them, ui.py draws them with Tk)
│   ├── mandel/              the Mandelbrot picture maker
│   ├── uhid/                the virtual USB key, through Linux /dev/uhid
│   └── vfido/               the passkey engine, a modified copy of Virtual FIDO
│       ├── ctap/            "create a passkey", "sign in", "what can you do"
│       ├── ctap_hid/        USB packets
│       ├── u2f/             the older first-generation key protocol
│       ├── cose/, crypto/   keys and signatures, including ML-DSA
│       └── identities/, fido_client/, webauthn/   the saved passkey list
├── scripts/                 install.sh, uninstall.sh, format-stick.sh
├── packaging/               the udev permission rule and the systemd user service
├── docs/                    the project map, screenshots, design and plan
├── CHANGELOG.md · LICENSE · THIRD_PARTY_NOTICES.md · VERSION
```

**How a sign-in travels through it:** the browser talks USB to the virtual key (`uhid`), which cuts it into packets (`ctap_hid`), which the passkey commands (`ctap`) answer. To answer, they ask the key service (`server`) for your approval. That draws the site's picture (`mandel`) in the sign-in window (`ui`). Your Yes makes the engine sign with the stored private key (`cose`/`crypto`), and the vault on the stick (`stick`) is updated if needed.

**Why a virtual device?** A USB stick has no processor you can program. The program on the computer creates a virtual USB security key through Linux's `uhid` (no kernel module and no root once the permission rule is installed), and the stick is only the locked storage and the "key" you carry around.

**Build and test it yourself:**

```bash
go build ./...
go vet ./...
go test ./...
```

The windows can be tried without a stick: `python3 internal/ui/ui.py pin --tries 5`.

**Decisions made, and why**

- *Linux `uhid` rather than USB/IP:* no kernel module, no `sudo` on every plug-in.
- *Fork Virtual FIDO rather than write the passkey protocol from scratch:* it already speaks the protocol correctly. This project adds ML-DSA, the stick, the windows and the pictures. See [internal/vfido/NOTICE.md](internal/vfido/NOTICE.md) for the exact list of changes.
- *Tk through python3 for the windows:* big buttons, images, a countdown and no extra Go libraries or build steps.
- *The VID/PID `1209:7A00` is a placeholder I picked for the virtual device, not an officially allocated ID.*

The design and plan are in [docs/superpowers/specs/](docs/superpowers/specs/) and [docs/superpowers/plans/](docs/superpowers/plans/).

## Credits and licence

**Vundu_USBKey is MIT licensed** (see [LICENSE](LICENSE)). Copyright (c) 2026 MindFarter.

It stands on two projects, and full credit goes to them:

- **[Virtual FIDO](https://github.com/bulwarkid/virtual-fido)** by BulwarkID (MIT). The passkey engine in `internal/vfido/` is a modified copy of it. It speaks the FIDO2/WebAuthn and U2F protocols, handles the USB messages, and stores credentials. Thank you.
- **[Cloudflare CIRCL](https://github.com/cloudflare/circl)** (BSD-3-Clause). It provides the ML-DSA-44/65/87 signatures.

Also used: [fxamacker/cbor](https://github.com/fxamacker/cbor) (MIT) and `golang.org/x/crypto` (BSD-3-Clause). Full licence texts are in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

This project is separate from, and shares no code with, [ImageKey](https://github.com/MindFarter/ImageKey) (which is AGPL-3.0, being built on Pico FIDO). ImageKey is the hardware-key sibling with a built-in screen. Vundu_USBKey turns a plain stick into a key instead.

Questions, problems and ideas are welcome as GitHub issues.
