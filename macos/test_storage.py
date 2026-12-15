"""Accounting for whole APFS clones. These tests require no game data."""
import hashlib
import json
from pathlib import Path
import sys
import tempfile
import unittest
from unittest.mock import patch

from macos import build, screenshots, storage


class Storage(unittest.TestCase):
    def test_opening_copy_when_cloning_is_unavailable(self):
        with tempfile.TemporaryDirectory() as tmp, patch.object(build, "BUILD", Path(tmp)):
            data = Path(tmp) / "data"
            data.mkdir()
            (data / "INTRO.LBX").write_bytes(b"synthetic")
            source = hashlib.sha256(b"synthetic").hexdigest()
            cache = Path(tmp) / "opening" / source
            cache.mkdir(parents=True)
            key = hashlib.sha256(b"frame").hexdigest()
            image = cache / (key + ".png")
            image.write_bytes(b"frame")
            index = dict(source=source, frames={str(i): key for i in range(330)}, sha256={key: key})
            (cache / "index.json").write_text(json.dumps(index))
            target = data / "IntroHD" / image.name
            with patch.object(build, "clone", return_value=False) as clone:
                build.include_opening(data)
                clone.assert_called_once_with(image, target)
            image.write_bytes(b"changed")
            self.assertEqual(target.read_bytes(), b"frame")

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
