#!/bin/bash
# unit-files.sh — the Lenovo files one Smart Display 8 needs, for the store's /lenovo (mkstore.sh -u).
# Nothing here is ever in a TECHO5 release: Lenovo's configuration and tuning are the unit's, not ours
# to publish, as the other Shows' vendor trees are.
#
#   unit-files.sh <system image> <amplifier registers.bin> <outdir>
#
# <system image> is an Android system_a or system_b of the unit (stock, or a backup read off it before
# anything was written): the Wi-Fi driver's WCNSS config and the audio mixer's defaults come from it.
# <amplifier registers.bin> is the TAS5825M's setup table as (register, value) byte pairs, taken from
# Lenovo's OEM app (AmpSetupValues.registers; tools/linux/sparrow/oem-tables.py reads it). Needs
# debugfs (e2fsprogs) and python3. Writes:
#
#   <outdir>/wlan/qca_cld/WCNSS_qcom_cfg.ini, WCNSS_cfg.dat   the qcacld driver's configuration
#   <outdir>/mixer-defaults.txt   name|value of the controls at the top of mixer_paths.xml
#   <outdir>/amp-registers.bin    the amplifier table
#   <outdir>/silence.wav          4 s of silence: the amplifier wants I2S clocks running while its
#                                 table goes in
#   <outdir>/gpu/                 the Adreno 506's firmware (a530_pm4.fw, a530_pfp.fw, a530v3_gpmu.fw2,
#                                 a506_zap.mdt, .b00-.b02), for the mainline kernel's msm driver
#
# The Wi-Fi and DSP firmware stays on modem_a, which /init mounts read-only as it is.
set -euo pipefail
[ $# -eq 3 ] || { sed -n '2,22p' "$0" >&2; exit 1; }
SYS=$1 AMP=$2 OUT=$3
say() { echo "unit-files: $*"; }
mkdir -p "$OUT/wlan/qca_cld"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

for f in WCNSS_qcom_cfg.ini WCNSS_cfg.dat; do
	for root in /system /; do
		debugfs -R "dump $root/etc/firmware/wlan/qca_cld/$f $OUT/wlan/qca_cld/$f" "$SYS" >/dev/null 2>&1
		[ -s "$OUT/wlan/qca_cld/$f" ] && break
	done
	[ -s "$OUT/wlan/qca_cld/$f" ] || { echo "unit-files: no $f in $SYS" >&2; exit 1; }
done
say "WCNSS config: $(wc -c < "$OUT/wlan/qca_cld/WCNSS_qcom_cfg.ini") + $(wc -c < "$OUT/wlan/qca_cld/WCNSS_cfg.dat") bytes"

for root in /system /; do
	debugfs -R "dump $root/etc/mixer_paths.xml $work/mixer_paths.xml" "$SYS" >/dev/null 2>&1
	[ -s "$work/mixer_paths.xml" ] && break
done
[ -s "$work/mixer_paths.xml" ] || { echo "unit-files: no mixer_paths.xml in $SYS" >&2; exit 1; }
sed -n '/<path /q; s/.*<ctl name="\([^"]*\)" value="\([^"]*\)".*/\1|\2/p' "$work/mixer_paths.xml" > "$OUT/mixer-defaults.txt"
say "mixer defaults: $(wc -l < "$OUT/mixer-defaults.txt") controls"

n=$(wc -c < "$AMP")
[ "$n" -gt 1000 ] && [ $((n % 2)) -eq 0 ] || { echo "unit-files: $AMP is not a register table ($n bytes)" >&2; exit 1; }
install -m 644 "$AMP" "$OUT/amp-registers.bin"
say "amplifier table: $((n / 2)) writes"

python3 - "$OUT/silence.wav" <<'PY'
import sys, wave
w = wave.open(sys.argv[1], "wb")
w.setnchannels(2); w.setsampwidth(2); w.setframerate(48000)
w.writeframes(bytes(48000 * 4 * 4))
w.close()
PY
# The GPU's firmware (Qualcomm's, signed for this SoC: the zap shader is checked by TrustZone), from
# the image's /etc/firmware, where Android's kgsl took it.
mkdir -p "$OUT/gpu"
for f in a530_pm4.fw a530_pfp.fw a530v3_gpmu.fw2 a506_zap.mdt a506_zap.b00 a506_zap.b01 a506_zap.b02; do
	for root in /system /; do
		debugfs -R "dump $root/etc/firmware/$f $OUT/gpu/$f" "$SYS" >/dev/null 2>&1
		[ -s "$OUT/gpu/$f" ] && break
	done
	[ -s "$OUT/gpu/$f" ] || { echo "unit-files: no $f in $SYS" >&2; exit 1; }
done
say "GPU firmware: $(ls "$OUT/gpu" | wc -l) files"
say "done: $OUT"
