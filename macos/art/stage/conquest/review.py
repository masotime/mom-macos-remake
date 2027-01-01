"""Export matched poses from the project paintings and the playable takes."""

import argparse
from ast import literal_eval
import base64
from io import BytesIO
import json
from pathlib import Path
from subprocess import check_output
from zipfile import ZipFile

from wardrobe import CAST, STANDING


ROOT = Path(__file__).resolve().parent
REELS = ROOT.parents[3] / "game" / "magic" / "cinema"
# Both viewers use exposure numbers in the render, before compositing and
# per-rival time scaling. Defense gets a second close-up after the hit.
CLOSE_UPS = {
    "study": 193, "summon": 64, "cast": 82, "defend": 17, "recoil": 119,
    "surrender": 25, "vortex": 44, "vision": 42, "reply": 9,
}
ROLES = [
    ("study", "Discovery", [("Read", 15), ("Open", 103), ("Crescendo", CLOSE_UPS["study"])]),
    ("defend", "Banishment · defender", [
        ("Wait", 4), ("Watch", CLOSE_UPS["defend"]), ("Shield", 87),
        ("Impact", 106), ("Recoil", CLOSE_UPS["recoil"])]),
    ("cast", "Banishment · caster", [
        ("Approach", 7), ("Gather", 59), ("Strike", 66), ("Hold", CLOSE_UPS["cast"])]),
    ("vortex", "Mastery", [
        ("Reach", 25), ("Lift", CLOSE_UPS["vortex"]), ("Invoke", 97), ("Release", 240)]),
    ("vision", "Apparition", [("Arrival", 4), ("Look up", CLOSE_UPS["vision"]), ("Hold", 88)]),
    ("summon", "Summoning", [
        ("Call", 4), ("Rise", CLOSE_UPS["summon"]), ("Arrival", 69), ("Release", 173)]),
    ("surrender", "Raiders", [("Shield", 0), ("Look up", CLOSE_UPS["surrender"]), ("Yield", 109)]),
    ("reply", "Audience", [
        ("Greeting", CLOSE_UPS["reply"]), ("Answer", 37), ("Release", 61), ("Rest", 83)]),
]


def close_ups(role):
    yield role, CLOSE_UPS[role]
    if role == "defend":
        yield "recoil", CLOSE_UPS["recoil"]


def uri(data, mime):
    return f"data:image/{mime};base64," + base64.b64encode(data).decode("ascii")


def joined(stem, poses):
    """Identify the robe in both previews without loading a simulation or requiring NumPy."""
    if stem.startswith(("vision-", "reply-")) or int(stem.rsplit("-", 1)[1]) in STANDING:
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


def comparison(revision, folder):
    """Only extract the requested poses from changed films. Keep Git optional."""
    repo = ROOT.parents[3]
    location = folder.relative_to(repo).as_posix()
    commit = check_output(["git", "rev-parse", "--verify", "--end-of-options",
                           revision + "^{commit}"], cwd=repo, text=True).strip()
    names = check_output(["git", "diff", "--name-only", "--no-renames", "--diff-filter=M",
                          commit, "--", location], cwd=repo, text=True).splitlines()
    return commit, {Path(n).name for n in names if n.endswith(".reel")}


def earlier_poses(commit, path, poses):
    repo = ROOT.parents[3]
    blob = check_output(["git", "cat-file", "blob", f"{commit}:{path.relative_to(repo).as_posix()}"], cwd=repo)
    with ZipFile(BytesIO(blob)) as old, ZipFile(path) as new:
        a, b = (json.loads(z.read("take.json")) for z in (old, new))
        # Identical exposure numbers are meaningful only with the same timing and framing.
        keys = ("role", "wizard", "width", "height", "fps", "first_tick")
        if any(a[k] != b[k] for k in keys) or len(a["hand"]) != len(b["hand"]):
            raise ValueError(f"{path.stem} changed identity, scale or timing since {commit[:7]}")
        return [uri(old.read(f"{n:03}.webp"), "webp") for _, n in poses]


def painting(wizard):
    """Use the actual HD card. The separate discovery sheets predate the fitted costumes."""
    slug = CAST[wizard].name.lower().replace(" ", "-").replace("'", "")
    return REELS.parent / "skin" / f"wizard-{slug}.png"


def review(wizards, folder=REELS, compare=None):
    sheets = {}
    actors = []
    revision, changed = comparison(compare, folder) if compare else ("", set())
    for wizard in wizards:
        sheet = wizard // 4
        if sheet not in sheets:
            png = ROOT / "reference" / f"caster{sheet}.png"
            sheets[sheet] = uri(png.read_bytes(), "png")
        takes = [read_reel(folder, wizard, role, poses) for role, _, poses in ROLES]
        frames, cuts = zip(*takes)
        earlier = {}
        for role, _, poses in ROLES:
            path = folder / f"{role}-{wizard:02}.reel"
            if path.name in changed:
                earlier[role] = earlier_poses(revision, path, poses)
        actors.append(dict(id=wizard, name=CAST[wizard].name, frames=frames, joined=cuts,
                           portrait=uri(painting(wizard).read_bytes(), "png"),
                           costume=STANDING.get(wizard), earlier=earlier))
    layout = (ROOT / "review.html").read_text(encoding="utf-8")
    content = json.dumps(dict(roles=ROLES, actors=actors, sheets=sheets, revision=revision[:7]), separators=(",", ":"))
    return layout.replace("/* CAST */null", content.replace("<", r"\u003c"))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--out", required=True, type=Path, help="New HTML file")
    parser.add_argument("--compare", help="Include matching poses of changed performances from this Git revision")
    parser.add_argument("--wizards", type=int, nargs="+", choices=range(len(CAST)),
                        default=range(len(CAST)), help="WizardBase IDs, default to the entire cast")
    args = parser.parse_args()
    page = review(dict.fromkeys(args.wizards), compare=args.compare)
    with args.out.open("x", encoding="utf-8") as out:
        out.write(page)
    print(args.out, len(page) // 1024, "KiB")


if __name__ == "__main__":
    main()
