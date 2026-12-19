"""Reconcile the finished Merlin expedition against the isolated field recorder.

Never run this during play. It compares post-game checkpoints, including terrain
and encounters outside the player's sight at the start of the expedition.
"""
from bisect import bisect_left
from collections import Counter
import gzip
import json
import re

from gallery import base
from verify_standard import require, verify, verify_high_elf_start

ROOT = base / "merlin24"
PLANES = ("Arcanus", "Myrror")


def preset_start(state, preset):
    require(state["turn"] == state["current-player"] == 0 and not state.get("training-scenario"),
            "Expected a fresh January, before orders")
    require(state["settings"] == dict(Difficulty=2, Opponents=4, LandSize=2, Magic=2,
                                      DisableRaiders=False), "Wrong game options")
    p, *rivals = state["players"]
    require(p["human"] and len(rivals) == 5 and
            all(not r["human"] and not r["defeated"] and not r["banished"] for r in rivals)
            and sum(r["wizard"]["banner"] == "brown" for r in rivals) == 1,
            "Expected one human, four rivals and the independent faction")
    w = p["wizard"]
    require(w["name"] == "Merlin" and all(w[k] == preset[k] for k in ("name", "base", "books", "retorts")),
            "Wrong preset")
    require(set(p["known-spells"]) == set(preset["starting-spells"]) | {"Magic Spirit", "Spell of Return"}
            and set(preset["research-spells"]) <= set(p["research-pool-spells"]), "Preset spells differ")
    return verify_high_elf_start(p)


def squares(state, kind):
    for plane in PLANES:
        for entry in state[plane.lower()]["extra"]:
            if kind in entry["data"]:
                yield (plane, entry["x"], entry["y"]), entry["data"][kind]


def opening_sites(state):
    sites = {}
    for (plane, x, y), encounter in squares(state, "Encounter"):
        kind = encounter["type"]
        location = ("Both" if kind == "Tower" else plane, x, y)
        site = sites.setdefault(location, dict(location=location, kind=kind, planes=[],
                                              guards=sorted(u["name"] for u in encounter["units"] or [])))
        require(plane not in site["planes"], f"Duplicate site at {location}")
        site["planes"].append(plane)
    require(all(s["planes"] == list(PLANES) for s in sites.values() if s["kind"] == "Tower"),
            "Unpaired tower")
    return sites


def check_clear(state, sites):
    p = state["players"][0]
    for plane in PLANES:
        fog = p[plane.lower()+"-fog"]
        require(len(fog) == 60 and all(len(c) == 40 and min(c) > 0 for c in fog),
                f"Unexplored square on {plane}")
    require(not list(squares(state, "Encounter")), "Encounters remain")
    require({loc for loc, _ in squares(state, "Magic Node")}
            == {loc for loc, s in sites.items() if s["kind"].endswith(" Node")}, "Missing node")
    require({loc for loc, _ in squares(state, "Open Tower")}
            == {(plane, x, y) for (z, x, y) in sites if z == "Both" for plane in PLANES},
            "Tower closed on one or both planes")
    rivals = [r["wizard"]["name"] for r in state["players"][1:] if
              r["wizard"]["banner"] != "brown" and not (r["defeated"] or r["banished"])]
    require(rivals and not p["defeated"] and "Spell of Mastery" != p["casting-spell"],
            "Expected a live opponent and no Mastery attempt by Merlin")
    return rivals


def outcome(code, attacking):
    if code == 7:
        return "Stalemate"
    require(code in (1, 2, 3, 4), f"Unknown combat result {code}")
    if code < 3:
        return "Won" if (code == 1) == attacking else "Lost"
    return "Retreated" if (code == 3) == attacking else "Enemy fled"


def labels(row):
    return [line[0] for line in row["text"] or []]


def books(row):
    return Counter({e["Magic"]: e["Count"] for e in row["books"]})


