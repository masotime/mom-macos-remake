"""Export matched poses from the project paintings and the playable takes."""

import argparse
from ast import literal_eval
import base64
import json
from pathlib import Path
from zipfile import ZipFile

from wardrobe import CAST


ROOT = Path(__file__).resolve().parent
REELS = ROOT.parents[3] / "game" / "magic" / "cinema"
# Exposure numbers in the render, before camera moves or per-rival time scaling.
ROLES = [
    ("study", "Discovery", [("Read", 15), ("Open", 103), ("Crescendo", 193)]),
    ("defend", "Banishment · defender", [("Wait", 4), ("Shield", 87), ("Recoil", 106)]),
    ("cast", "Banishment · caster", [("Approach", 7), ("Gather", 59), ("Strike", 66)]),
    ("vortex", "Mastery", [("Reach", 25), ("Invoke", 97), ("Release", 240)]),
    ("vision", "Apparition", [("Arrival", 4), ("Look up", 42), ("Hold", 88)]),
    ("summon", "Summoning", [("Call", 4), ("Arrival", 69), ("Release", 173)]),
    ("surrender", "Raiders", [("Shield", 0), ("Look up", 25), ("Yield", 109)]),
]


def uri(data, mime):
    return f"data:image/{mime};base64," + base64.b64encode(data).decode("ascii")


def joined(stem, poses):
    """Identify the robe in both previews without loading a simulation or requiring NumPy."""
    if stem.startswith("vision-"):
        return False
    # tailoring.py writes a little-endian NPY 1.0 array. Only read its short shape header.
    with ZipFile(ROOT / "motion" / f"{stem}.npz") as archive, archive.open("d2.npy") as data:
        if data.read(8) != b"\x93NUMPY\x01\x00":
            raise ValueError(f"Unexpected motion format for {stem}")
        size = int.from_bytes(data.read(2), "little")
        if not 0 < size <= 4096:
            raise ValueError(f"Unexpected motion header size for {stem}")
        shape = literal_eval(data.read(size).decode("ascii").strip())["shape"]
    if len(shape) >= 3 and shape[1] >= poses and shape[-1] == 3:
        if len(shape) == 4 and shape[0] == 1:
            return True
        if len(shape) == 5 and shape[0] == 2:
            return False
    raise ValueError(f"Unexpected motion layout for {stem} bound to {poses} poses, got {shape}")


def read_reel(folder, wizard, role, poses):
    stem = f"{role}-{wizard:02}"
    with ZipFile(folder / f"{stem}.reel") as reel:
        spec = json.loads(reel.read("take.json"))
        if spec["role"] != role or spec["wizard"] != wizard:
            raise ValueError(reel.filename)
        frames = [uri(reel.read(f"{n:03}.webp"), "webp") for _, n in poses]
        return frames, joined(stem, len(spec["hand"]))


def review(wizards, folder=REELS):
    sheets = {}
    actors = []
    for wizard in wizards:
        sheet = wizard // 4
        if sheet not in sheets:
            png = ROOT / "reference" / f"caster{sheet}.png"
            sheets[sheet] = uri(png.read_bytes(), "png")
        takes = [read_reel(folder, wizard, role, poses) for role, _, poses in ROLES]
        frames, cuts = zip(*takes)
        actors.append(dict(id=wizard, name=CAST[wizard].name, frames=frames, joined=cuts))
    layout = (ROOT / "review.html").read_text(encoding="utf-8")
    content = json.dumps(dict(roles=ROLES, actors=actors, sheets=sheets), separators=(",", ":"))
    return layout.replace("/* CAST */null", content.replace("<", r"\u003c"))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--out", required=True, type=Path, help="New HTML file")
    parser.add_argument("--wizards", type=int, nargs="+", choices=range(len(CAST)),
                        default=range(len(CAST)), help="WizardBase IDs, default to the entire cast")
    args = parser.parse_args()
    page = review(dict.fromkeys(args.wizards))
    with args.out.open("x", encoding="utf-8") as out:
        out.write(page)
    print(args.out, len(page) // 1024, "KiB")


if __name__ == "__main__":
    main()
