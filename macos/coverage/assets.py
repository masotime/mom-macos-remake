"""Inventory the app's embedded resources and streamed cast and relate them to GPU captures."""
import argparse
from collections import Counter, defaultdict
import csv
import hashlib
import json
import re
import struct
import subprocess
from pathlib import Path
from zipfile import ZipFile

from register import ROOT, tsv

SOURCE = ROOT / "macos/art"
GAME = ROOT / "game/magic"
COMBAT = GAME / "combat/hdart"
FORMAT = """{{if and .Module .Module.Main .EmbedFiles}}{{$base := .Dir}}{{range .EmbedFiles}}{{$base}}/{{.}}{{"\\n"}}{{end}}{{end}}"""
POSE = re.compile(r"^(.+)-(\d\d)\.png$")


def embeds(project=ROOT, *, tags=""):
    # Include the separately streamed wizard and familiar reels in the source manifest.
    # macbundle alone describes resources inside the actual executable.
    flags = ["-tags=" + (tags or "embedcinema")]
    files = subprocess.check_output(
        ["go", "list", "-mod=readonly", *flags, "-deps", "-f", FORMAT, "./game/magic"],
        text=True, cwd=project)
    return sorted(set(Path(line).relative_to(project) for line in files.splitlines() if line))


def size(path):
    if path.suffix == ".reel":
        with ZipFile(path) as z:
            m = json.loads(z.read("take.json"))
            if m['role'] == 'familiar':
                subject, count = m['realm'], m['count']
                if not 1 <= subject <= 5 or count != 206 or 'wizard' in m or 'hand' in m:
                    raise ValueError(path)
            else:
                subject, count = m['wizard'], len(m['hand'])
            if path.stem != f"{m['role']}-{subject:02}" or len(z.filelist) != count + 1:
                raise ValueError(path)
            return m["width"], m["height"]
    if path.suffix == ".webp":
        # The banishment performances use lossless WebP with alpha (VP8L).
        with path.open("rb") as fp:
            riff, kind, signature, packed = struct.unpack("<4s4x8s4xBI", fp.read(25))
        if riff != b"RIFF" or kind != b"WEBPVP8L" or signature != 0x2f or packed >> 29:
            raise ValueError(path)
        return (packed & 0x3fff)+1, ((packed >> 14) & 0x3fff)+1
    if path.suffix == ".png":
        with path.open("rb") as fp:
            magic, length, code, w, h = struct.unpack(">8sI4sII", fp.read(24))
            if magic != b"\x89PNG\r\n\x1a\n" or length != 13 or code != b"IHDR":
                raise ValueError(path)
            return w, h
    if path.suffix == ".jpg":
        with path.open("rb") as fp:
            if fp.read(2) != b"\xff\xd8":
                raise ValueError(path)
            while fp.read(1) == b"\xff":
                marker, n = struct.unpack(">BH", fp.read(3))
                if 0xc0 <= marker <= 0xc3:
                    _, h, w = struct.unpack(">BHH", fp.read(5))
                    return w, h
                if n < 2:
                    break
                fp.seek(n-2, 1)
        raise ValueError(path)
    return "", ""


def recipe(path, models):
    if path.parent == GAME / "cinema" and path.suffix == ".reel":
        if path.stem.startswith("familiar-"):
            return SOURCE / "stage/familiars/pack.py"
        return SOURCE / "stage/conquest/pack.py"
    if path.parent == GAME / "banish/hdart" and path.suffix == ".webp":
        return SOURCE / "stage/conquest/render.py"
    if path.suffix not in (".png", ".jpg"):
        return None
    if path.stem in ("lectern", "founders"):
        return SOURCE / "stage" / (path.stem + ".py")
    if path.parent == COMBAT:
        model = POSE.fullmatch(path.name)
        if model:
            return SOURCE / "figure" / (models[model[1]]["Recipe"] + ".py")
        return SOURCE / "figure" / ("ramparts.py" if path.stem == "ramparts" else "meadow.py")
    for folder in ("prompts", "terrain"):
        candidate = SOURCE / folder / (path.stem + ".txt")
        if candidate.is_file():
            return candidate
    legacy = {
        "overworld/prompts.md": ("company", "regalia", "leather", "recruits"),
        "city/prompts.md": ("buildings", "valley", "town", "citizens"),
        "city/district.md": ("district",),
        "city/production.md": ("guilds", "civic"),
    }
    for where, names in legacy.items():
        if path.stem in names:
            return SOURCE / where
    raise ValueError(f"No source notes for {path}")


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def roster():
    with (COMBAT / "roster.tsv").open() as fp:
        return {r["Model"]: r for r in csv.DictReader(fp, delimiter="\t")}


