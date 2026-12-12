#!/usr/bin/env bash

set -Eeuo pipefail

fail() {
    printf 'error: %s\n' "$*" >&2
    exit 1
}

require_command() {
    command -v "$1" >/dev/null 2>&1 || fail "required command not found: $1"
}

WORK_DIR="$(pwd -P)"

[[ "$(uname -m)" == "x86_64" ]] || fail "run this script on an AMD64 (x86_64) Linux host"

for command_name in qemu-system-x86_64 busybox cpio gzip find sort tail mktemp uname mkdir install chmod rm awk; do
    require_command "$command_name"
done

BUSYBOX_PATH="$(command -v busybox)"

BUILD_DIR="$(mktemp -d -- "$WORK_DIR/.snapd-qemu.XXXXXX")"
cleanup() {
    rm -rf -- "$BUILD_DIR"
}
trap cleanup EXIT

ROOTFS="$BUILD_DIR/rootfs"
INITRAMFS="$BUILD_DIR/initramfs.cpio.gz"

# Prefer the running Ubuntu kernel when it is available. WSL runs a Microsoft
# kernel and often has no matching image in /boot, so fall back to downloading
# and extracting Ubuntu's prebuilt generic kernel package without installing it.
KERNEL_IMAGE="${KERNEL_IMAGE:-/boot/vmlinuz-$(uname -r)}"
if [[ ! -r "$KERNEL_IMAGE" ]]; then
    for command_name in apt-cache apt dpkg-deb; do
        require_command "$command_name"
    done

    KERNEL_PACKAGE="$(apt-cache depends linux-image-generic | awk '$1 == "Depends:" && $2 ~ /^linux-image-[0-9]/ { print $2; exit }')"
    [[ -n "$KERNEL_PACKAGE" ]] || fail "could not find the Ubuntu generic kernel package in APT metadata; run 'sudo apt update' and try again"

    printf 'Downloading prebuilt kernel package: %s\n' "$KERNEL_PACKAGE"
    (
        cd "$BUILD_DIR"
        TMPDIR="$BUILD_DIR" apt download "$KERNEL_PACKAGE"
    ) || fail "could not download $KERNEL_PACKAGE; check network access and APT metadata"

    KERNEL_ROOT="$BUILD_DIR/kernel-package"
    KERNEL_DEB="$(find "$BUILD_DIR" -maxdepth 1 -type f -name "${KERNEL_PACKAGE}_*.deb" -print | sort -V | tail -n 1)"
    [[ -n "$KERNEL_DEB" && -f "$KERNEL_DEB" ]] || fail "APT did not download the expected package: $KERNEL_PACKAGE"
    dpkg-deb --extract "$KERNEL_DEB" "$KERNEL_ROOT"
    KERNEL_IMAGE="$(find "$KERNEL_ROOT/boot" -maxdepth 1 -type f -name 'vmlinuz-*' -print | sort -V | tail -n 1)"
    [[ -n "$KERNEL_IMAGE" && -r "$KERNEL_IMAGE" ]] || fail "could not find a kernel image in the downloaded package"
fi

mkdir -p "$ROOTFS/bin" "$ROOTFS/dev" "$ROOTFS/proc" "$ROOTFS/sys"
install -m 0755 "$BUSYBOX_PATH" "$ROOTFS/bin/busybox"

cat > "$ROOTFS/init" <<'GUEST_INIT'
#!/bin/busybox sh

/bin/busybox mount -t devtmpfs devtmpfs /dev 2>/dev/null || true
/bin/busybox mount -t proc proc /proc 2>/dev/null || true

echo "hello world"
/bin/busybox poweroff -f
GUEST_INIT
chmod 0755 "$ROOTFS/init"

(
    cd "$ROOTFS"
    find . -print0 | sort -z | cpio --null --create --format=newc 2>/dev/null | gzip -n
) > "$INITRAMFS"

printf 'Booting the guest with kernel: %s\n' "$KERNEL_IMAGE"
printf 'The guest should print: hello world\n\n'

qemu-system-x86_64 \
    -machine accel=tcg \
    -m 256M \
    -kernel "$KERNEL_IMAGE" \
    -initrd "$INITRAMFS" \
    -append 'console=ttyS0 rdinit=/init panic=-1' \
    -display none \
    -serial stdio \
    -monitor none \
    -no-reboot

