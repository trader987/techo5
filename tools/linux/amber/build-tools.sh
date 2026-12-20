#!/bin/bash
# build-tools.sh — the static armv7 tools the amber store's /init uses, into inputs/amber/ (mkstore.sh
# takes them from there): tinyalsa 1.1.1's tinymix, tinyplay and tinycap, i2cseq, fblogo with the boot logo (mklogo.py), and abmark
# (tools/linux/sparrow/i2cseq.c). Built with zig in an alpine:3.21 container, so the host needs only
# Docker. tinyalsa 1.1.1 is the one the sparrow port uses; its tinymix miscounts its arguments when
# given -D, so the scripts call `tinymix set` without it.
set -euo pipefail
HERE=$(cd "$(dirname "$0")" && pwd)
REPO=$(cd "$HERE/../../.." && pwd)
OUT=${1:-$REPO/inputs/amber}
CACHE=${CACHE:-$HOME/.cache/techo5-amber-tools}
mkdir -p "$OUT" "$CACHE"
docker run --rm -i -v "$REPO/tools/linux/sparrow:/sparrow:ro" -v "$REPO/tools/linux/amber:/amber:ro" -v "$REPO/logo:/logo:ro" -v "$OUT:/out" -v "$CACHE:/cache" \
	-e HOST_UID="$(id -u)" -e HOST_GID="$(id -g)" alpine:3.21 sh -eu <<'IN'
apk add -q --no-cache zig git python3 py3-pillow
TA=/cache/tinyalsa
[ -d $TA/.git ] || git clone -q --depth 1 --branch 1.1.1 https://github.com/tinyalsa/tinyalsa.git $TA
export ZIG_GLOBAL_CACHE_DIR=/cache/zig ZIG_LOCAL_CACHE_DIR=/cache/zig-local
CC="zig cc -target arm-linux-musleabihf -mcpu=cortex_a53 -static -Os -s"
for u in tinymix tinyplay tinycap; do
	$CC -include sys/types.h -I$TA/include -o /out/$u $TA/utils/$u.c $TA/src/pcm.c $TA/src/mixer.c $TA/src/limits.c
done
$CC -include string.h -o /out/i2cseq /sparrow/i2cseq.c
$CC -o /out/fblogo /amber/fblogo.c
$CC -o /out/abmark /amber/abmark.c
python3 /amber/mklogo.py /logo/TECHO5_logo.png /out/logo.bin
chown "$HOST_UID:$HOST_GID" /out/* /cache -R
IN
ls -la "$OUT"
