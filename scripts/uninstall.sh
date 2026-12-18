#!/usr/bin/env bash
# Removes the program, the background watcher and the udev rule. Your stick is not touched.
set -euo pipefail
systemctl --user disable --now vundu-usbkey.service 2>/dev/null || true
rm -f "$HOME/.config/systemd/user/vundu-usbkey.service" "$HOME/.local/bin/vundu-usbkey"
systemctl --user daemon-reload
sudo rm -f /etc/udev/rules.d/70-vundu-usbkey.rules
sudo udevadm control --reload
echo "Removed. Your VUNDU stick and its passkeys were left alone."
