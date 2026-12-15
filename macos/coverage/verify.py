"""Verify a published HD audit directly. No private staging directory or graphics device needed."""
import argparse
from collections import Counter
from concurrent.futures import ThreadPoolExecutor
import hashlib
import json
from pathlib import Path
import plistlib
import re
import struct
import zlib

from assets import COMBAT, POSE
from evidence import check, picks, read, screenshots
from register import HERE, ROOT
from report import code_index, gallery_page, measure, sha


def png(record, read_png=Path.read_bytes):
    """Check both the recorded file digest and every chunk all the way through IEND."""
    path, expected, width, height = record
    length, digest = checked_png(path, width, height, read_png)
    check(digest == expected, f"PNG checksum {path}")
    return length


def checked_png(path, width, height, read_png=Path.read_bytes):
    """Return the verified PNG length and hash for comparison with the original log."""
    data = read_png(path)
    check(data.startswith(b"\x89PNG\r\n\x1a\n"), f"Invalid PNG {path}")
    at, pixels = 8, False
    view = memoryview(data)
    while at+12 <= len(data):
        length, tag = struct.unpack_from(">I4s", data, at)
        end = at + 8 + length
        check(end + 4 <= len(data), f"Short chunk {path}")
        want, = struct.unpack_from(">I", data, end)
        check(zlib.crc32(view[at+4:end]) == want, f"PNG CRC {path}")
        if at == 8:
            check(tag == b"IHDR" and length == 13, f"PNG header {path}")
            check(struct.unpack_from(">II", data, at+8) == (width, height), f"PNG dimensions {path}")
        at = end + 4
        if tag == b"IDAT":
            pixels |= length > 0
        if tag == b"IEND":
            check(pixels and not length and at == len(data), f"Truncated or trailing PNG bytes {path}")
            return len(data), hashlib.sha256(data).hexdigest()
    raise ValueError(f"Missing IEND in {path}")


def logs(site, edition, expected, stats, frames):
    picking=[]
    seen, groups = {}, set()
    earlier = edition == "before"
    old, draws = set(), 0
    for path in sorted((site/"logs"/edition).glob("*.txt")):
        lines = path.read_text().splitlines()
        check(lines and lines[-1]=="COMPLETE", path)
        check(any("Renderer: Metal" in s for s in lines), path)
        check([s[6:] for s in lines if s.startswith("GROUP ")]==path.stem.split(","), path)
        group = None
        for line in lines:
            if line.startswith("GROUP "):
                group = line[6:]
                check(group not in groups, f"Group repeated {group}")
                groups.add(group)
            elif line.startswith("FRAME "):
                key = line[6:]
                check(key not in seen, f"Frame repeated {key}")
                seen[key] = (path.name, group)
            elif line.startswith("AIM "):
                picking.append(line[4:])
            elif line.startswith("SOURCE "):
                _, key, n, desc = line.split(maxsplit=3)
                check(earlier, f"Legacy image in {key} from {desc}")
                old.add(key)
                draws += int(n)
            elif line.startswith(("NIL ", "SHORT ", "panic:", "fatal error:")):
                check(earlier and line.startswith("NIL "), line)
    check(seen == expected, f"{edition} logs and frame index differ")
    if earlier:
        check((draws,len(old)) == (stats["oldDraws"],stats["oldIntervals"]), "Earlier draws")
    else:
        check(len(groups)==stats["groups"],"Missing checks")
    points = read(site/(edition+"-pixels.tsv"))
    check(len(points)==len(seen) and {r["capture"] for r in points}==seen.keys(), f"Pixel results {edition}")
    records = {k:frames[k]["before"] if earlier else frames[k] for k in seen}
    check(picks(picking, earlier) == {k:r["aim"] for k,r in records.items() if "aim" in r},
          f"Inconsistent pointer results {edition}")
    for point in points:
        key = point["capture"]
        values = [int(point[f+s]) for s in ("","3","5","10") for f in ("corners","x","y")]
        check(records[key]["corners"]==values, f"Incorrect pixel peak {edition} {key}")
    peaks = {str(k):v for k,v in measure(records).items()}
    check(peaks == stats["prior" if earlier else "scores"], f"Incorrect image ranking {edition}")
    return len(groups)