def check_treasure(before, follow):
    """Check amounts at acceptance and delayed deliveries through the same turn."""
    items = labels(before)[1:-1]
    require(items and follow, f"Missing treasure or receipt at {before['step']}")
    after = follow[0]
    adds = Counter()
    retorts = []
    expected = set(before["known"])
    expected_items = []
    gold = mana = 0
    for item in items:
        if item.endswith(" gold coins"):
            gold += int(item.split()[0])
        elif item.endswith(" mana crystals"):
            mana += int(item.split()[0])
        elif item.endswith(" spellbook"):
            adds[item.split()[0]] += 1
        elif item.startswith("Retort  ·  "):
            retorts.append(item.split("  ·  ")[1])
        elif item.startswith("Spell  ·  "):
            spell = item.split("  ·  ")[1]
            require(spell not in expected, f"Already knew {spell}")
            expected.add(spell)
        elif item.startswith("Prisoner  ·  "):
            hero = item.split("  ·  ")[1]
            require(any(hero in stack[2] for r in follow for stack in r.get("stacks") or []),
                    f"Missing rescued {hero}")
        else:
            expected_items.append(item)
    for key, amount in (("gold", gold), ("mana", mana)):
        require(after[key][0] == before[key][0]+amount, f"Wrong {key} at {before['step']}")
    require(books(after) == books(before)+adds, f"Book mismatch at {before['step']}")
    wanted = " ".join([before["retorts"][1:-1], *retorts]).strip()
    require(after["retorts"] == f"[{wanted}]", f"Retort mismatch at {before['step']}")
    require(any(expected <= set(r.get("known") or []) for r in follow), f"Missing spell at {before['step']}")
    for row in follow:
        if expected_items and any(s.startswith(f"Holding {expected_items[0]}  ·") for s in labels(row)):
            expected_items.pop(0)
    require(not expected_items, f"Missing vault items {expected_items}")
    return items


def arrival(before, row):
    """A walk-in moves the selected stack and may immediately select a different one."""
    require("game.showEncounter" in (before["trace"] or []), "Missing exploration prompt")
    i = before["selected"]
    x, y, army = row["stacks"][i][:3]
    require(army == before["stacks"][i][2] and [x, y] != before["stacks"][i][:2], "No arrival")
    return row["army"][i][0], x, y


def load(path):
    with gzip.open(path) as stream:
        return json.load(stream)


def library_change(before, after, items):
    """Bracket a book-only find with saves. New options must still need research."""
    awards = Counter(item.removesuffix(" spellbook") for item in items)
    old, new = (books(p["wizard"]) for p in (before, after))
    require(new == old + awards, "Wrong books between checkpoints")
    old_pool, new_pool = (set(p["research-pool-spells"]) for p in (before, after))
    require(old_pool < new_pool, "Library lost entries or did not grow")
    require(len(old_pool) == len(before["research-pool-spells"]) and
            len(new_pool) == len(after["research-pool-spells"]), "Duplicate research entry")
    known = set(before["known-spells"])
    require(known == set(after["known-spells"]) and known <= old_pool,
            "Spells learned between book checkpoints")
    return dict(before=len(old_pool), after=len(new_pool), known=len(known),
                added=sorted(new_pool-old_pool))


