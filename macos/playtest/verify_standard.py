"""Check the evidence for the standard High Elf campaign without opening enemy maps."""
import argparse
import gzip
import hashlib
import json
from pathlib import Path
import re

from gallery import base, framesize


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


def verify(run, binary, in_progress=False):
    verify_origin(json.loads((run/"origin.json").read_bytes()), binary)
    inputs = sorted((run/"in").glob("*.json"))
    replies = sorted((run/"out").glob("*.json"))
    require(inputs and len(inputs) == len(replies), "Wait for the last input to finish")
    seen, saves = set(), set()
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
            require(capital or not action["Button"] or "game.doInput" in previous_trace,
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
            if started and "game.endCampaign" in trace and not finished:
                finished = shot
        name = action["Save"]
        require(row.get("saved", "") == name, f"Missing checkpoint at {i}")
        if name:
            require(name not in saves and re.fullmatch(r"[\w-]+", name), "Bad checkpoint name")
            path = run/(name+".magic-save")
            require(path.is_file(), f"Missing {path.name}")
            saves.add(name)
            if capital is None:
                with gzip.open(path) as f:
                    capital = verify_start(json.load(f))
                require(started and turn == 0 and row["cities"][0][0] == capital,
                        "Checkpoint disconnected from opening")
    require(capital and (finished or (in_progress and not ended)),
            "Missing January checkpoint or campaign score screen")
    print(f"{capital}, turn {turn+1}, {len(inputs):,} commands, {len(seen):,} captures, "
          f"{len(saves)} saves, {ticks:,} ticks")
    print(f"Inspect the score at {finished}.png" if finished else "Still in progress")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("run")
    parser.add_argument("--binary", type=Path, default=base/"campaign-player")
    parser.add_argument("--in-progress", action="store_true")
    args = parser.parse_args()
    require(re.fullmatch(r"[\w-]+", args.run), "Use the run identifier")
    verify(base/args.run, args.binary, args.in_progress)
