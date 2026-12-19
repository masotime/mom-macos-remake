"""Check the evidence for the standard High Elf campaign without opening enemy maps."""
import argparse
import gzip
import hashlib
import json
from pathlib import Path
import re

from gallery import base, framesize, screenshots


def require(condition, message):
    if not condition:
        raise ValueError(message)


def verify_start(state):
    require(state["turn"] == state["current-player"] == 0, "Expected January before orders")
    require(not state.get("training-scenario"), "Training scenario")
    require(state["settings"] == dict(Difficulty=2, Opponents=3, LandSize=1, Magic=1,
                                      DisableRaiders=False), "Wrong game options")
    p, *rivals = state["players"]
    require(p["human"] and len(rivals) == 4 and
            all(not r["human"] and not r["defeated"] and not r["banished"] for r in rivals)
            and sum(r["wizard"]["banner"] == "brown" for r in rivals) == 1,
            "Expected one human, three rivals and the independent faction")
    w = p["wizard"]
    require(w["name"] == "Freya" and w["race"] == "High Elf"
            and w["books"] == [dict(Magic="Nature", Count=10)]
            and w["retorts"] == ["Nature Mastery"], "Unexpected wizard")
    return verify_high_elf_start(p)


def verify_high_elf_start(p):
    """Shared economic, garrison and fog checks for unassisted High Elf campaigns."""
    w = p["wizard"]
    require(w["race"] == "High Elf", "Expected High Elves")
    require((p["gold"], p["mana"], p["fame"]) == (75, 0, 0), "Opening resources")
    require(len(p["cities"]) == len(p["stacks"]) == 1, "Extra town or army")
    city = p["cities"][0]
    require(city["Race"] == w["race"] and city["Plane"] == "Arcanus"
            and (city["Population"], city["Farmers"], city["Workers"], city["Rebels"])
            == (4000, 3, 1, 0), "Opening population")
    # Barracks, Smithy, Builders Hall, Fortress and Summoning Circle.
    require(sorted(city["Buildings"]) == [1, 6, 30, 34, 35] and not city["Enchantments"]
            and not city["Production"], "Opening development")
    units = [u["unit"] for u in p["stacks"][0]["units"]]
    require(sorted(u["unit"]["name"] for u in units) == ["Spearmen", "Swordsmen"],
            "Unexpected garrison")
    x, y = city["X"], city["Y"]
    for u in units:
        require(u["unit"]["race"] == w["race"] and u["plane"] == city["Plane"]
                and (u["x"], u["y"]) == (x, y) and u["experience"] == 0
                and not u["enchantments"] and u["weapon-bonus"] == "none", "Unit bonus")
    for plane in ("arcanus", "myrror"):
        fog = p[plane+"-fog"]
        require(len(fog) == 60 and all(len(col) == 40 for col in fog), "Map dimensions")
        for i, column in enumerate(fog):
            for j, visibility in enumerate(column):
                dx = min(abs(i-x), 60-abs(i-x))
                visible = plane == "arcanus" and dx*dx + (j-y)**2 <= 5
                require(visibility == (2 if visible else 0), "Unexpected starting visibility")
    return city["Name"]


def verify_origin(origin, binary):
    cmd = origin["command"]
    require(origin["campaign"] and origin["title"] and not origin["panels"]
            and not origin["checkpoint"], "Expected a fresh campaign")
    require(len(cmd) == 4 and cmd[:3] == ["campaign-player", "-music=false", "-data"]
            and Path(cmd[3]).name == "GameData", "Nonstandard launch")
    with binary.open("rb") as f:
        require(hashlib.file_digest(f, "sha256").hexdigest() == origin["binary_sha256"],
                "Supply the recorded campaign binary with --binary")


def checkpoint(run, row, requests):
    """Mirror the recorder gate, then independently match the file to that turn."""
    i = row["step"]
    name = row["action"]["Save"]
    if not name:
        require("saved" not in row, f"Unrequested save at {i}")
        return None
    require(name not in requests and re.fullmatch(r"[a-zA-Z0-9_-]+", name), f"Bad checkpoint name at {i}")
    requests.add(name)
    path = run/(name+".magic-save")
    require(row.get("player") == 0 and "cities" in row, f"Checkpoint outside a human turn at {i}")
    if not row["wide"] or row["depth"] != 1 or row["pending"]:
        require("saved" not in row and not path.exists(), f"Unexpected save during an event at {i}")
        return None
    require(row.get("saved") == name and path.is_file(), f"Missing checkpoint {name} at {i}")
    with gzip.open(path) as f:
        state = json.load(f)
    p = state["players"][0]
    require(p["human"] and state["current-player"] == 0 and state["turn"] == row["turn"]
            and p["gold"] == row["gold"][0] and p["mana"] == row["mana"][0]
            and len(p["cities"]) == len(row["cities"]), f"Checkpoint mismatch at {i}")
    return state


