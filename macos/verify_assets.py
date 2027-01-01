"""Verify HD source assets and optional local game and studio bundles."""

import argparse
import csv
import hashlib
import json
import plistlib
import subprocess
from pathlib import Path
import sys
import zipfile

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent
sys.path.insert(0, str(HERE / "coverage"))
from assets import embeds
if __package__:
    from . import compact
    from .opening import picture
else:
    import compact
    from opening import picture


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
    picture.assemble(picture.REELS)
    print("Verified the silent CG opening.")
    files = check_files(table(HERE / "coverage/assets.tsv"))
    current = set(embeds(ROOT))
    if current != files:
        raise ValueError(f"Source assets differ from the inventory {sorted(current ^ files)}")
    print(f"Verified {len(files):,} source assets, including animation sheets and cinema reels.")

    scenes = table(HERE / "art/figure/scenes.tsv")
    check_files(scenes)
    models = {r["Model"] for r in table(ROOT / "game/magic/combat/hdart/roster.tsv")}
    if {s["Model"] for s in scenes} != models | {"ramparts"} or len(scenes) != len(models) + 1:
        raise ValueError("Blender scenes do not cover the roster and ramparts")
    print(f"Verified {len(models)} editable unit scenes and the ramparts.")


def external_art():
    # Any inventory item outside the Mach-O goes in the resource folder.
    # The same directory can contain files embedded by its parent package.
    rows = {Path(row["File"]): row["SHA256"] for row in table(HERE / "coverage/assets.tsv")}
    internal = set(embeds(ROOT, tags="macbundle"))
    if not internal <= rows.keys():
        raise ValueError(f"Unrecorded bundle embeds {sorted(internal - rows.keys())}")
    return {file.relative_to("game/magic"): rows[file] for file in rows.keys() - internal}


def check_bundle_art(app, expected):
    # Compare independently to the reviewed inventory, even when the
    # apps share APFS blocks with the working tree.
    root = app / "Contents/Resources/Art"
    if (root.parent / compact.INDEX).exists():
        index = compact.load_index(root.parent)
        if index.get("version") != compact.fingerprint() or set(index["assets"]) != set(map(str, expected)):
            raise ValueError(f"Unexpected packed source inventory in {app}")
        packed = {}
        for path, source_sha in expected.items():
            item = index["assets"][str(path)]
            names = compact.outputs(path)
            if (item["source"] != source_sha or item["recipe"] != compact.recipe(path)
                    or set(item["files"]) != set(map(str, names))):
                raise ValueError(f"Stale packed asset {path}")
            if path.suffix == ".reel":
                with zipfile.ZipFile(compact.GAME/path) as z:
                    if (root/names[1]).read_bytes() != z.read("take.json"):
                        raise ValueError(f"Changed timing/cue sheet {path}")
            for name in names:
                packed[name] = item["files"][str(name)]
        expected = packed
    actual = {f.relative_to(root) for f in root.rglob("*") if f.is_file()}
    if not expected or actual != expected.keys():
        raise ValueError(f"{app.name} art differs from inventory {sorted(actual ^ expected.keys())}")
    for file, sha in expected.items():
        if (root / file).is_symlink() or digest(root / file) != sha:
            raise ValueError(f"Changed or linked image in {app.name} {file}")
    print(f"Verified {len(expected):,} packaged art files in {app.name}.")


def check_studios(game, expected):
    source = game / "Contents/Resources/GameData"
    for mode, name, required in [
        ("cutscenes", "Cutscene Studio", {"SPELLDAT.LBX", "DESC.LBX", "MUSIC.LBX", "SOUNDFX.LBX", "BUILDDAT.LBX"}),
        ("combat", "Combat Studio", {"CMBTSND.LBX", "SOUNDFX.LBX", "SPELLDAT.LBX", "NEWSOUND.LBX"}),
        ("map", "Map Studio", {"TERRAIN.LBX", "TERRSTAT.LBX"}),
        ("diplomacy", "Diplomacy Studio", {"DIPLOMSG.LBX", "MUSIC.LBX"}),
    ]:
        bundle = game.with_name(name + ".app")
        info = plistlib.loads((bundle / "Contents/Info.plist").read_bytes())
        if (info["CFBundleIdentifier"] != "local.masotime.masterofmagic.hd." + mode
                or info["CFBundleExecutable"] != name):
            raise ValueError(f"Wrong studio identity for {name}")
        subprocess.run(["codesign", "--verify", "--strict", "--deep", bundle], check=True)
        subprocess.run(["lipo", "-verify_arch", "arm64", bundle / "Contents/MacOS" / name], check=True)
        data = bundle / "Contents/Resources/GameData"
        if mode == "diplomacy":
            if (source / "DIPLO131.DAT").exists():
                required.add("DIPLO131.DAT")
            for actor in range(14):
                bank = f"WizardVoices/{actor:02d}.zip"
                if (source / bank).exists():
                    required.add(bank)
        inventory = {str(p.relative_to(data)) for p in data.rglob("*")}
        folders = {str(Path(f).parent) for f in required} - {"."}
        if inventory != required | folders or any((data / f).is_symlink() for f in folders):
            raise ValueError(f"Unexpected data inventory in {name}")
        for file in required:
            if (data / file).is_symlink() or digest(data / file) != digest(source / file):
                raise ValueError(f"Missing or linked local file in {name} {file}")
        art = expected
        if mode == "combat":
            art = {file: sha for file, sha in expected.items() if file.parts[0] not in {"banish", "cinema"}}
        if mode == "map":
            art = {file: sha for file, sha in expected.items() if file.parts[0] == "maplib"
                   or str(file) in {"skin/advisors.png", "skin/regalia.png", "skin/leather.png"}}
        if mode == "diplomacy":
            art = {file: sha for file, sha in expected.items()
                   if str(file).startswith(("skin/wizard-", "cinema/reply-"))
                   or str(file) in {"skin/audience.png", "skin/regalia.png", "skin/leather.png"}}
        check_bundle_art(bundle, art)


def check_movie(app):
    movie = app / "Contents/Resources/GameData/IntroHD"
    if digest(movie.parent/"INTRO.LBX") == picture.ORIGINAL:
        picture.verify(movie.parent)
        print("Verified the CG opening and length of the private mix.")
        if not movie.is_dir():
            return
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
    parser.add_argument("--app", type=Path, help="also verify the HD artwork and movie inside this local app")
    parser.add_argument("--studios", action="store_true", help="verify all studios built next to --app")
    args = parser.parse_args()
    if args.studios and not args.app:
        parser.error("--studios requires --app")
    check_art()
    if args.app:
        expected = external_art()
        check_bundle_art(args.app, expected)
        check_movie(args.app)
        if args.studios:
            check_studios(args.app, expected)
