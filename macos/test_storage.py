"""Accounting for whole APFS clones. These tests require no game data."""
from pathlib import Path
import sys
import tempfile
import unittest

from macos import screenshots, storage


class Storage(unittest.TestCase):
    def test_exclusive_to_combined_only(self):
        streams = {(1, 17): (4096, 3), (2, 17): (8192, 1)}
        self.assertEqual(storage.totals({(1, 17): 2}, streams), (8192, 4096, 0))
        self.assertEqual(storage.totals({(1, 17): 3, (2, 17): 1}, streams),
                         (20480, 12288, 12288))
        with self.assertRaises(ValueError):
            storage.totals({(1, 17): 4}, streams)

    @unittest.skipUnless(sys.platform == "darwin", "Requires APFS")
    def test_apfs_clones_are_independent(self):
        with tempfile.TemporaryDirectory() as root:
            originals, gallery = Path(root)/"raw", Path(root)/"gallery"
            originals.mkdir()
            gallery.mkdir()
            source, copy = originals/"frame", gallery/"frame"
            source.write_bytes(b"a"*16384)
            if not screenshots.clone(source, copy):
                self.skipTest("Temporary directory does not support cloning")
            (gallery/"shortcut").symlink_to(originals)
            size = source.stat().st_blocks * 512
            read = storage.apfs_reader()
            streams = {}
            n, one = storage.scan(gallery, read, streams)
            self.assertEqual(n, 1)
            self.assertEqual(storage.totals(one, streams), (size, size, 0))
            _, both = storage.scan(root, read, streams)
            self.assertEqual(storage.totals(both, streams), (2*size, size, size))
            copy.write_bytes(b"changed")
            self.assertEqual(source.read_bytes(), b"a"*16384)


if __name__ == "__main__":
    unittest.main()
