"""Verify the archived campaign after moving it or clearing the build cache."""
from collections import Counter
import csv
import hashlib
import json
from pathlib import Path

from gallery import dest, framesize, root
from resume import read_checkpoint


def table(name):
    with (dest/name).open(newline="") as fp:
        return list(csv.DictReader(fp, delimiter="\t"))


def require(condition, message):
    if not condition:
        raise ValueError(message)


def verify():
    frames = {}
    kinds = Counter()
    for f in table("captures.tsv"):
        name = f["Capture"]
        require(name not in frames, "Duplicate frame "+name)
        require(framesize(dest/"frames"/(name+".png"))==(2560,1440), "Size of "+name)
        frames[name] = f
        kinds[f["Type"]] += 1

    # The load path and the direct HD start end differently. The preserved
    # quest recording is the direct start, which exits after the final fade.
    history = [json.loads(line) for line in (dest/"commands.jsonl").read_text().splitlines()]
    previous, ticks, shots = 1, 0, 0
    for i, h in enumerate(history):
        require(i==h["step"] and h["turn"] in (previous,previous+1), f"Discontinuity at {i}")
        require(h["ended"]==(i==len(history)-1), f"Unexpected termination state at {i}")
        require(ticks<h["ticks"]<=ticks+h["command"]["Ticks"], f"Unexpected ticks at {i}")
        previous,ticks = h["turn"],h["ticks"]
        if name := h["command"]["Shot"]:
            frame = frames["quest/"+name]
            require((int(frame["Step"]),int(frame["Turn"]))==(i,previous), f"Frame at {i}")
            shots += 1
    require(shots==kinds["Campaign"], "Unindexed campaign frame")
    require((len(history),previous,ticks)==(18569,1356,1519480), "Incomplete quest campaign")
    require("game.doSpellOfMasteryVictory" in history[18542]["phase"], "Missing victory")
    require("mastery.SpellOfMasteryEndScreen.func1" in history[18566]["phase"], "Missing closing sequence")
    print(f"{previous:,} turns, {len(history):,} commands, {len(frames):,} native images")

    entries = json.loads((dest/"surfaces.json").read_text())
    ids = {s["id"] for s in entries}
    require(len(entries)==len(ids)==len(table("surfaces.tsv")), "Surface register mismatch")
    for s in entries:
        for path in s["source"]:
            require((root/path).is_file(), "Missing source "+path)
        for ref in (s["before"],s["after"],s["observed"]):
            if ref:
                require(s["id"] in frames[ref]["IDs"].split(), "Missing link "+s["id"])
    for file in table("changed-files.tsv"):
        path = root/file["Path"]
        if not path.is_file() and file["Path"] == "game/magic/skin/tidings.png":
            # The subsequent coverage audit moved this exact sheet out of the game.
            path = root/"macos/art/archive/tidings.png"
            require(hashlib.sha256(path.read_bytes()).hexdigest() ==
                    "c81d2b30f58b0e060c4b4961cfdc32499e1460cacab43032e59dd2bddf787385",
                    "Archived tidings sheet differs from the Quest recording")
        require(path.is_file(), "Missing file "+file["Path"])
        require(set(file["Register IDs"].split())<=ids, "Bad register link in "+file["Path"])
    for name in ["surfaces.tsv","changed-files.tsv","README.md","changes.md","journal.md"]:
        require((root/"macos/playtest"/name).read_bytes()==(dest/name).read_bytes(), "Outdated "+name)
    print(f"{len(entries):,} documented states and {len(table('changed-files.tsv')):,} files checked")

    saves = table("checkpoints.tsv")
    present = 0
    for row in saves:
        try:
            read_checkpoint(row["ref"],int(row["turn"]))
        except ValueError:
            if row["state"]!="superseded":
                raise
        else:
            require(row["state"]=="available", "Incorrect checkpoint status "+row["ref"])
            present += 1
    require(sum(row["state"]=="available" and row["ref"].startswith("quest/") for row in saves)==514,
            "Missing quest save")
    print(f"{present} saves verified by digest and turn, {len(saves)-present} superseded entries rejected")


if __name__=="__main__":
    verify()
