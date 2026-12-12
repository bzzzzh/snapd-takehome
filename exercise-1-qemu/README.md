# Exercise 1: Linux image with QEMU

`run.sh` creates a small Linux filesystem and starts it with QEMU. After booting, the guest prints `hello world` and shuts down. It does not ask for a username or password.

## How to run

The target environment is AMD64 Ubuntu 20.04 or 22.04. Install the dependencies first:

```bash
sudo apt update
sudo apt install qemu-system-x86 busybox-static cpio gzip findutils coreutils
```

Then, from this folder:

```bash
bash run.sh
```

The script itself does not need `sudo` or ask for input. Build files are created in a temporary folder inside the current working directory and removed when the script exits. The guest output appears in the terminal.

## How it works

I use an initramfs as the guest filesystem. It contains a static BusyBox binary and an `/init` script. BusyBox provides the shell and the basic commands, so I do not need to copy shared libraries from the host.

The script packages this filesystem with `cpio` and compresses it with `gzip`. QEMU loads it together with the Linux kernel. The kernel runs `/init`, which prints the message and powers off the guest.

The script first looks for `/boot/vmlinuz-$(uname -r)`. If it is not available, as can happen in WSL, it downloads the kernel package selected by Ubuntu's `linux-image-generic` package and extracts it into the build folder. It does not install the downloaded package. This fallback needs APT package metadata, network access, `apt`, `apt-cache`, and `dpkg-deb`.

To use a specific kernel:

```bash
KERNEL_IMAGE=/path/to/vmlinuz bash run.sh
```

## Assumptions and limitations

- The host is AMD64 Ubuntu, and BusyBox is installed from `busybox-static`.
- The kernel supports initramfs and the serial console.
- I use QEMU software emulation, so KVM is not required.
- I treat a filesystem loaded directly by the kernel as sufficient for the basic task. I have not added the optional disk image with its own bootloader.
- My local environment is Ubuntu 24.04 under WSL. Compatibility with Ubuntu 20.04 and 22.04 still needs a runtime check.
