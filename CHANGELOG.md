# Changelog

All notable changes. Versions follow 0.0.x while the project is young.

## 0.0.2 - 2026-12-18

Tested on a real 32GB USB stick (SanDisk Cruzer Blade) in Google Chrome on Ubuntu 26.04 LTS.

- **Starts by itself.** The install script now turns on a background helper
  (`vundu-usbkey.service`, a systemd user service) that opens the PIN window whenever the
  stick is plugged in. No terminal command is needed. The service now waits for the desktop
  (`PartOf`/`After` `graphical-session.target`) and restarts only on failure.
- `scripts/install.sh`: finds Go in the usual places, applies the `/dev/uhid` permission rule
  straight away (with a fallback), and enables and starts the service.
- New `scripts/uninstall.sh` (leaves the stick alone).
- **README** rewritten in full: how it works, quick start, a `systemctl` section, making another
  stick, using it with sites, security limits, tested vs not tested, troubleshooting, credits.
  Screenshots of the real sign-in, PIN and picture windows are in `docs/images/`.
- **Project map** made with Floorplan: `docs/floorplan.html` (one file, opens in any browser).
- Version number moved to 0.0.2 (`VERSION`, `vundu-usbkey version`).

## 0.0.1 - 2026-12-18

First release. Linux only.

- Any USB stick (FAT32, label `VUNDU`) becomes a passkey key: sites and apps see a normal USB
  FIDO2/WebAuthn security key while the stick is plugged in.
- Unlock with a 4-digit PIN (big on-screen keypad) or by clicking your own three Mandelbrot pictures.
- Every sign-in or sign-up shows the site's domain and its own Mandelbrot picture with Yes/No;
  no answer in 60 seconds counts as No.
- Algorithms: ES256 and ML-DSA-44/65/87 (used when the site lists them first).
- 5 wrong tries lock the window until the stick is replugged.
- Vault is encrypted (scrypt + AES-GCM) and written safely, so pulling the stick mid-write cannot corrupt it.
- Commands: `init`, `run`, `watch`, `list`, `remove`, `version`.
- `scripts/format-stick.sh` (erases and prepares a stick, with confirmation) and `scripts/install.sh`
  (build, udev rule, background service).
- Built on Virtual FIDO (MIT) and Cloudflare CIRCL (BSD-3-Clause); see THIRD_PARTY_NOTICES.md.