def readtraces(directory):
    draws, clips, keys = defaultdict(Counter), {}, {}
    for log in sorted((directory / "logs").glob("*.txt")):
        for record in log.read_text().splitlines():
            row = record.split("\t")
            if row[0] == "PAINT":
                _, frame, total, path = row
                draws[path][frame] += int(total)
            if row[0] == "CROP":
                _, frame, slot, origin, crop = row
                if (frame, slot) in clips:
                    raise ValueError(f"Duplicate cell {frame} {slot}")
                clips[frame, slot] = (origin, crop)
            if row[0] == "ART":
                _, frame, slot, key, name, dims, rgba = row
                keys[frame, slot] = (key, name, dims, rgba)
    return draws, clips, keys


def inventory(dest, capture=None, baseline=None, strict=False):
    dest.mkdir(exist_ok=True, parents=True)
    models = roster()
    draws, clips, keys = readtraces(capture) if capture else ({}, {}, {})
    items = [["File", "Bytes", "Width", "Height", "SHA256", "Recipe", "Draw samples", "Status"]]
    expected = {f"{name}-{pose:02}.png" for name in models for pose in range(12)}
    missing = []
    for rel in embeds():
        path = ROOT / rel
        source = recipe(path, models)
        if source and not source.is_file():
            raise ValueError(f"Missing {source}")
        w, h = size(path)
        if path.parent == COMBAT and POSE.fullmatch(path.name):
            expected.remove(path.name)
            if (w, h) != (1120, 420):
                raise ValueError(path)
        samples = sorted(draws.get(str(rel), {}))
        if w and not samples and not (path.parent == COMBAT and POSE.fullmatch(path.name)):
            missing.append(str(rel))
        change = ""
        sha = digest(path)
        if baseline:
            old = baseline / rel
            change = "added" if not old.exists() else "unchanged" if digest(old) == sha else "updated"
        items.append([str(rel), path.stat().st_size, w, h, sha,
                      str(source.relative_to(ROOT)) if source else "", ",".join(samples), change])
    if expected:
        raise ValueError(f"{len(expected)} missing pose sheets")
    (dest/"assets.tsv").write_text(tsv(items))
    print(f"{len(items)-1} embedded files, {sum(bool(x[2]) for x in items[1:])} pictures, "
          f"{len(models)} models, {sum(bool(x[6]) for x in items[1:])} images with traced draws")
    print(Counter(x[7] for x in items[1:]))
    if not capture:
        return
    icons = [["Frame","Slot","Reference","Name","Size","Pixel SHA256","Sheet","Texture rectangle"]]
    known = {x[0] for x in items[1:]} | {"game/magic/skin/honors.go"}
    unknown = set(draws) - known
    if unknown:
        raise ValueError(f"Unregistered art {unknown}")
    for key, record in sorted(keys.items()):
        where = clips.get(key, ("",""))
        if where[0] not in known:
            raise ValueError(f"Missing source for {key} {record}")
        icons.append([*key, *record, *where])
    (dest/"icons.tsv").write_text(tsv(icons))
    print(len(icons)-1, "icon records", len(missing), "non-pose pictures without a traced draw")
    if missing:
        print("\n".join(missing))
    if strict:
        if missing:
            raise ValueError("Check art without a traced draw")
        if len(models) != 196 or len(keys) != 1520 or set(clips) != set(keys):
            raise ValueError(f"Incomplete roster or icon origins {len(models)} {len(keys)} {len(clips)}")


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--out", required=True, type=Path)
    p.add_argument("--capture", type=Path)
    p.add_argument("--baseline", type=Path)
    p.add_argument("--strict", action="store_true")
    a = p.parse_args()
    if a.strict and not a.capture:
        p.error("--strict requires --capture")
    inventory(a.out, a.capture, a.baseline, a.strict)


if __name__ == "__main__":
    main()

