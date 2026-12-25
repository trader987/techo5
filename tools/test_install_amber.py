#!/usr/bin/env python3
"""Offline tests for tools/install-amber.py. No unit.

    python3 tools/test_install_amber.py

The unit's partition table is made up here, shaped like a Smart Display 8's (56 partitions, the A/B
pairs the install looks at, userdata last), and so is its backup. Reading Lenovo's files from a real
backup is checked by hand (docs/install-amber.md); here only what needs no Lenovo image.
"""
import importlib.util
import io
import os
import shutil
import struct
import sys
import tarfile
import tempfile
import unittest
import uuid
import zlib

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
sys.dont_write_bytecode = True
_spec = importlib.util.spec_from_file_location('install_amber', os.path.join(HERE, 'install-amber.py'))
ia = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(ia)
from techo5lib import Fail  # noqa: E402

S = ia.SECTOR
BASIC = uuid.UUID('ebd0a0a2-b9e5-4433-87c0-68b6b72699c7')
DISK = uuid.UUID('21fb2f50-94bd-4b9b-b619-ae1a109e254f')


def names():
    out = []
    for b in ia.BOOT_CHAIN + ia.RADIO + ('boot', 'system', 'vbmeta', 'oem'):
        out += [b + '_a', b + '_b']
    while len(out) < ia.PARTITIONS - 1:
        out.append('other%d' % len(out))
    return out + ['userdata']


def make_gpt(attrs=None, disk=DISK, sizes=None):
    """The first 34 sectors of a disk with a Smart Display 8 shaped GPT, small partitions."""
    attrs, sizes = attrs or {}, sizes or {}
    table = bytearray(128 * 128)
    lba = 64
    for i, n in enumerate(names()):
        size = sizes.get(n, ia.NEEDED.get(n) or 8)
        struct.pack_into('<16s16sQQQ', table, i * 128, BASIC.bytes_le, uuid.uuid5(disk, n).bytes_le, lba,
                         lba + size - 1, attrs.get(n, 0))
        table[i * 128 + 56:i * 128 + 128] = n.encode('utf-16-le').ljust(72, b'\0')
        lba += size
    hdr = bytearray(92)
    hdr[:8] = b'EFI PART'
    struct.pack_into('<IIIIQQQQ16sQIII', hdr, 8, 0x10000, 92, 0, 0, 1, lba + 33, 34, lba, disk.bytes_le, 2,
                     128, 128, zlib.crc32(table) & 0xffffffff)
    struct.pack_into('<I', hdr, 16, zlib.crc32(hdr) & 0xffffffff)
    return bytes(S) + bytes(hdr).ljust(S, b'\0') + bytes(table)


class Gpt(unittest.TestCase):
    def test_layout(self):
        disk, entries = ia.read_gpt(make_gpt())
        self.assertEqual(disk, DISK)
        n, problems = ia.check_layout(entries)
        self.assertEqual(problems, [])
        self.assertEqual(n['system_a'].sectors, 1048576)

    def test_crc(self):
        g = bytearray(make_gpt())
        g[2 * S + 60] ^= 1
        with self.assertRaises(ValueError):
            ia.read_gpt(bytes(g))

    def test_other_board(self):
        _, entries = ia.read_gpt(make_gpt(sizes={'boot_a': 32768}))
        _, problems = ia.check_layout(entries)
        self.assertIn('boot_a is 32768 sectors, not 65536', problems)
        _, problems = ia.check_layout(entries[:-1])
        self.assertTrue(any('partitions' in p for p in problems))

    def test_slots(self):
        for attrs, want in (({'boot_a': ia.ATTR_ACTIVE | ia.ATTR_SUCCESSFUL}, ('a', True, False)),
                            ({'boot_b': ia.ATTR_ACTIVE, 'boot_a': ia.ATTR_UNBOOTABLE}, ('b', False, True))):
            n, _ = ia.check_layout(ia.read_gpt(make_gpt(attrs))[1])
            self.assertEqual(ia.slot_state(n), want)

    def test_signature_ignores_slot_flags(self):
        a = ia.gpt_signature(make_gpt({'boot_a': ia.ATTR_ACTIVE}))
        self.assertEqual(a, ia.gpt_signature(make_gpt({'boot_b': ia.ATTR_ACTIVE})))
        self.assertNotEqual(a, ia.gpt_signature(make_gpt(disk=uuid.uuid4())))


