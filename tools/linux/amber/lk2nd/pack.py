#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
"""pack.py: lk2nd and the unit's stock boot image as one image for boot_a.

    python3 pack.py lk2nd-amber.img stock-boot_a.img boot_a-lk2nd.img

lk2nd takes the first 512 KiB of boot_a and boots what follows it: the stock boot image (Lenovo's
4.9 kernel), which starts when the store has no extlinux.conf. The header's second_size pads the size
it declares to exactly 26 419 200 bytes, the image_size of boot in the unit's vbmeta_a: the stock
bootloader (aboot) reads the image by its header's sizes and hands that buffer to AVB, which asks for
image_size bytes; a shorter image is a read error, on which aboot marks the slot unbootable and boots
the other one. The header's id (SHA-1 over kernel, ramdisk and second, as mkbootimg makes it) is
written again. The stock image stays whole after lk2nd (the file is 512 KiB longer than the size
the header declares): lk2nd reads it by its own header.
"""
import hashlib
import struct
import sys

TOTAL = 26419200  # boot's image_size in vbmeta_a
OFF = 512 * 1024  # where lk2nd looks for the next image
PAGE = 2048


def pg(n):
    return (n + PAGE - 1) // PAGE * PAGE


def main(argv):
    if len(argv) != 4:
        print(__doc__.strip(), file=sys.stderr)
        return 2
    lk, stock = open(argv[1], "rb").read(), open(argv[2], "rb").read()
    if lk[:8] != b"ANDROID!" or stock[:8] != b"ANDROID!":
        sys.exit("pack.py: both images must be Android boot images")
    stock = stock[:TOTAL]
    ks, rs = struct.unpack("<I", lk[8:12])[0], struct.unpack("<I", lk[16:20])[0]
    used = PAGE + pg(ks) + pg(rs)
    if len(lk) > OFF or used > OFF:
        sys.exit("pack.py: lk2nd is larger than 512 KiB")
    img = bytearray(lk.ljust(OFF, b"\0") + stock)
    second = TOTAL - used
    struct.pack_into("<I", img, 24, second)
    k, r, s = img[PAGE:PAGE + ks], img[PAGE + pg(ks):PAGE + pg(ks) + rs], img[used:used + second]
    h = hashlib.sha1()
    for x in (k, r, s):
        h.update(x)
        h.update(struct.pack("<I", len(x)))
    img[576:608] = h.digest().ljust(32, b"\0")
    open(argv[3], "wb").write(img)
    print("%s: %d bytes, second_size %d" % (argv[3], len(img), second))
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