def media(site, data, project):
    frames, stats = data["frames"], data["stats"]
    table = read(site/"frames.tsv")
    check(len(table) == stats["frames"] == len(frames), "Frame count")
    expected = {"after":{}}
    if stats["before"]:
        expected["before"] = {}
    groups = data["groups"]
    totals = Counter(f["g"] for f in frames.values())
    paired = Counter(f["g"] for f in frames.values() if f.get("before"))
    for key, meta in groups.items():
        check((totals[key], paired[key]) == (meta["count"], meta["pairs"]), f"Group size {key}")
        check(all(p in data["frames"] for p in [meta["first"]] if p), f"First frame of {key}")
        if project:
            for path in [*meta["files"],meta["probe"]]:
                check((ROOT/path).is_file(), path)
    for row in table:
        key = row["ID"]
        check(re.fullmatch(r"[\w-]+", key) and key not in expected["after"], f"Invalid frame {key}")
        frame = frames[key]
        check((frame["hash"],frame["name"],frame["g"],frame["log"]) ==
              (row["Current PNG SHA256"],row["Scene"],row["Group"],row["Log"]), f"Wrong frame metadata {key}")
        expected["after"][key] = (frame["log"], frame["g"])
        yield screenshots.resolve(site/"after"/(key+".png")), frame["hash"], 2560, 1440
        old = row["Earlier PNG SHA256"]
        check(bool(old) == bool(frame.get("before")), f"Comparison link {key}")
        if old:
            expected["before"][key] = (frame["before"]["log"], frame["g"])
            yield screenshots.resolve(site/"before"/(key+".png")), old, 2560, 1440
    check(sum(paired.values()) == stats["before"], "Paired count")
    for edition, names in expected.items():
        count = logs(site, edition, names, stats, frames)
        print(edition, len(names), "frames in", count, "groups, Metal logs complete", flush=True)

    icons = data["icons"]
    check(len(icons) == len(read(site/"icons.tsv")) == stats["icons"], "Artwork count")
    ids = {i[k] for i in icons for k in ("sha","old") if i[k]}
    pictures = read(site/"pictures.tsv")
    check(len(ids)==len(pictures) and {r["Pixel SHA256"] for r in pictures}==ids, "Artwork files")
    for item in pictures:
        key = item["Pixel SHA256"]
        check(re.fullmatch("[a-f0-9]{64}", key), key)
        w,h = map(int, item["Size"].split("x"))
        yield site/"pictures"/(key+".png"), item["PNG SHA256"], w,h
    for i in icons:
        check(i["frame"] in frames and ("topic" not in i or i["topic"] in frames), f"Icon page {i}")
        check(all(k in frames for k in i.get("pages", [])),f"Spell pages {i}")
    units = data["units"]
    check(stats["models"] == len(units) == len({u["code"] for u in units}), "Formation count")
    needed = {u["code"]+"-%02d.png"%n for u in units for n in range(12)}
    for u in units:
        check(icons[u["pic"]]["model"] == u["code"], "Portrait "+u["code"])
        for phase in data["poses"]:
            check(u["code"] in frames["XF"+u["board"]+phase]["models"], "Placement "+u["code"])
        if "offer" in u:
            check(frames[u["offer"]]["unit"] == u["code"], "Recruitment "+u["code"])
    assets = read(site/"assets.tsv")
    check(len(assets) == stats["total"], "Asset count")
    for item in assets:
        p = Path(item["File"])
        if p.parent == COMBAT.relative_to(ROOT) and POSE.fullmatch(p.name):
            needed.remove(p.name)
            yield site/"hdart"/p.name, item["SHA256"], 1120, 420
        elif item["Width"]:
            check(item["Draw samples"], f"No recorded draw for {p}")
        if project:
            check(sha(ROOT/p) == item["SHA256"], f"Embedded file changed {p}")
            if item["Recipe"]:
                check((ROOT/item["Recipe"]).is_file(), item["Recipe"])
    check(not needed, "Missing sheets "+str(len(needed)))



