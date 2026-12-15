"""Small artificial logs for the offline journal. No campaign data required."""
import unittest

from standard_journal import entries, timeouts


class TestJournal(unittest.TestCase):
    def setUp(self):
        self.log = """## Journal
| 1–3 | Opened a [report](README.md). | 3–7, `s00005` |
| 3–4 | Saved after moving. | 8–9, `trial` |
## Issues
"""
        self.live = [dict(name="initial", step=2), dict(name="s00005", step=6),
                     dict(name="report", step=8, save="trial")]

    def parse(self, log):
        return list(entries(log, self.live, 9))

    def test_capture_labels_and_save_names(self):
        opening, first, second = self.parse(self.log)
        self.assertEqual((opening["end"], first["start"]), (2, 3))
        self.assertEqual(first["note"], "Opened a report.")
        self.assertEqual(second["featured"], ["trial"])

    def test_bad_boundaries(self):
        for new in ("7–9", "9–9", "8–8"):
            with self.subTest(new=new), self.assertRaises(ValueError):
                self.parse(self.log.replace("8–9", new))

    def test_missing_or_misplaced_images(self):
        for key in ("missing", "trial", "initial"):
            with self.subTest(key=key), self.assertRaises(ValueError):
                self.parse(self.log.replace("s00005", key))
        with self.assertRaises(ValueError):
            self.parse(self.log.replace("3–7", "3–5").replace("8–9", "6–9"))

    def test_timeout_must_link_same_battle(self):
        lines = list(range(10, 17))
        log = "\n".join(f"| {i} | Town | {i} | {i+1} | `picture{i}` |" for i in lines)
        live = [dict(step=i+1, turn=i, trace=["game.doCombat"], name=f"picture{i}") for i in lines]
        timeouts(log, lines, live)
        self.assertEqual([f["draw"]["line"] for f in live], lines)
        for key, value in (("trace", ["game.endCampaign"]), ("step", 4), ("name", "other"), ("turn", 13)):
            with self.subTest(key=key), self.assertRaises(ValueError):
                timeouts(log, lines, [{**live[0], key: value}, *live[1:]])
        with self.assertRaises(ValueError):
            timeouts(log, lines[:-1], live)
