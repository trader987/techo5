# Lenovo Smart Display 8 (SD-8501F, "amber")

TECHO5 on the Lenovo Smart Display 8 with the Show build, on the mainline kernel (`kernel/`) that lk2nd
(`lk2nd/`) starts from the store; Lenovo's stock 32-bit 4.9.112 kernel stays behind lk2nd in `boot_a`
and boots the same store, with fewer features. echod tells the two apart by the device tree and the
kernel (`layout.AmberMainline`, `layout.Amber49`).

Status: one unit, used daily on the mainline kernel. `tools/install-amber.py` installs from Lenovo's
software (backup over EDL, verified boot unlocked, `boot_a` and `system_a` over fastboot:
`docs/install-amber.md`); the steps below are what it does, by hand.

## How it boots

```
aboot (stock, A/B) -> boot_a: lk2nd (first 512 KiB) -> /extlinux on system_a: mainline 7.1.3 -> /init
                                        `-> no extlinux.conf: the stock boot image after lk2nd -> 4.9 -> /init
```

- aboot accepts `boot_a` only if its header declares exactly the size `vbmeta_a` records for `boot`;
  `lk2nd/pack.py` pads lk2nd to it and puts the unit's stock boot image behind (`lk2nd/README.md`).
- `system_a` holds the slot store (ext4 without 64bit and metadata_csum, which 4.9 cannot mount),
  with `/init` at its root. The A/B flags are GPT attributes aboot keeps; flashing `boot_a` clears
  slot a's "successful", which `abmark` sets again from `/init` (in the primary GPT and the copy at
  the end of the disk, as aboot does; never the stale copy the primary header points to).
- Nothing but `system_a` is written in normal use; `boot_a` once, for lk2nd.

`/init` tells the kernels apart by `uname -r`:

- **mainline**: devtmpfs, the logo (`fblogo`) at about 1.3 s, the firmware as on the ThinkSmart
  (`../thinksmart/thinksmart-firmware` from `modem_a`, Bluetooth's from `bluetooth_a`), the GPU's from
  `/lenovo/gpu` and the amplifier's table from `/lenovo` into `/run/firmware`, the ThinkSmart's driver
  helpers, Bluetooth's UART bound again;
- **4.9**: `modem_a` read-only at `/run/modem`, its `/image` linked into `/run/firmware` with the WCNSS
  config from `/lenovo` (the kernel's own `/oem/firmware` is never mounted: `oem_a` may hold another
  model's files), the DSP started (`/sys/kernel/boot_adsp/boot`), qcacld Wi-Fi (`fwpath=sta`), the
  mixer defaults from the unit's `mixer_paths.xml`, GPIO 117 and 68 high and Lenovo's TAS5825M table
  played into I2C bus 1, 0x49, while silence plays on QUAT_MI2S_RX;
- both: `abmark`, then a slot from `slotctl` and a pivot into it, or rescue (Wi-Fi + SSH with the
  bench key).

## Hardware, as the daemon uses it

| | mainline | 4.9 |
|---|---|---|
| Screen | msm DRM fbdev, two pages (`drm_fbdev_overalloc=200`), drawn on the Adreno 506 (`techo5-gpu`, freedreno) | MDSS fbdev, 800×1280, two pages, on the cores |
| Touch | Himax `hx83100a`, turned a quarter and over (speaker grille on the left) | `himax-touchscreen`, the same turn; it registers on the first fb unblank, which `/init` does |
| Buttons | `gpio-keys` (vol+, microphone switch, camera slider), vol− on the PMIC's resin | polled: vol+ GPIO 85 (active low), vol− GPIO 1019, microphone switch GPIO 86, camera slider GPIO 87 |
| Speaker | `tas5805m` (`ti,tas5825m`, kernel patch 0001) on QUAT_MI2S_RX | MultiMedia1 → QUAT_MI2S_RX, periods of 1024, written whole (`wholePeriods`) |
| Microphones | MultiMedia2 ← TERT_MI2S_TX, DMIC1/2, +24 dB; GPIO 117 high picks the side pair, as Lenovo's Android does | the same path, `TERT_MI2S_TX Channels` Two |
| Sensors | VCNL4200 (IIO `vcnl4000`, kernel patch 0002): light, and proximity for presence; BMA253 | VCNL4200 over I2C from echod |
| Camera | OV5693 through CAMSS, 1296×972 | none (Lenovo's closed camera stack) |
| Bluetooth | `hci_uart` QCA, firmware from `bluetooth_a` | none (no HCIUART in the stock kernel) |
| Watchdog | `qcom_wdt`, fed by echod | none |

No USB gadget on 4.9: an NCM gadget froze that kernel as soon as a computer enumerated it.

## Building

```
tools/linux/amber/build-tools.sh                    # tinymix, tinyplay, tinycap, i2cseq, fblogo, abmark -> inputs/amber/
tools/linux/amber/kernel/build.sh                   # vmlinuz, apq8053-lenovo-sd-8501f.dtb
tools/linux/amber/lk2nd/build.sh                    # lk2nd-amber.img
tools/linux/amber/unit-files.sh <stock system image> <amp registers.bin> <unit dir>
DEVICE_OVERLAY=tools/linux/amber/overlay EXTRA_PACKAGES=busybox-extras \
	tools/linux/deploy-rootfs.sh --out rootfs-amber.tar.gz
MAINLINE_KERNEL=<out>/vmlinuz MAINLINE_DTB=<out>/apq8053-lenovo-sd-8501f.dtb \
	tools/linux/amber/mkstore.sh -r rootfs-amber.tar.gz -u <unit dir> -k <authorized_keys>|none -o system_a.img -w <work dir>
```

`mkstore.sh`'s work directory must not be on tmpfs. Without `MAINLINE_KERNEL` the store has no
`extlinux.conf` and lk2nd boots the stock 4.9 kernel.

The store image carries the unit's Lenovo files (and a bench key with `-k`): it is that unit's alone
and never published. It must stay within `system_a`'s 512 MiB; the first boot grows it to fill it.

## Flashing

From the stock fastboot (power off, hold volume down, plug in; or `rebootto bootloader` from TECHO5):

```
python3 tools/linux/amber/lk2nd/pack.py lk2nd-amber.img <the unit's boot_a> <the unit's vbmeta_a> boot_a-lk2nd.img
fastboot flash boot_a boot_a-lk2nd.img
fastboot flash system_a system_a.img
fastboot reboot
```

Keep copies of the stock `boot_a` and `system_a` first. Never `fastboot set_active`, `flashing lock`
or `oem at-lock-vboot`, and never "repair" the GPT: its primary header points to a backup in the
middle of the disk, which aboot lives with. Later updates go over the network
(`deploy-rootfs.sh --install`), into the store's other slot, on trial.