def campaign_result(row):
    """The end of a battle and the Hall of Fame menu are both reachable mid-run."""
    trace = row["trace"] or []
    if "game.endCampaign" not in trace:
        return None
    if "game.finishConquest" in trace:
        # The old recorder only samples the human player on their own turn.
        if "defeated" in row:
            return "Defeat by conquest" if row["defeated"] else "Victory by conquest"
        return "Conquest"
    if "game.doSpellOfMasteryVictory" in trace:
        # The defeated flag doesn't tell us which wizard cast it.
        return "Spell of Mastery"
    return "Campaign score"


def stalemate_lines(log):
    """Both log formats record the round cap. Neither determines the campaign result."""
    messages = {
        "Combat exceeded maximum number of turns, defender wins",
        "Stalemate. The defenders hold the field.",
    }
    return [line for line, entry in enumerate(log, 1)
            if entry.rstrip().partition("[INFO] ")[2] in messages]


def verify_stalemates(run, expected):
    log = run/"play.log"
    if not log.exists():
        require(expected is None, "Missing battle log")
        return
    with log.open(encoding="utf-8", errors="replace") as f:
        lines = stalemate_lines(f)
    if expected is not None:
        require(len(lines) == expected, f"Expected {expected} stalemates, found {len(lines)}")
    details = " on lines " + ", ".join(map(str, lines)) if lines else ""
    print(f"Logged tactical stalemates: {len(lines)}{details}")


def verify(run, binary, in_progress=False, expect_stalemates=None, *, opening=verify_start):
    verify_origin(json.loads((run/"origin.json").read_bytes()), binary)
    inputs = sorted((run/"in").glob("*.json"))
    replies = sorted((run/"out").glob("*.json"))
    require(inputs and len(inputs) == len(replies), "Wait for the last input to finish")
    seen, requests, declined = set(), set(), []
    menu = options = wizard = started = finished = ended = False
    ticks = turn = 0
    capital = None
    for i, (src, dst) in enumerate(zip(inputs, replies)):
        action = json.loads(src.read_bytes())
        row = json.loads(dst.read_bytes())
        require(src.name == dst.name == f"{i:06}.json" and row["step"] == i and
                row["action"] == action and not ended, f"Input mismatch at {i}")
        ended = row["ended"]
        dt = row["ticks"] - ticks
        require(0 < dt <= action["Ticks"] and (ended or dt == action["Ticks"])
                and turn <= row["turn"] <= turn+1, f"Tick or turn gap at {i}")
        ticks, turn = row["ticks"], row["turn"]
        trace = row["trace"] or []
        if not started:
            menu |= "main.runMainMenu" in trace
            options |= menu and "main.runNewGame" in trace
            wizard |= options and any(s.startswith("main.runNewWizard") for s in trace)
            started = "player" in row
            require(not started or wizard, "Missing New Game path")
        elif not finished:
            require("player" in row, f"Campaign interrupted at {i}")
            # The extended field recorder takes read-only observations at (0, 0).
            observe = action["Button"] in ("peek", "scan") and action["X"] == action["Y"] == 0
            require(capital or observe or not action["Button"] or "game.doInput" in previous_trace,
                    "Take the January checkpoint before giving orders")
        else:
            require("player" not in row or "game.endCampaign" in trace,
                    "Unexpected gameplay after results")
        previous_trace = trace
        shot = action["Shot"]
        if shot and not ended:
            require(shot not in seen and re.fullmatch(r"[\w-]+", shot)
                    and framesize(run/"captures"/(shot+".png")) == (2560, 1440),
                    f"Bad capture at {i}")
            seen.add(shot)
            if started and not finished and (result := campaign_result(row)):
                finished = (result, shot)
        state = checkpoint(run, row, requests)
        if action["Save"] and state is None:
            require(capital and not finished and shot and trace and not action["Button"] and not ended,
                    f"Unconfirmed checkpoint at {i}")
            declined.append((i, action["Save"], trace[0]))
        elif state is not None and capital is None:
            capital = opening(state)
            require(started and turn == 0 and row["cities"][0][0] == capital,
                    "Checkpoint disconnected from opening")
    require(capital and (finished or (in_progress and not ended)),
            "Missing January checkpoint or campaign score screen")
    for i, name, screen in declined:
        print(f"Recorder declined {name} at step {i} during {screen}. No checkpoint written.")
    print(f"{capital}, turn {turn+1}, {len(inputs):,} commands, {len(seen):,} captures, "
          f"{len(requests)-len(declined)} verified saves, {ticks:,} ticks")
    if finished:
        verify_stalemates(run, expect_stalemates)
        result, shot = finished
        print(f"{result}. Inspect the score at {screenshots.resolve(run/'captures'/(shot+'.png')).name}")
    else:
        print("Still in progress")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("run")
    parser.add_argument("--binary", type=Path, default=base/"campaign-player")
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--in-progress", action="store_true")
    mode.add_argument("--expect-stalemates", type=int,
                      help="Check the number of tactical round limits in a completed run")
    args = parser.parse_args()
    require(re.fullmatch(r"[\w-]+", args.run), "Use the run identifier")
    verify(base/args.run, args.binary, args.in_progress, args.expect_stalemates)
