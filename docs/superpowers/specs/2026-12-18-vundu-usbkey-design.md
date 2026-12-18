# Vundu_USBKey design (approved by the owner, 2026-12-18)

## Why
A home passkey key for people with memory problems. Any ordinary USB stick becomes the key:
plug it in, unlock with a 4-digit PIN or by clicking your own Mandelbrot picture, then sign in
to sites and apps (e.g. Vundu Docker Studio) with passkeys instead of passwords.
Owner uses Linux. Home use only. MIT licence.

## Goals
- Works with a plain FAT32 stick (no special hardware).
- Appears to the computer as a normal USB passkey (FIDO2/WebAuthn) while the stick is in.
- 4-digit PIN or Mandelbrot-picture unlock; every sign-in shows the site name and its own Mandelbrot picture with Yes/No.
- Algorithms: ES256 (what sites use today) and ML-DSA-44/65/87 (COSE -48/-49/-50) for sites that offer it.
- Anyone can clone the repo, build, run one script, and have a key.

## Non-goals / anti-goals
- No enterprise or theft-grade security (a 4-digit PIN can be guessed offline by someone holding a copy of the vault). Said plainly in the README.
- Linux only for now. No touching the owner's ImageKey project; no AGPL code (this repo stays MIT).

## Approaches considered
1. **Go, fork Virtual FIDO (MIT) + CIRCL for ML-DSA, uhid transport, zenity windows.** Chosen: reuses a working CTAP2 stack; uhid needs no kernel module and no password prompt once a udev rule is installed.
2. Same but USB/IP transport: needs `vhci-hcd` and `sudo usbip attach` every plug-in. Rejected.
3. Write CTAP2 from scratch (Python/Rust). Rejected: weeks of work for nothing new.

## Parts
- `internal/vfido/*` vendored Virtual FIDO (MIT) with ML-DSA added and the uhid transport instead of USB/IP.
- `internal/uhid` /dev/uhid HID device. `internal/mandel` picture maker. `internal/ui` zenity windows.
- `internal/stick` finds the mounted stick (label `VUNDU`), reads config, unlocks the vault.
- `cmd/vundu-usbkey`: `init`, `run`, `watch`, `version`.
- `scripts/`: `format-stick.sh`, `install.sh` (udev rule, binary, systemd user service).
