#!/usr/bin/env bash
# Builds vundu-usbkey, installs it for your user, lets your user create the virtual key (needs sudo
# once), and starts the background watcher so the PIN window opens by itself when the stick is
# plugged in.   Run it from a normal terminal:   ./scripts/install.sh
set -euo pipefail
cd "$(dirname "$0")/.."

# Go may not be on PATH (for example when it was unpacked into ~/.local/go-toolchain).
for d in "$HOME/.local/go-toolchain/go/bin" /usr/local/go/bin; do [ -x "$d/go" ] && PATH="$d:$PATH"; done
command -v go >/dev/null || { echo "Go is needed (https://go.dev/dl/). Install it, then run this again."; exit 1; }
python3 -c "import tkinter" 2>/dev/null || { echo "The windows need Tk:  sudo apt install python3-tk"; exit 1; }

mkdir -p "$HOME/.local/bin" "$HOME/.config/systemd/user"
go build -o "$HOME/.local/bin/vundu-usbkey" ./cmd/vundu-usbkey
echo "Installed $HOME/.local/bin/vundu-usbkey ($("$HOME/.local/bin/vundu-usbkey" version))"

echo "Letting your user create the virtual key (asks for your password once)..."
sudo install -m 644 packaging/70-vundu-usbkey.rules /etc/udev/rules.d/70-vundu-usbkey.rules
sudo udevadm control --reload
sudo udevadm trigger --name-match=uhid --action=add || true
if ! id -nG | tr ' ' '\n' | grep -qx plugdev; then
  echo "Adding you to the plugdev group (log out and back in afterwards)"
  sudo usermod -aG plugdev "$USER"
fi
# The rule applies by itself after a reboot; make it work right now too if it did not take.
if [ ! -w /dev/uhid ]; then sudo chgrp plugdev /dev/uhid && sudo chmod 660 /dev/uhid || true; fi

install -m 644 packaging/vundu-usbkey.service "$HOME/.config/systemd/user/vundu-usbkey.service"
systemctl --user daemon-reload
systemctl --user enable --now vundu-usbkey.service
echo
echo "Done. Set up a stick (once per stick):"
echo "  ./scripts/format-stick.sh /dev/sdX     # erases it! see 'lsblk'"
echo "  $HOME/.local/bin/vundu-usbkey init     # choose your PIN"
echo "From then on, just plug the stick in and the PIN window opens by itself."
case ":$PATH:" in *":$HOME/.local/bin:"*) ;; *) echo "Tip: log out and in once so 'vundu-usbkey' works without its full path." ;; esac
