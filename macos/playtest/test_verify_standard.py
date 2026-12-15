"""Synthetic command and checkpoint pairs. No game data required."""
from contextlib import redirect_stdout
import gzip
from io import StringIO
import json
from pathlib import Path
import tempfile
import unittest

from verify_standard import campaign_result, checkpoint, stalemate_lines, verify_stalemates


class TestResult(unittest.TestCase):
    def test_requires_campaign_score(self):
        for trace in (None, ["game.doCombat"], ["score.", "main.runMainMenu"],
                      ["game.finishConquest"], ["game.doSpellOfMasteryVictory"]):
            with self.subTest(trace=trace):
                self.assertIsNone(campaign_result(dict(trace=trace, defeated=False)))

    def test_stalemates(self):
        lines = [
            "log.go:21: [INFO] Defender wins!",
            "log.go:21: [INFO] Combat exceeded maximum number of turns, defender wins\n",
            "log.go:21: [INFO] Attacker wins!",
            "log.go:21: [INFO] Stalemate. The defenders hold the field.\n",
            "log.go:21: [DEBUG] Stalemate. The defenders hold the field.",
        ]
        self.assertEqual(stalemate_lines(lines), [2, 4])
        self.assertIsNone(campaign_result(dict(trace=["game.doCombat"], defeated=True)))
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            with self.assertRaisesRegex(ValueError, "Missing battle log"):
                verify_stalemates(root, 0)
            (root/"play.log").write_text("\n".join(s.strip() for s in lines))
            with self.assertRaisesRegex(ValueError, "found 2"):
                verify_stalemates(root, 1)
            with redirect_stdout(StringIO()) as out:
                verify_stalemates(root, 2)
            self.assertIn("2 on lines 2, 4", out.getvalue())

    def test_conquest(self):
        row = dict(trace=["score.", "game.endCampaign", "game.finishConquest"])
        self.assertEqual(campaign_result(row), "Conquest")
        self.assertEqual(campaign_result(dict(row, defeated=False)), "Victory by conquest")
        self.assertEqual(campaign_result(dict(row, defeated=True)), "Defeat by conquest")

    def test_mastery_needs_visual_winner_check(self):
        row = dict(trace=["score.", "game.endCampaign", "game.doSpellOfMasteryVictory"],
                   defeated=False)
        self.assertEqual(campaign_result(row), "Spell of Mastery")


class TestCheckpoint(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.root = Path(folder.name)
        self.row = dict(action={"Save": "regular"}, step=10, player=0, turn=6, wide=True,
                        depth=1, pending=0, cities=[{}], gold=[55], mana=[13])
        self.path = self.root/"regular.magic-save"
        self.state = {"turn": 6, "current-player": 0,
                      "players": [dict(human=True, gold=55, mana=13, cities=[{}])]}

    def write(self):
        with gzip.open(self.path, "wt") as f:
            json.dump(self.state, f)

    def test_reject_missing(self):
        with self.assertRaises(ValueError):
            checkpoint(self.root, self.row, set())
        self.row["saved"] = "regular"
        with self.assertRaises(ValueError):
            checkpoint(self.root, self.row, set())

    def test_content_and_deduplication(self):
        self.row["saved"] = "regular"
        self.write()
        requests = set()
        self.assertEqual(self.state, checkpoint(self.root, self.row, requests))
        with self.assertRaises(ValueError):
            checkpoint(self.root, self.row, requests)
        for key, value in (("turn", 7), ("gold", [43]), ("mana", [3]), ("cities", []),
                           ("player", 1), ("saved", "other"), ("pending", 1)):
            with self.subTest(key=key), self.assertRaises(ValueError):
                checkpoint(self.root, {**self.row, key: value}, set())

    def test_event_refusal(self):
        self.row.update(wide=False, depth=2, pending=3)
        self.assertIsNone(checkpoint(self.root, self.row, set()))
        self.write()
        with self.assertRaises(ValueError):
            checkpoint(self.root, self.row, set())

    def test_unrequested(self):
        self.row.update(action={"Save": ""}, saved="regular")
        with self.assertRaises(ValueError):
            checkpoint(self.root, self.row, set())
