"""Tests use synthetic headers and a fake codec. No saved game or art is required."""
from pathlib import Path
import struct
import subprocess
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

    def encode(self, header="JPEG XL image, 2560x1440", data=b"encoded"):
        def fake(command, **kwargs):
            self.assertEqual(command[0], "cjxl")
            self.assertEqual(command[command.index("-d")+1], "0")
            command[2].write_bytes(data)

        with (patch.object(screenshots.subprocess, "run", fake),
              patch("shutil.which", return_value="installed"),
              patch.object(screenshots.subprocess, "check_output", return_value=header)):
            return screenshots._pack(self.png, screenshots.EFFORT)

    def test_fail_closed(self):
        self.assertEqual(self.encode("JPEG XL image, 320x200"), self.png)
        self.assertEqual(self.encode(data=b""), self.png)
        self.assertEqual(self.encode(data=b"x"*50), self.png)
        with self.assertRaises(ValueError):
            self.encode("invalid header")
        self.assertEqual(self.png.read_bytes(), self.data)
        self.assertEqual(list(self.folder.iterdir()), [self.png])

    def test_success_and_offline_index(self):
        self.png.chmod(0o600)
        self.assertEqual(self.encode(), self.jxl)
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
            self.encode()

    def test_rejected_capture_does_not_block_batch(self):
        second = self.folder/"second.png"
        second.write_bytes(self.data+b"more")

        def encode(command, **kwargs):
            if command[1] == self.png:
                raise subprocess.CalledProcessError(1, command)
            command[2].write_bytes(b"encoded")

        with (patch("shutil.which", return_value="installed"),
              patch.object(screenshots.subprocess, "run", side_effect=encode),
              patch.object(screenshots.subprocess, "check_output", return_value="JPEG XL image, 2560x1440")):
            self.assertEqual(screenshots.pack([self.png, second]), [self.png, second.with_suffix(".jxl")])
        self.assertEqual(self.png.read_bytes(), self.data)
        self.assertFalse(self.jxl.exists())

    def test_concurrent_change_preserves_source(self):
        info = self.png.stat()
        self.png.write_bytes(self.data+b"new screenshot")
        with self.assertRaises(RuntimeError):
            with (patch.object(screenshots, "clone", side_effect=lambda src, dst: dst.write_bytes(b"clone")),
                  patch.object(screenshots, "size", return_value=screenshots.SIZE)):
                screenshots._pack(self.png, screenshots.EFFORT, self.jxl, info)
        self.assertEqual(self.png.read_bytes(), self.data+b"new screenshot")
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

        def header(command, **kwargs):
            self.assertEqual(command[0], "jxlinfo")
            seen.append(command[1].name)
            return "JPEG XL image, 2560x1440"

        with (patch.object(screenshots, "png_reader", side_effect=AssertionError("no decode during archiving")),
              patch.object(screenshots.subprocess, "check_output", side_effect=header),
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
            self.assertEqual(self.encode(), self.png)
        self.assertEqual(self.png.read_bytes(), self.data)
        self.assertFalse(self.jxl.exists())

    def test_only_new_raw_screenshots(self):
        other = self.folder.parent/"art"
        other.mkdir()
        image = other/"asset.png"
        image.write_bytes(self.data)
        with self.assertRaises(ValueError):
            screenshots._pack(image, screenshots.EFFORT)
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
