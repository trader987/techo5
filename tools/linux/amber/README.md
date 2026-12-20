# Lenovo Smart Display 8 (SD-8501F, "amber")

TECHO5 on the Lenovo Smart Display 8 with the Show build (`layout.Amber`, from the device tree:
`qcom,apq8053-lite-dragonboard`), on Lenovo's own stock 32-bit 4.9.112 kernel, which stays in `boot_a`.
The same approach as the Smart Clock (`../sparrow`): the kernel boots straight into `system_a`, which
holds the slot store, with `/init` at its root.

Status: bring-up on one unit. Hardware checked with test images (Wi-Fi, NTP, SSH, speaker, both
microphones); the store itself not yet booted.

## How it boots

The bootloader (AVB unlocked, verification off in `vbmeta_a`) starts `boot_a`, whose command line has
`root=PARTUUID=<system_a> skip_initramfs ro init=/init`. No dm-verity, no dm-0: `system_a` itself is the
root, so nothing but `system_a` is ever written to install. The A/B flags are GPT attributes the
bootloader keeps; slot a stays "successful" across boots and flashes of `system_a`, so `/init` writes
neither `misc` nor the partition table.

`/init`:

- mounts `modem_a` read-only at `/run/modem` and links its `/image` into `/run/firmware` (the audio
  DSP's `adsp.*` and the QCA9379's `otp30`, `bdwlan30`, `qwlan30`), with the WCNSS config from
  `/lenovo`; points the firmware loader there (the kernel's own `/oem/firmware` is never mounted:
  `oem_a` may hold another model's files);
- starts the DSP (`/sys/kernel/boot_adsp/boot`) and the built-in qcacld Wi-Fi driver
  (`fwpath=sta`);
- sets the mixer defaults from the unit's `mixer_paths.xml`, raises GPIO 117 (microphone rotation)
  and GPIO 68 (amplifier enable), and plays Lenovo's TAS5825M table into I2C bus 1, 0x49, while
  silence plays on MultiMedia1 → QUAT_MI2S_RX;
- picks a slot with `slotctl` and pivots into it, or stays as rescue (Wi-Fi + SSH with the bench key,
  backlight blinking twice every 3 s).

No USB gadget: an NCM gadget froze this kernel as soon as a computer enumerated it.

## Hardware, as the daemon uses it

| | |
|---|---|
| Screen | MDSS fbdev, 800×1280 portrait, two pages, backlight `leds/lcd-backlight` 0–255 |
| Touch | `himax-touchscreen`, portrait axes, turned a quarter and over (speaker grille on the left); it registers on the first fb unblank, which `/init` does |
| Buttons | polled: vol+ GPIO 85, vol− GPIO 1019, microphone switch GPIO 86 (1 = cut) |
| Speaker | MultiMedia1 (hw:0,0) → `QUAT_MI2S_RX Audio Mixer MultiMedia1`, 16 bit, periods of 1024 (the least the q6 driver opens), written whole (`wholePeriods`: q6 takes a DSP buffer per write) |
| Microphones | MultiMedia2 (hw:0,1) ← `TERT_MI2S_TX`, DEC1/2 ← DMIC1/2 at +24 dB, `MI2S_TX Channels` and `TERT_MI2S_TX Channels` Two; software echo reference |

## Building

```
tools/linux/amber/build-tools.sh                    # tinymix, tinyplay, tinycap, i2cseq -> inputs/amber/
tools/linux/amber/unit-files.sh <system image> <amp registers.bin> <unit dir>
DEVICE_OVERLAY=tools/linux/amber/overlay EXTRA_PACKAGES=busybox-extras \
	tools/linux/deploy-rootfs.sh --out rootfs-amber.tar.gz
tools/linux/amber/mkstore.sh -r rootfs-amber.tar.gz -u <unit dir> -k <authorized_keys>|none -o system_a.img
```

The store image carries the unit's Lenovo files (and a bench key with `-k`): it is that unit's alone
and never published. It must stay within `system_a`'s 512 MiB; the first boot grows it to fill it.

Flashing (fastboot: power off, hold volume down, plug in): `fastboot flash system_a system_a.img`.
Nothing else.
