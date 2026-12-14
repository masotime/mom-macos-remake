"""Check a recovered HD source tree and optionally compare its locally rebuilt opening."""

import argparse
import csv
import hashlib
import json
from pathlib import Path
import sys

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent
sys.path.insert(0, str(HERE / "coverage"))
from assets import embeds


def table(path):
    with path.open(encoding="utf-8", newline="") as stream:
        return list(csv.DictReader(stream, delimiter="\t"))


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def check_files(rows):
    expected = {}
    for row in rows:
        file = Path(row["File"])
        if file in expected or file.is_absolute() or ".." in file.parts:
            raise ValueError(f"Invalid or repeated asset path {file}")
        expected[file] = row
        path = ROOT / file
        if path.stat().st_size != int(row["Bytes"]) or digest(path) != row["SHA256"]:
            raise ValueError(f"Changed asset {file}")
    return set(expected)


def check_art():
    files = check_files(table(HERE / "coverage/assets.tsv"))
    current = set(embeds(ROOT))
    if current != files:
        raise ValueError(f"Go embed inputs differ from the inventory {sorted(current ^ files)}")
    print(f"Verified {len(files):,} embedded assets, including the animation sheets.")

    scenes = table(HERE / "art/figure/scenes.tsv")
    check_files(scenes)
    models = {r["Model"] for r in table(ROOT / "game/magic/combat/hdart/roster.tsv")}
    if {s["Model"] for s in scenes} != models | {"ramparts"} or len(scenes) != len(models) + 1:
        raise ValueError("Blender scenes do not cover the roster and ramparts")
    print(f"Verified {len(models)} editable unit scenes and the ramparts.")


def check_movie(app):
    movie = app / "Contents/Resources/GameData/IntroHD"
    manifest = json.loads((movie / "index.json").read_text())
    if manifest["source"] != digest(movie.parent / "INTRO.LBX"):
        raise ValueError("Restoration belongs to different game data")
    rows = table(HERE / "opening/frames.tsv")
    frames = {}
    images = {}
    for row in rows:
        scene = int(row["Scene"].removeprefix("OP")) - 1
        slot = f"{scene:02d}-{int(row['Frame']):02d}"
        frames[slot] = row["Frame key"]
        images[row["Frame key"]] = row["Restored PNG SHA256"]
    if manifest["frames"] != frames or manifest["sha256"] != images:
        raise ValueError("The local opening differs from the recorded HD restoration")
    for key, expected in images.items():
        if digest(movie / (key + ".png")) != expected:
            raise ValueError(f"Damaged opening image {key}")
    print(f"Verified all {len(frames)} restored frames ({len(images)} distinct images).")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--app", type=Path, help="also verify the HD movie inside this local app")
    args = parser.parse_args()
    check_art()
    if args.app:
        check_movie(args.app)
