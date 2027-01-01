"""Synthetic cases run everywhere. Set MOM_DATA to check a private installation."""
import os
from pathlib import Path
import shutil
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import patch
import zipfile

from . import pack, script


class ScriptTest(unittest.TestCase):
    def test_addresses(self):
        for raw, wanted in [
            (b"\x80, tell me!", "Tell me!"),
            (b"Take care, \x80.", "Take care."),
            (b"Come, \x80, sit.", "Come, sit."),
        ]:
            self.assertEqual(script.spoken("01.02", raw, "Elder"), wanted)
            self.assertIn("Nova", script.spoken("01.02", raw, "Elder", "Nova"))

    def test_subjects(self):
        pair = b"\x81 and \x80 will depart."
        self.assertEqual(script.spoken("52.04", pair, "Sky"), "You and I will depart.")
        self.assertEqual(script.spoken("52.04", pair, "Sky", "Oak"), "Sky and Oak will depart.")
        self.assertEqual(script.spoken("09.05", b"I defended \x83.", "Sky"), "I defended my city.")
        with self.assertRaises(ValueError):
            script.spoken("99.99", b"Price \xfe", "Sky")

    def test_reject_unknown_sources(self):
        with self.assertRaises(ValueError):
            list(script.records(bytes(80)))
        with self.assertRaises(ValueError):
            list(script.offers(bytes(447)))

    def test_pronunciation_spelling(self):
        take = script.spoken("08.04", b"A sensless raid in our terrritory angrered me.", "Sky")
        self.assertEqual(take, "A senseless raid in our territory angered me.")
        self.assertEqual(script.spoken("07.02", b"Still ammassing books?", "Sky"), "Still amassing books?")
        self.assertEqual(script.spoken("25.01", b"Move closes to me.", "Sky"), "Move closer to me.")
        self.assertEqual(script.spoken("01.01", b"The gate closes today.", "Sky"), "The gate closes today.")

    @unittest.skipUnless(os.environ.get("MOM_DATA"), "requires private Classic data")
    def test_local_cast(self):
        source = Path(os.environ["MOM_DATA"])
        names = pack.names(source)
        self.assertEqual(len(names), 1828)
        for actor in range(len(script.CAST)):
            takes = list(script.script(source, actor))
            self.assertEqual(len(takes), len(names))
            self.assertEqual({t.cue + ".ogg" for t in takes}, names)
            self.assertEqual(sum(len(t.cue) == 25 for t in takes), 102 * 14)
            for t in takes:
                self.assertTrue(t.text.isprintable() and t.text.isascii(), t.cue)
                self.assertNotIn("  ", t.text, t.cue)


class ArchiveTest(unittest.TestCase):
    def setUp(self):
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.root = Path(folder.name)
        self.bank = self.root / "WizardVoices" / "00.zip"
        self.ogg = self.root / "main.ogg"
        self.names = {"main.ogg"}
        # Header for format checks only. Decoding is exercised by the Go tests.
        self.ogg.write_bytes(b"OggS\x00\x02" + bytes(20) + b"\x01\x1e\x01vorbis"
                             + bytes(4) + b"\x01\x44\xac\x00\x00" + bytes(14))

    def test_package_only_expected_takes(self):
        (self.root / "scratch").write_bytes(b"not speech")
        pack.build_bank(self.root, self.bank, self.names)
        with zipfile.ZipFile(self.bank) as bank:
            self.assertEqual(bank.namelist(), ["main.ogg"])
            self.assertEqual(bank.read("main.ogg"), self.ogg.read_bytes())
        (self.bank.parent / "other.zip").write_bytes(b"ignore")
        target = self.root / "GameData"
        target.mkdir()
        with patch.dict(os.environ, {"MOM_VOICES": str(self.bank.parent)}), \
                patch.object(pack, "names", return_value=self.names):
            pack.include_voices(self.root, target, shutil.copyfile)
        self.assertEqual([f.name for f in (target / "WizardVoices").iterdir()], ["00.zip"])

    def test_studio_follows_the_installed_cast(self):
        from ..build import studio_dialogue

        target = self.root / "Studio"
        target.mkdir()
        studio_dialogue(self.root, target)
        self.assertEqual(list(target.iterdir()), [])

        pack.build_bank(self.root, self.bank, self.names)
        (self.bank.parent / "14.zip").write_bytes(b"unrelated")
        (self.bank.parent / "unused.txt").write_bytes(b"notes")
        (self.root / "DIPLO131.DAT").write_bytes(b"prompt")
        with patch.dict(os.environ, {"MOM_VOICES": str(self.root / "elsewhere")}):
            studio_dialogue(self.root, target)
        self.assertEqual({str(f.relative_to(target)) for f in target.rglob("*") if f.is_file()},
                         {"DIPLO131.DAT", "WizardVoices/00.zip"})
        self.assertEqual((target / "WizardVoices/00.zip").read_bytes(), self.bank.read_bytes())
        self.assertEqual((target / "DIPLO131.DAT").read_bytes(), b"prompt")

    def test_rejected_replacement_leaves_old_bank(self):
        pack.build_bank(self.root, self.bank, self.names)
        before = self.bank.read_bytes()
        self.ogg.write_bytes(bytes(100))
        with self.assertRaises(ValueError):
            pack.build_bank(self.root, self.bank, self.names)
        self.assertEqual(before, self.bank.read_bytes())
        with self.assertRaises(ValueError):
            pack.check_bank(self.bank, {"other.ogg"})

    def test_optional_bank(self):
        with patch.dict(os.environ, {"MOM_VOICES": str(self.root)}):
            pack.include_voices(self.root, self.root, self.fail)
        self.assertFalse(self.bank.parent.exists())


if __name__ == "__main__":
    unittest.main()