class Backup(unittest.TestCase):
    def setUp(self):
        self.dir = tempfile.mkdtemp()
        self.gpt = make_gpt({'boot_a': ia.ATTR_ACTIVE})
        _, self.entries = ia.read_gpt(self.gpt)
        self.parts = os.path.join(self.dir, 'partitions')
        os.makedirs(self.parts)
        ia.write_bytes(os.path.join(self.parts, ia.GPT_FILE), self.gpt)
        for e in self.entries:
            if e.name != 'userdata':
                with open(os.path.join(self.parts, e.name + '.bin'), 'wb') as f:
                    f.truncate(e.sectors * S)

    def tearDown(self):
        shutil.rmtree(self.dir)

    def test_whole(self):
        self.assertIn('SHA256SUMS', ia.backup_problems(self.dir, self.gpt))
        ia.write_sums(self.dir, self.parts)
        self.assertEqual(ia.backup_problems(self.dir, self.gpt), '')
        # The same unit after a boot: other slot flags, the same backup.
        self.assertEqual(ia.backup_problems(self.dir, make_gpt({'boot_b': ia.ATTR_ACTIVE})), '')

    def test_short_or_changed(self):
        ia.write_sums(self.dir, self.parts)
        with open(os.path.join(self.parts, 'tz_a.bin'), 'r+b') as f:
            f.write(b'x')
        self.assertIn('checksum', ia.backup_problems(self.dir, self.gpt))
        os.truncate(os.path.join(self.parts, 'aboot_b.bin'), S)
        self.assertIn('aboot_b', ia.backup_problems(self.dir, self.gpt))

    def test_other_unit(self):
        ia.write_sums(self.dir, self.parts)
        self.assertIn('another unit', ia.backup_problems(self.dir, make_gpt(disk=uuid.uuid4())))


class Settings(unittest.TestCase):
    def test_archive(self):
        files = ia.settings_files(False, 'Kitchen', 'KEY', ia.WIFI_CONF % ('"Net"', 'ab' * 32), False,
                                  'ssh-ed25519 AAAA me')
        img = ia.settings_image(files, {'amp-registers.bin': b'\x00\x01', 'gpu/a530_pm4.fw': b'fw'})
        self.assertEqual(len(img) % S, 0)
        self.assertEqual(img[257:262], b'ustar')
        with tarfile.open(fileobj=io.BytesIO(img)) as t:
            got = {m.name: t.extractfile(m).read() for m in t.getmembers()}
            modes = {m.name: m.mode for m in t.getmembers()}
        self.assertEqual(got['settings/name'], b'Kitchen\n')
        self.assertEqual(got['settings/psk'], b'KEY\n')
        self.assertEqual(got['settings/state.json'], b'{"security":{"ssh":true}}\n')
        self.assertIn(b'ssid="Net"', got['settings/wpa_supplicant.conf'])
        self.assertEqual(got['lenovo/gpu/a530_pm4.fw'], b'fw')
        self.assertEqual(modes['settings/psk'], 0o600)

    def test_gift_and_let_add(self):
        self.assertEqual(ia.settings_files(True, 'x', 'k', None), {'firstrun': ''})
        f = ia.settings_files(False, 'Hall', '', None, let_add=True)
        self.assertNotIn('psk', f)
        self.assertIn(ia.LET_ADD_MARKER, f)

    def test_too_big(self):
        with self.assertRaises(Fail):
            ia.settings_image({}, {'big': bytes(ia.SETTINGS_BYTES)})


class Fastboot(unittest.TestCase):
    def test_refuses(self):
        for args in (('flash', 'vbmeta_a', 'x'), ('flash', 'boot_b', 'x'), ('oem', 'at-lock-vboot'),
                     ('flashing', 'lock'), ('erase', 'userdata'), ('format', 'userdata')):
            with self.assertRaises(Fail, msg=args):
                ia.fastboot('false', 'serial', *args)

    def test_value(self):
        out = '(bootloader) avb-locked: 0\n(bootloader) at-perm-attr-hash: 802e\nproduct: msm8x53\n'
        self.assertEqual(ia.value(out, 'avb-locked'), '0')
        self.assertEqual(ia.value(out, 'product'), 'msm8x53')
        self.assertEqual(ia.value(out, 'unlocked'), '')


class Pack(unittest.TestCase):
    def vbmeta(self, size):
        desc = bytearray(132)
        struct.pack_into('>QQQ', desc, 0, 2, 132 + 4 - 16, size)
        struct.pack_into('>I', desc, 56, 4)
        aux = bytes(desc) + b'boot'
        hdr = bytearray(256)
        hdr[:4] = b'AVB0'
        struct.pack_into('>QQ', hdr, 12, 0, len(aux))
        struct.pack_into('>QQ', hdr, 96, 0, len(aux))
        return bytes(hdr) + aux

    def test_declares_vbmeta_size(self):
        pack = ia.load('tools/linux/amber/lk2nd/pack.py', 'pack')
        lk = bytearray(4096)
        lk[:8] = b'ANDROID!'
        struct.pack_into('<I', lk, 8, 100)
        stock = b'ANDROID!'.ljust(8 << 20, b'\1')
        img, total, second = pack.pack(bytes(lk), stock, self.vbmeta(6 << 20))
        self.assertEqual(total, 6 << 20)
        self.assertEqual(len(img), (512 << 10) + (6 << 20))  # the stock image whole, behind lk2nd
        self.assertEqual(pack.PAGE + pack.pg(100) + second, total)
        with self.assertRaises(ValueError):
            pack.pack(bytes(lk), stock, b'nope')


if __name__ == '__main__':
    unittest.main()