def project_check(site, calls):
    for name in ("frames.tsv","groups.tsv","formations.tsv","icons.tsv","totals.json","assets.tsv"):
        check((site/name).read_bytes()==(HERE/name).read_bytes(), f"Different source copy of {name}")
    if (site/"changed-files.tsv").exists():
        audit = HERE/"changed-files.tsv"
        check((site/"changed-files.tsv").read_bytes()==audit.read_bytes(), "Different change inventories")
        for row in read(audit):
            path = ROOT/row["File"]
            if row["Status"]=="removed":
                check(not path.exists(), path)
            else:
                check(sha(path)==row["Final SHA256"], f"Changed since capture {path}")
    # A block can contain more than one call. Check the individual filename
    # and column, preserving line numbers in unrelated unchanged files.
    source = {}
    for row in calls:
        p = row["File"]
        if p not in source:
            source[p]=(ROOT/p).read_bytes().splitlines()
        line = source[p][int(row["Line"])-1]
        check(0 < int(row["Column"]) <= len(line), f"Bad source position {row}")
    print(len(source), "indexed Go files present")


def app_check(site, app):
    result = json.loads((site/"bundle.json").read_text())
    contents = app/"Contents"
    plist = plistlib.loads((contents/"Info.plist").read_bytes())
    binary = contents/"MacOS"/plist["CFBundleExecutable"]
    check(result["identifier"]==plist["CFBundleIdentifier"], "Bundle identifier changed")
    check(result["sha256"] == sha(binary) and result["bytes"] == binary.stat().st_size, "Executable changed")
    expected = {r["File"]:r["SHA256"] for r in read(site/"archives.tsv")}
    actual = {p.name.upper():sha(p) for p in (contents/"Resources/GameData").iterdir() if p.suffix.lower()==".lbx"}
    check(expected == actual and len(expected)==result["archives"]==101, "Game archive mismatch")
    if "opening" in result:
        movie = contents/"Resources/GameData/IntroHD/index.json"
        check(sha(movie) == result["opening"], "Opening manifest changed")
        manifest = json.loads(movie.read_text())
        check(len(manifest["frames"]) == result["opening_frames"] == 330, "Incomplete opening")
        check(manifest["source"] == expected["INTRO.LBX"], "Opening archive mismatch")
        for key, value in manifest["sha256"].items():
            check(sha(movie.parent/(key+".png")) == value, f"Opening frame changed {key}")
    print("Verified recorded app and", len(expected), "archives")


def verify(site, project, app, jobs):
    raw = (site/"report.json").read_text()
    data = json.loads(raw)
    stats = data["stats"]
    page = (site/"index.html").read_text()
    check(page.count(raw.replace("<",r"\u003c"))==1, "Stale inline gallery data")
    packed = set(site.rglob("*.jxl"))
    if project or packed:
        check(page == gallery_page(site, raw),
              "Rebuild the viewer from the current gallery template")
    check(stats==json.loads((site/"totals.json").read_text()), "Summary counts")
    check(len(data["groups"])==len(read(site/"groups.tsv"))==stats["groups"], "Groups")
    calls = read(site/"calls.tsv")
    check(len(calls)==stats["calls"] and code_index(calls)==data["sources"], "Source index mismatch")
    check(Counter(r["Block"] for r in calls) == stats["blocks"], "Source block totals")
    check(Counter(r["Finding"] for r in calls) == stats["decisions"], "Source findings")
    check(all(r["Inspection"] and r["Result"]!="pending" for r in calls), "Unreviewed call")
    records = list(media(site, data, project))
    needed = {r[0] for r in records}
    actual = set(site.rglob("*.png")) | packed
    check(needed == actual and len(needed)==len(records), f"Unexpected images {list(needed^actual)[:6]}")
    with screenshots.png_reader(bool(packed)) as read_png, ThreadPoolExecutor(max_workers=jobs) as pool:
        size = sum(pool.map(lambda row: png(row, read_png), records))
    print(f"Checked {len(records):,} images ({len(packed):,} JPEG XL), {size:,} original PNG bytes, "
          "dimensions, SHA-256 and all chunk CRCs", flush=True)
    if project:
        project_check(site,calls)
    if app:
        app_check(site,app)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--out", type=Path, default=ROOT/"dist/Coverage")
    p.add_argument("--project", action="store_true", help="also match source files and retained tables")
    p.add_argument("--app", type=Path, help="match an app against bundle.json and archives.tsv")
    p.add_argument("--jobs", type=int, default=6)
    args = p.parse_args()
    verify(args.out.resolve(strict=True), args.project, args.app, args.jobs)


if __name__ == "__main__":
    main()
