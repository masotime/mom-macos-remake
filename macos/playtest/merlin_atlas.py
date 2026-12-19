"""Publish the Merlin report, combat log and local screenshots. No saves are copied."""
import argparse
from concurrent.futures import ThreadPoolExecutor
import csv
import json
from pathlib import Path
import re
import subprocess
from tempfile import TemporaryDirectory

from gallery import archive, here, publish_frames, root, screenshots
from merlin_record import audit, ROOT, require

DEST = root / "dist/Merlin 131"


def read_trials(sites, lines):
    """Validate the separate Auto experiments without adding battles or loot to the run."""
    expected = {"-".join(map(str, s["location"])): s for s in sites}
    trials = {}
    start = None
    for line in lines:
        r = json.loads(line)
        key = r["key"]
        require(key in expected and key not in trials, f"Unexpected trial {key}")
        s = expected[key]
        require(r["site"] == s["kind"] and r["guards"] == ", ".join(s["guards"]),
                f"Opening guardians differ at {key}")
        army = r["troops"], r["mana"][0], r["skill"][0]
        if start is None:
            start = army
        require(start == army, f"Different expedition at {key}")
        state = r["result"]
        fought = state != "NoCombat"
        require(state in ("AttackerWin", "DefenderWin", "NoCombat")
                and bool(s["guards"]) == fought and bool(r.get("log")) == fought
                and len(r["treasure"]) == int(state != "DefenderWin"),
                f"Trial result and award disagree at {key}")
        trials[key] = dict(result=state, party=r["troops"], survivors=r["after"],
                           mana=r["mana"], skill=r["skill"][0], recovered=r["recovered"] or [],
                           loot=r["treasure"], log=[[l["Turn"], l["Text"]] for l in r.get("log", [])])
    require(trials.keys() == expected.keys(), "Missing site trials")
    return trials


def preview(pair):
    """Small browser-friendly copies for readers without native JPEG XL."""
    ident, (path, _) = pair
    result = DEST/"preview"/(ident+".webp")
    if result.is_file() and result.stat().st_size:
        return
    result.parent.mkdir(exist_ok=True, parents=True)
    with TemporaryDirectory(dir=DEST) as work:
        if path.suffix == ".jxl":
            png = Path(work)/"capture.png"
            subprocess.run(["djxl", path, png, "--quiet"], check=True)
            path = png
        temp = Path(work)/"small.webp"
        subprocess.run(["cwebp", "-quiet", "-q", "86", "-m", "3", "-resize", "1280", "0",
                        path, "-o", temp], check=True)
        temp.replace(result)


def export(data):
    with (DEST/"sites.csv").open("w", newline="", encoding="utf-8") as stream:
        out = csv.writer(stream)
        out.writerow(["Plane", "X", "Y", "Site", "Initial guards", "Merlin reward turn",
                      "Receipt step", "Treasure", "Research pool before books",
                      "Research pool after books", "New research options"])
        for s in data["sites"]:
            pool = s.get("library", {})
            out.writerow([*s["location"], s["kind"], ", ".join(s["guards"]), s.get("turn"),
                          s.get("step"), " / ".join(s.get("items", [])), pool.get("before"),
                          pool.get("after"), " / ".join(pool.get("added", []))])
    with (DEST/"battles.csv").open("w", newline="", encoding="utf-8") as stream:
        out = csv.writer(stream)
        out.writerow(["Turn", "Result step", "Plane", "X", "Y", "Guardian site",
                      "Merlin's side", "Result", "Round", "Casts"])
        for b in data["battles"]:
            out.writerow([b["turn"], b["step"], b["plane"], *b["location"][1:], b["site"],
                          "Attack" if b["attacking"] else "Defense", b["result"], b["rounds"],
                          " / ".join(f"{caster} → {spell}" for caster, spell in b["spells"])])
    with (DEST/"spells.csv").open("w", newline="", encoding="utf-8") as stream:
        out = csv.writer(stream)
        out.writerow(["Turn", "Result step", "Round", "Caster", "Spell"])
        for b in data["battles"]:
            for turn, text in b["log"]:
                if re.search(" casts? ", text):
                    out.writerow([b["turn"], b["step"], turn, *re.split(" casts? ", text, maxsplit=1)])


def studio_takes(folder, spells):
    plots = {}
    (DEST/"studio").mkdir(exist_ok=True)
    with (folder/"index.tsv").open() as stream:
        for image, _, spell, variant, label, tick in csv.reader(stream, delimiter="\t"):
            if spell not in spells:
                continue
            require(re.fullmatch(r"\d+-\d+", image), f"Bad studio key {image}")
            archive(folder/(image+".jpg"), DEST/"studio"/(image+".jpg"))
            plots.setdefault(spell, {}).setdefault(variant, []).append([image, label, int(tick)])
    require(plots.keys() == spells, f"Missing Studio takes for {spells-plots.keys()}")
    return plots


def publish(data, studio):
    DEST.mkdir(parents=True, exist_ok=True)
    # Opening guardians against a copy of the last expedition. Keep out
    # of the three campaign CSVs, the receipt totals and the spell counts.
    trials = ROOT/"trials.jsonl"
    if trials.exists():
        with trials.open() as stream:
            data["trials"] = read_trials(data["sites"], stream)
    with (here/"merlin_checks.tsv").open() as stream:
        data["checks"] = [dict(name=r["frame"], turn=int(r["turn"]), title=r["inspection"],
                               commit=r["commit"]) for r in csv.DictReader(stream, delimiter="\t")]
    frames = {run+"/"+s["name"]: s for run, deck in
              (("atlas", data["frames"]), ("checks", data["checks"])) for s in deck}
    require(len(frames) == len(data["frames"])+len(data["checks"]), "Duplicate capture")
    files = publish_frames(frames, DEST, False, source=ROOT)
    for key, (src, dst) in files.items():
        require(dst.stat().st_size == src.stat().st_size > 0, f"Missing archive image {key}")
        frames[key]["path"] = dst.relative_to(DEST).as_posix()
        frames[key]["preview"] = "preview/"+key+".webp"
    with ThreadPoolExecutor(max_workers=4) as workers:
        list(workers.map(preview, files.items()))
    spells = {spell for battle in data["battles"] for _, spell in battle["spells"]}
    data["studio"] = studio_takes(studio, spells)
    export(data)
    template = (here/"merlin_atlas.html").read_text()
    payload = json.dumps(data, separators=(",", ":")).replace("<", r"\u003c")
    require(template.count("__DATA__") == 1, "Missing data marker")
    (DEST/"index.html").write_text(template.replace("__DATA__", payload), encoding="utf-8")
    print(f"Published {len(frames)} captures and {len(spells)} spells in {DEST/'index.html'}")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--studio", type=Path, default=ROOT/"effects")
    args = parser.parse_args()
    publish(audit(), args.studio)
