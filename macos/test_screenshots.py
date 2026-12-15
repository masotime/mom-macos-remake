"""Tests use synthetic headers and a fake codec. No saved game or art is required."""
from contextlib import nullcontext
from pathlib import Path
import struct
import tempfile
import unittest
from unittest.mock import patch

from macos import screenshots


class Screenshots(unittest.TestCase):
    def setUp(self):
        work = tempfile.TemporaryDirectory()
        self.addCleanup(work.cleanup)
        self.folder = Path(work.name).resolve()/"captures"
        self.folder.mkdir()
        self.png = self.folder/"first.png"
        self.jxl = self.png.with_suffix(".jxl")
        self.data = b"\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR" + struct.pack(">II", 2560, 1440)
        self.png.write_bytes(self.data)

    def encode(self, read, data=b"encoded"):
        def fake(command, **kwargs):
            self.assertEqual(command[0], "cjxl")
            self.assertEqual(command[command.index("-d")+1], "0")
            command[2].write_bytes(data)

        with patch.object(screenshots.subprocess, "run", fake):
            return screenshots._pack(self.png, read, 8)

    def test_fail_closed(self):
        self.assertEqual(self.encode(lambda _: b"different"), self.png)
        self.assertEqual(self.encode(lambda _: self.data, b"x"*50), self.png)
        with self.assertRaises(OSError):
            self.encode(lambda _: self.fail_read())
        self.assertEqual(self.png.read_bytes(), self.data)
        self.assertEqual(list(self.folder.iterdir()), [self.png])

    @staticmethod
    def fail_read():
        raise OSError("decoder failed")

    def test_success_and_offline_index(self):
        self.png.chmod(0o600)
        self.assertEqual(self.encode(lambda _: self.data), self.jxl)
        self.assertFalse(self.png.exists())
        self.assertEqual(screenshots.resolve(self.png), self.jxl)
        self.assertEqual(screenshots.resolve(self.jxl), self.jxl)
        self.assertEqual(self.jxl.stat().st_mode & 0o777, 0o600)
        self.assertEqual(screenshots.viewer("/*__JXL__*/[]", self.folder.parent, "captures"),
                         '["captures/first"]')
        self.png.write_bytes(self.data)
        with self.assertRaises(ValueError):
            screenshots.resolve(self.png)
        with self.assertRaises(FileExistsError):
            self.encode(lambda _: self.data)

    def test_concurrent_change_preserves_source(self):
        def change(_):
            self.png.write_bytes(b"new screenshot")
            return self.data

        with self.assertRaises(RuntimeError):
            self.encode(change)
        self.assertEqual(self.png.read_bytes(), b"new screenshot")
        self.assertFalse(self.jxl.exists())

    def test_duplicate_batch_checks_each_copy(self):
        second = self.folder/"second.png"
        second.write_bytes(self.data)
        second.chmod(0o600)
        seen = []

        def encode(command, **kwargs):
            command[2].write_bytes(b"encoded")

        def clone(src, dst):
            dst.write_bytes(src.read_bytes())
            return True

        def read(staged):
            seen.append(staged.name)
            self.assertEqual(staged.read_bytes(), b"encoded")
            return self.data

        with (patch.object(screenshots, "png_reader", return_value=nullcontext(read)),
              patch.object(screenshots, "clone", side_effect=clone) as copied,
              patch("shutil.which", return_value="installed"),
              patch.object(screenshots.subprocess, "run", side_effect=encode) as encoded):
            result = screenshots.pack([self.png, second, self.png])
        self.assertEqual(result, [self.jxl, second.with_suffix(".jxl")])
        self.assertEqual(seen, ["first.jxl", "second.jxl"])
        self.assertEqual(result[1].stat().st_mode & 0o777, 0o600)
        self.assertEqual(encoded.call_count, 1)
        self.assertEqual(copied.call_count, 1)

    def test_metadata_is_preserved(self):
        with patch.object(screenshots, "_has_metadata", return_value=True):
            self.assertEqual(self.encode(lambda _: self.fail_read()), self.png)
        self.assertEqual(self.png.read_bytes(), self.data)
        self.assertFalse(self.jxl.exists())

    def test_only_new_raw_screenshots(self):
        other = self.folder.parent/"art"
        other.mkdir()
        image = other/"asset.png"
        image.write_bytes(self.data)
        with self.assertRaises(ValueError):
            screenshots._pack(image, None, 8)
        with patch.object(screenshots, "pack") as pack, patch("shutil.which", return_value="installed"):
            screenshots.archive_new([(self.png, image)])
            screenshots.archive_new([(self.png, other/"absent.png")], keep_png=True)
            pack.assert_not_called()
            screenshots.archive_new([(self.png, other/"absent.png")])
            pack.assert_called_once_with([self.png])

    def test_documented_links_and_missing_tools(self):
        site = self.folder.parent/"after"/self.png.name
        with patch.object(screenshots, "pack") as pack:
            with patch("shutil.which", return_value=None):
                screenshots.archive_new([(self.png, None)])
            with patch("shutil.which", return_value="installed"):
                with patch.object(screenshots, "linked_pngs", return_value={site}):
                    screenshots.archive_new([(self.png, site)])
                with patch.object(screenshots, "linked_pngs", return_value={self.png}):
                    screenshots.archive_new([(self.png, None)])
                pack.assert_not_called()
                screenshots.archive_new([(self.png, None)])
                pack.assert_called_once_with([self.png])
