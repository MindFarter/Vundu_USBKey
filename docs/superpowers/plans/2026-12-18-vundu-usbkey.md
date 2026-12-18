# Vundu_USBKey v0.0.1 Implementation Plan

**Goal:** a Go program that turns a FAT32 stick labelled VUNDU into a PIN/Mandelbrot-unlocked passkey device on Linux.
**Architecture:** forked Virtual FIDO CTAP2 stack, uhid transport, vault file on the stick, zenity windows.
**Tech Stack:** Go 1.27, Virtual FIDO (MIT), Cloudflare CIRCL (BSD-3), fxamacker/cbor, zenity, udev, systemd --user.
**Spec:** docs/superpowers/specs/2026-12-18-vundu-usbkey-design.md

## Global Constraints
- MIT licence; no AGPL code. Attribution to Virtual FIDO and CIRCL in README, THIRD_PARTY_NOTICES.md and source headers of forked files.
- Version 0.0.1. Project name Vundu_USBKey, binary `vundu-usbkey`.
- Do not read or modify the owner's ImageKey project.
- README may say "tested on real hardware" only after a real-stick test has actually passed.

## Review Focus
- Wrong PIN / wrong picture: retry limit, no crash, vault untouched.
- Stick pulled mid-use: device removed, daemon exits or waits again.
- Site offers only ES256 / only ML-DSA / neither: correct choice or clean "unsupported" answer.
- Approval window closed or timed out: counts as "No".
- Stick with no vault yet: `init` path, no overwrite of an existing vault.

## Tasks
1. Vendor Virtual FIDO into internal/vfido, rewrite imports, `go test ./...` passes.
2. ML-DSA in cose/crypto/ctap/identities (tests: sign/verify, COSE round trip, vault round trip, make-credential with alg -48).
3. internal/mandel (deterministic PNG per name; test: same name same bytes, different name different bytes).
4. internal/uhid (create/destroy device, report in/out; test struct sizes against linux/uhid.h).
5. internal/stick + internal/ui + cmd (init/run/watch).
6. scripts, docs, floorplan, CHANGELOG, licences.
7. Real-stick test with the owner's 32GB stick.
