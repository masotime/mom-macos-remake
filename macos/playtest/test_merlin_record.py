"""Synthetic expedition receipts. No saves or game data required."""
import json
from unittest import TestCase

from merlin_atlas import read_trials
from merlin_record import arrival, check_clear, check_treasure, library_change, opening_sites, outcome


class FieldNotesTest(TestCase):
    def test_books_add_research_options_without_teaching_them(self):
        def player(count, pool, known):
            return {"wizard": {"books": [dict(Magic="Sky", Count=count)]},
                    "research-pool-spells": pool, "known-spells": known}

        start = player(1, ["Wind", "Rain"], ["Wind"])
        pool = ["Wind", "Rain", "Storm", "Cloud"]
        books = ["Sky spellbook"]*2
        self.assertEqual(library_change(start, player(3, pool, ["Wind"]), books),
                         dict(before=2, after=4, known=1, added=["Cloud", "Storm"]))
        for other in [player(2, pool, ["Wind"]), player(3, pool, ["Wind", "Cloud"]),
                      player(3, pool+["Cloud"], ["Wind"]), player(3, pool[1:], ["Wind"])]:
            with self.assertRaises(ValueError):
                library_change(start, other, books)

    def test_trial_cannot_change_campaign_record(self):
        site = dict(location=["Myrror", 1, 2], kind="Dungeon", guards=["Ghouls"],
                    turn=5, items=["Reward"])
        trial = dict(site="Dungeon", key="Myrror-1-2", guards="Ghouls",
                     result="DefenderWin", troops=[["Scout", 1, 2]], after=[],
                     mana=[9, 5], skill=[3, 3], recovered=None, treasure=[],
                     log=[dict(Turn=1, Text="Defender wins!")])
        line = json.dumps(trial)
        self.assertEqual(read_trials([site], [line])[trial["key"]]["loot"], [])
        self.assertEqual(site["items"], ["Reward"])
        for lines in [[], [line, line], [json.dumps(dict(trial, treasure=["Extra"]))],
                      [json.dumps(dict(trial, guards="Different"))]]:
            with self.assertRaises(ValueError):
                read_trials([site], lines)

    def test_battle_sides(self):
        self.assertEqual([outcome(code, True) for code in (1, 2, 3, 4, 7)],
                         ["Won", "Lost", "Retreated", "Enemy fled", "Stalemate"])
        self.assertEqual([outcome(code, False) for code in (1, 2, 3, 4, 7)],
                         ["Lost", "Won", "Enemy fled", "Retreated", "Stalemate"])

    def test_delayed_spells_and_multiple_books(self):
        rewards = ["20 gold coins", "10 mana crystals", "Sky spellbook", "Sky spellbook",
                   "Retort  ·  Sailor", "Blue Stone", "White Stone", "Spell  ·  Storm"]
        before = dict(step=2, gold=[95], mana=[10], books=[dict(Magic="Sky", Count=2)],
                      retorts="[Trader]", known=["Wind"],
                      text=[[t] for t in ["Treasure", *rewards, "Continue"]])
        after = dict(before, gold=[115], mana=[20], books=[dict(Magic="Sky", Count=4)],
                     retorts="[Trader Sailor]", text=[["Holding Blue Stone  ·  Click"]])
        second = dict(after, text=[["Holding White Stone  ·  Click"]])
        last = dict(after, text=[], known=["Wind", "Storm"])
        self.assertEqual(check_treasure(before, [after, second, last]), rewards)
        for key in ("gold", "mana", "books", "retorts"):
            with self.assertRaises(ValueError):
                check_treasure(before, [dict(after, **{key: before[key]}), second, last])
        for follow in ([after, last], [after, second]):
            with self.assertRaises(ValueError):
                check_treasure(before, follow)

    def test_walk_in_does_not_follow_next_selected_group(self):
        first = dict(trace=["game.showEncounter"], selected=0, stacks=[[2, 7, ["Scout"]]])
        second = dict(selected=1, stacks=[[3, 7, ["Scout"]], [5, 3, ["Guard"]]],
                      army=[["Myrror"], ["Arcanus"]])
        self.assertEqual(arrival(first, second), ("Myrror", 3, 7))

    def test_tower_once_and_empty_lairs_still_matter(self):
        fog = [[1]*40 for _ in range(60)]
        p = {"wizard": dict(name="Scout", banner="green"), "arcanus-fog": fog,
             "myrror-fog": fog, "defeated": False, "casting-spell": ""}
        other = dict(wizard=dict(name="Rival", banner="red"), defeated=False, banished=False)
        tower = dict(x=12, y=3, data=dict(Encounter=dict(type="Tower", units=[])))
        cave = dict(x=4, y=5, data=dict(Encounter=dict(type="Cave", units=[])))
        state = dict(players=[p, other], arcanus=dict(extra=[tower, cave]), myrror=dict(extra=[tower]))
        sites = opening_sites(state)
        self.assertEqual(len(sites), 2)
        tower["data"] = {"Open Tower": {}}
        with self.assertRaisesRegex(ValueError, "Encounters"):
            check_clear(state, sites)
        state["arcanus"]["extra"].remove(cave)
        self.assertEqual(check_clear(state, sites), ["Rival"])
        other["defeated"] = True
        with self.assertRaisesRegex(ValueError, "live opponent"):
            check_clear(state, sites)
