#!/usr/bin/env bash
# ERASES a USB stick and makes it a FAT32 stick labelled VUNDU.  Usage: scripts/format-stick.sh /dev/sdX
set -euo pipefail
dev="${1:-}"
[[ "$dev" =~ ^/dev/(sd[a-z]+|nvme[0-9]+n[0-9]+|mmcblk[0-9]+)$ ]] || { echo "Usage: $0 /dev/sdX   (the stick, see 'lsblk')"; exit 1; }
name=$(basename "$dev")
[[ "$(cat /sys/block/$name/removable 2>/dev/null)" == 1 ]] || { echo "$dev is not a removable device. Refusing."; exit 1; }
if lsblk -no MOUNTPOINT "$dev" | grep -q '^/$\|^/boot'; then echo "$dev holds your system. Refusing."; exit 1; fi
lsblk -o NAME,SIZE,MODEL,TRAN,FSTYPE,LABEL "$dev"
read -rp "Erase EVERYTHING on $dev and make it a Vundu stick? Type the device name to confirm: " ans
[[ "$ans" == "$dev" ]] || { echo "Not confirmed. Nothing changed."; exit 1; }
for p in $(lsblk -lno PATH "$dev" | tail -n +2); do sudo umount "$p" 2>/dev/null || true; done
sudo wipefs -a "$dev" >/dev/null
sudo parted -s "$dev" mklabel msdos mkpart primary fat32 1MiB 100%
sleep 1
part=$(lsblk -lno PATH "$dev" | tail -n 1)
sudo mkfs.vfat -F 32 -n VUNDU "$part"
echo "Done. Unplug and plug the stick back in, then run:  vundu-usbkey init"
