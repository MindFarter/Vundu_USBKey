# This folder is a modified copy of Virtual FIDO

Original: https://github.com/bulwarkid/virtual-fido (MIT, Copyright 2022 BulwarkID), commit 512d8a3.
Original licence: [LICENSE](LICENSE).

Packages copied: `ctap`, `ctap_hid`, `u2f`, `cose`, `crypto`, `identities`, `webauthn`, `util`,
`fido_client`, `test`. Import paths were renamed. `usb`, `usbip`, the macOS client and the demo
program were not copied.

## What Vundu_USBKey changed

- **ML-DSA-44/65/87** (COSE -48/-49/-50, key type AKP): `cose/mldsa.go`, `crypto/mldsa.go`
  (maths from Cloudflare CIRCL). Private keys are stored as 32-byte seeds.
- **Algorithm choice** follows the site's own order, ES256 or ML-DSA: `webauthn/choose.go`.
  Registrations that pick ML-DSA answer with "none" attestation (no certificate exists for it).
- **User verification:** reported and flagged, because unlocking the stick is the verification.
- **Approval** shows the site's real domain (RP ID) instead of its display name, so look-alike
  names cannot pass as the real site.
- **Own device id (AAGUID)** instead of Virtual FIDO's.
- `test/test.go`: `Fatalf(msg)` changed to `Fatal(msg)` so `go vet` passes.