def collect(run):
    """Index battles from resolved outcomes, never from inferred map control."""
    sites = opening_sites(load(run/"ara.magic-save"))
    battles, shots, extras, checkpoints = [], [], {}, []
    active = pending = explored = previous = None
    first_clear = None
    started = scored = False
    for path in sorted((run/"out").glob("*.json")):
        row = json.loads(path.read_bytes())
        i, turn = row["step"], row["turn"]+1
        if row.get("saved"):
            checkpoints.append((i, run/(row["saved"]+".magic-save")))
        trace = row["trace"] or []
        started |= "player" in row
        if "game.endCampaign" in trace and "game.doSpellOfMasteryVictory" in trace:
            scored |= turn == 720 and {"Defeat", "Merlin", "265 pts"} <= set(labels(row))
        if first_clear is None and row.get("casting"):
            require(row["casting"][0] != "Spell of Mastery", f"Premature Mastery attempt at {i}")
        if row.get("explored") == [2400, 2400] and not explored:
            explored = turn
        for plane, x, y, kind, *status in row.get("sites") or []:
            if not status and (plane, x, y) not in sites and ("Both", x, y) not in sites:
                extras.setdefault((plane, x, y), (turn, kind))
        if explored and not first_clear and row.get("saved") and all(
                len(item) == 5 for item in row["sites"]):
            first_clear = row
        name = row["action"]["Shot"]
        if name:
            shots.append(dict(step=i, turn=turn if started else 0, name=name,
                              screen=trace[0] if trace else "Overland",
                              title=" · ".join(labels(row)[:3])[:120]))
        if board := row.get("battle"):
            if active is None:
                active = dict(start=i, field=board["field"], sides=[
                    [u[0] for u in side or []] for side in board["armies"]])
        for field, code, rounds, lines in row.get("results") or []:
            plane, x, y, attacking, _ = field
            location = (plane, x, y)
            guard = "game.doEncounter" in trace
            if guard and ("Both", x, y) in sites:
                location = ("Both", x, y)
            require(not guard or (attacking and location in sites), f"Unknown site at {i}")
            require(not active or active["field"] == field, f"Unmatched fight at {i}")
            log = [[e["Turn"], e["Text"]] for e in lines or []]
            spells = [re.split(" casts? ", text, maxsplit=1) for _, text in log if re.search(" casts? ", text)]
            battle = dict(step=i, start=active["start"] if active else i, turn=turn, plane=plane,
                          location=location, attacking=attacking, result=outcome(code, attacking),
                          rounds=rounds, log=log, spells=spells, sides=active["sides"] if active else [],
                          site=sites[location]["kind"] if guard else "")
            battles.append(battle)
            if guard and battle["result"] == "Won":
                require(not pending, "Prior victory missing its reward")
                pending = battle
            active = None
        if "game.doTreasurePopup" in trace and "game.doTreasurePopup" not in (previous["trace"] or []):
            if pending:
                require(pending["turn"] == turn, f"Unexpected reward turn at {i}")
                key = pending["location"]
            else:
                key = arrival(previous, row)
                require(not sites[key]["guards"], f"Unrecorded guardian victory at {i}")
            require("items" not in sites[key], f"Duplicate reward at {i}")
            follow = []
            for j in range(i+1, i+100):
                candidate = json.loads((run/f"out/{j:06}.json").read_bytes())
                if candidate["turn"] != row["turn"] or candidate.get("results"):
                    break
                if "game.doTreasurePopup" in (candidate["trace"] or []):
                    if follow:
                        break
                    continue
                follow.append(candidate)
                if not candidate["trace"]:
                    break
            sites[key].update(turn=turn, step=i, items=check_treasure(row, follow))
            pending = None
        previous = row
    require(not active and not pending and previous["ended"], "Unfinished battle, treasure or campaign")
    require(first_clear and first_clear["turn"]+1 == 606, "Missing all-clear checkpoint")
    clear = load(run/(first_clear["saved"]+".magic-save"))
    rivals = check_clear(clear, sites)
    latest = load(run/"autosave.magic-save")
    require(latest["turn"] > clear["turn"], "Stale autosave")
    check_clear(latest, sites)
    require(explored == 514 and len(battles) == 198 and len(sites) == 93
            and sum("items" in s for s in sites.values()) == 46, "Unexpected coverage")
    require(len(shots) == 784 and scored, "Missing frames or final Mastery score")
    growth = {}
    for site in sites.values():
        items = site.get("items", [])
        if not any(item.endswith(" spellbook") for item in items):
            continue
        j = bisect_left(checkpoints, (site["step"],))
        require(0 < j < len(checkpoints), "Missing saves around spellbook reward")
        before, after = (load(path)["players"][0] for _, path in checkpoints[j-1:j+1])
        site["library"] = library_change(before, after, items)
        growth[site["turn"]] = len(site["library"]["added"])
    require(growth == {457: 9, 505: 5, 523: 4, 606: 8}, "Wrong research gains from books")
    print("New research options from spellbooks by turn", dict(sorted(growth.items())))
    print(f"Surveyed T{explored}. No encounters on T{clear['turn']+1} or T{latest['turn']+1}. "
          f"Survivors at clearance: {', '.join(rivals)}")
    print(f"{len(sites)} opening sites. Additional observations outside opening inventory: {extras}")
    print("Battle outcomes", Counter(b["result"] for b in battles))
    print("Guardian fights", Counter(b["result"] for b in battles if b["site"]))
    print("Casts", sum(len(b["spells"]) for b in battles))
    return dict(sites=list(sites.values()), battles=battles, frames=shots, maps=first_clear["map"])


def audit(root=ROOT):
    run = root/"atlas"
    preset, = (run/"home").rglob("WizardPresets/*.json")
    custom = json.loads(preset.read_bytes())
    require("main.runNewWizard • select preset" in json.loads((run/"out/000018.json").read_bytes())["trace"],
            "Missing Select Preset")
    verify(run, root/"campaign-player", expect_stalemates=1, opening=lambda s: preset_start(s, custom))
    return collect(run)


if __name__ == "__main__":
    audit()
