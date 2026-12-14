"""Check a 2560 × 1440 Metal readback at the midpoint of every movie exposure."""
import argparse
import json
from pathlib import Path
import subprocess
import tempfile

from evidence import check, read
from register import ROOT, tsv
from report import sha
from verify import png


def table(stage, data):
    images = stage / "frames"
    pack = data / "IntroHD"
    index = json.loads((pack / "index.json").read_text())
    check(index["source"] == sha(data / "INTRO.LBX"), "Movie and game data differ")
    with tempfile.TemporaryDirectory() as tmp:
        # Recompute palette-aware keys from the game data, independent of the manifest.
        subprocess.run(["go", "run", "-mod=readonly", "./macos/opening", data, tmp], cwd=ROOT, check=True)
        keys = {p.stem[:5]: p.stem[6:] for p in Path(tmp).glob("*.png")}
    check(len(keys) == 330 and keys == index["frames"], "Unexpected exposure sequence")
    check(len(set(keys.values())) == 206 and set(keys.values()) == set(index["sha256"]), "Missing restoration")
    for key, digest in index["sha256"].items():
        png((pack / (key+".png"), digest, 1280, 800))

    log = (stage / "logs/opening.txt").read_text().splitlines()
    captures = [line[6:] for line in log if line.startswith("FRAME ")]
    check(log[-1] == "COMPLETE" and captures == sorted(keys), "Incomplete render")
    check(not any(line.startswith("SOURCE ") for line in log), "Movie used a source frame")
    check({p.stem for p in images.glob("*.png")} == set(keys), "Extra or missing PNG")
    readings = read(stage / "pixels.tsv")
    scores = {row["capture"]: [int(row["corners"+s]) for s in ("3", "5", "", "10")] for row in readings}
    check(len(readings) == len(keys) and scores.keys() == keys.keys(), "Incomplete scan")
    rows = [["Scene", "Frame", "Exposure", "Frame key", "Restored PNG SHA256",
             "Metal PNG SHA256", "3 px", "5 px", "7 px", "10 px"]]
    distinct = set()
    for n, name in enumerate(captures):
        path = images / (name+".png")
        output = sha(path)
        png((path, output, 2560, 1440))
        distinct.add(output)
        check(max(scores[name]) < 7, f"Inspect frame {name} for enlarged blocks")
        key = keys[name]
        scene, frame = map(int, name.split("-"))
        rows.append([f"OP{scene+1:02}", frame, n, key, index["sha256"][key], output, *scores[name]])
    # Intro fades can give identical sources different displayed colors.
    check(len(distinct) >= len(index["sha256"]), "Distinct frames collapsed")
    print(len(captures), "exposures,", len(distinct), "distinct outputs, maximum scores",
          [max(v) for v in zip(*scores.values())])
    return tsv(rows)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("stage", type=Path)
    parser.add_argument("--write", action="store_true", help="record the reviewed film checksums")
    args = parser.parse_args()
    report = ROOT / "macos/opening/frames.tsv"
    current = table(args.stage.resolve(strict=True), ROOT / "dist/Master of Magic HD.app/Contents/Resources/GameData")
    if args.write:
        report.write_text(current)
    else:
        check(report.read_text() == current, "Movie has changed")
