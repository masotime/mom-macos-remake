"""Join code, action checks and 1440p frames and build a local, searchable report."""
import argparse
from collections import Counter, defaultdict
import concurrent.futures
import hashlib
import json
from pathlib import Path
import shutil
import subprocess
import sys

from assets import COMBAT, POSE, inventory, readtraces, size
from evidence import albums, captures, catalogue, check, cover, describe, formations, poses, read, save, screenshots, surfaces
from register import HERE, ROOT, inventory as scan, tsv
from suite import batches


def sha(path):
    with path.open("rb") as f:
        return hashlib.file_digest(f, "sha256").hexdigest()


def hashes(paths):
    with concurrent.futures.ThreadPoolExecutor(max_workers=6) as pool:
        return dict(zip(paths, pool.map(sha, paths)))


def screenshot_hashes(paths):
    """Keep the recorder's PNG digests stable across lossless storage formats."""
    with screenshots.png_reader(any(p.suffix == ".jxl" for p in paths)) as read_png:
        def digest(path):
            return hashlib.sha256(read_png(path)).hexdigest()
        with concurrent.futures.ThreadPoolExecutor(max_workers=6) as pool:
            return dict(zip((p.with_suffix(".png") for p in paths), pool.map(digest, paths)))


def changes(base):
    def tree(root):
        dirs = ["game", "lib", "data", "macos", "ebitenui"]
        def keep(p):
            return p.is_file() and p.name != ".DS_Store" and "__pycache__" not in p.parts and p != HERE/"changed-files.tsv"
        keys = [p.relative_to(root) for d in dirs for p in (root/d).rglob("*") if keep(p)]
        return set(keys) | {Path("go.mod"), Path("go.sum")}
    before, after = tree(base), tree(ROOT)
    paths = sorted(before | after)
    rows = [["File", "Status", "Original SHA256", "Final SHA256", "Original bytes", "Final bytes"]]
    for key in paths:
        a, b = base/key, ROOT/key
        old, new = sha(a) if key in before else "", sha(b) if key in after else ""
        if new == old:
            continue
        change = "added" if not old else "removed" if not new else "modified"
        rows.append([str(key), change, old, new, a.stat().st_size if old else "", b.stat().st_size if new else ""])
    print("Changed files", Counter(r[1] for r in rows[1:]))
    return tsv(rows)


def copy(paths, target):
    """Use copy-on-write for full-size screenshots on the Mac. Never hard link to the project."""
    target.mkdir(exist_ok=True, parents=True)
    def ok(p):
        t = target / p.name
        return t.is_file() and p.stat().st_size == t.stat().st_size and p.stat().st_mtime_ns == t.stat().st_mtime_ns
    paths = [p for p in paths if not ok(p)]
    for j in range(0,len(paths),96):
        todo = paths[j:j+96]
        if sys.platform == "darwin":
            r = subprocess.run(["/bin/cp", "-pfc", *todo, target], capture_output=True)
            if r.returncode == 0:
                continue
        for f in todo:
            shutil.copy2(f,target)


def validate_pictures(root, baseline, frames, icons):
    pictures = {}
    for mode in (["before"] if baseline else [])+["after"]:
        _, _, legend = readtraces(root/mode)
        _, _, exported = readtraces(root/("catalogue-"+mode))
        check(legend == exported, f"Catalogue changed in {mode}. Rerun export.py.")
        for _, _, dim, h in legend.values():
            pictures[h] = dim
    used = {p[k] for p in icons for k in ("sha","old") if p[k]}
    check(used == pictures.keys(), "Stale gallery")
    for h, dims in pictures.items():
        w, height = size(root/"pictures"/(h+".png"))
        check(f"{w}x{height}" == dims, f"Wrong illustration size {h}")
    for item in icons:
        check(item["frame"] in frames, item["frame"])
    files = sorted(root/"pictures"/(h+".png") for h in pictures)
    # Ebitengine hashes premultiplied RGBA. PNG export encodes straight
    # alpha, so record the actual file bytes independently of the pixel ID.
    digests = hashes(files)
    rows = [["Pixel SHA256", "Size", "PNG SHA256", "Bytes"]]
    rows.extend([p.stem, pictures[p.stem], digests[p], p.stat().st_size] for p in files)
    (root/"pictures.tsv").write_text(tsv(rows))
    return files


def assign_draws(root, frames, groups):
    draws, _, _ = readtraces(root/"after")
    rows = [["Frame or tail", "Group", "File", "Draws"]]
    files = {}
    for path, freq in sorted(draws.items()):
        check((ROOT/path).is_file(), path)
        for key, n in sorted(freq.items()):
            if key.endswith("-tail"):
                group = key.removesuffix("-tail")
                check(group in groups, key)
            else:
                group = frames[key]["g"]
                frames[key].setdefault("textures", {})[path] = n
            rows.append([key,group,path,n])
    (root/"draws.tsv").write_text(tsv(rows))
    for entry in read(root/"assets.tsv"):
        if not entry["Width"]:
            continue
        file = entry["File"]
        if Path(file).parent == COMBAT.relative_to(ROOT) and POSE.fullmatch(Path(file).name):
            continue
        files[file] = [entry["Recipe"],entry["Width"],entry["Height"],entry["Status"]]
    if "game/magic/skin/honors.go" in draws:
        files["game/magic/skin/honors.go"] = ["game/magic/skin/honors.go", "", "", "generated"]
    return files


def measure(frames):
    stats = {}
    for n, size in enumerate((7,3,5,10)):
        scores = {k:v["corners"][n*3] for k,v in sorted(frames.items())}
        if scores:
            key = max(scores, key=scores.get)
            stats[size] = [scores[key],key,sum(v >= 7 for v in scores.values())]
    return stats


def summarize(root, groups, frames, before, units, icons, calls, diag, bdiag, sources):
    status = Counter(row["Finding"] for row in calls)
    entered = Counter(row["Block"] for row in calls)
    sheets = read(root/"assets.tsv")
    pic = [r for r in sheets if r["Width"]]
    tests = {"groups":len(groups),"frames":len(frames),"before":len(before),
             "owners":len({(r["File"], r["Owner"]) for r in calls}), "files":len({r["File"] for r in calls}),
             "calls":len(calls),"blocks":entered, "decisions":status,
             "total":len(sheets), "pictures":len(pic),"seen":sum(bool(row["Draw samples"]) for row in pic),
             "nonPose":sum(not (str(COMBAT.relative_to(ROOT)) in row["File"] and POSE.fullmatch(Path(row["File"]).name)) for row in pic),
             "icons":len(icons),"models":len(units),
             "art":{k:[sum(t["k"]==k for t in icons), len({t["sha"] for t in icons if t["k"]==k})] for k in albums},
             "oldDraws":sum(n for rows in sources.values() for _,n in rows),
             "oldIntervals":len(sources),"oldNil":len(bdiag.get("NIL",[])),
             "scores":measure(frames), "prior":measure(before)}
    stats = tests["scores"]
    check(all(x[0] < 7 for x in stats.values()), f"Inspect new blocks of enlarged pixels {stats}")
    source_results = [["Frame", "Evidence in earlier HD build", "Submissions"]]
    for k, v in sorted(sources.items()):
        source_results.extend([[k,ref,n] for ref,n in sorted(v)])
    (root/"earlier-draws.tsv").write_text(tsv(source_results))
    coast = []
    for mode, data in [("before", bdiag),("after", diag)]:
        for entry in data.get("COAST",[]):
            coast.append([mode, *entry.split()])
    (root/"coast.tsv").write_text(tsv([["Edition","Plane","Width","Pixels","Offsets","Over 10%","Peak in tiles"],*coast]))
    return tests


def annotate(root, groups, frames, before, sources, icons, units, books, digests):
    index = [["ID", "Area", "Group", "Scene", "Subjects", "Probe", "Source files", "Log",
              "Painted textures", "Earlier archive submissions", "Earlier PNG SHA256", "Current PNG SHA256"]]
    people = {u["code"]:(u["race"]+" "+u["name"]) for u in units}
    check(set(before) <= set(frames), "Unpaired original frame")
    for k, f in frames.items():
        g = groups[f["g"]]
        subjects = list(f.get("list",[]))
        subjects += list(books.get(k,{}).values())
        subjects += [people[code] for code in f.get("models",[])]
        if "unit" in f:
            subjects.append(people[f["unit"]])
        if k in before:
            old = before[k]
            check(old["g"]==f["g"], f"Group changed for {k}")
            f["before"] = dict(corners=old["corners"], log=old["log"], refs=sources.get(k,[]))
            if "aim" in old:
                check(f["aim"]["point"]==old["aim"]["point"], "Pointer moved "+k)
                f["before"]["aim"] = old["aim"]
        f["hash"] = digests[root/"after/frames"/(k+".png")]
        oldsha = digests.get(root/"before/frames"/(k+".png"),"")
        index.append([k,g["area"],f["g"],f["name"]," / ".join(subjects),g["probe"]," ".join(g["files"]),f["log"],
                      " ".join(f.get("textures",{})),sum(n for ref,n in sources.get(k,[])),oldsha,f["hash"]])
    (root/"frames.tsv").write_text(tsv(index))
    table = [["Area","Group","UI","Before","After","Probe","Files","Review","First frame","Log"]]
    for group, meta in groups.items():
        after = [k for k,t in frames.items() if t["g"]==group]
        original = [k for k in after if k in before]
        meta["log"], = [",".join(b)+".txt" for b in batches() if group in b]
        meta.update(count=len(after), pairs=len(original), first=after[0] if after else "")
        table.append([meta["area"],group,meta["name"],len(original),len(after),meta["probe"],
                      " ".join(meta["files"]),meta["review"],meta["first"],meta["log"]])
    (root/"groups.tsv").write_text(tsv(table))


def code_index(rows):
    return [[r[k] for k in ("File","Line","Owner","Call","Arguments","Block","Batches","Finding","Inspection","Result","Cases")]
            for r in rows]


FILESET = ["groups.tsv", "calls.tsv", "frames.tsv", "assets.tsv", "icons.tsv", "formations.tsv",
           "pictures.tsv", "draws.tsv", "coast.tsv", "earlier-draws.tsv", "totals.json", "report.json"]


def gallery_page(dest, raw):
    template = screenshots.viewer((HERE/"gallery.html").read_text(), dest, "before", "after")
    check(template.count("%%PAYLOAD%%")==1, "Unexpected gallery template")
    return template.replace("%%PAYLOAD%%", raw.replace("<",r"\u003c"))


def publish(root, dest, pictures, images, keep_png=False):
    if "before" not in images:
        for rel in ("before", "previous-calls.tsv", "changed-files.tsv", "logs/before"):
            check(not (dest/rel).exists() and (not rel.endswith(".tsv") or not (root/rel).exists()),
                  "Use clean --stage and --out directories for a current-only audit.")
    print("Assembling local gallery at",dest, flush=True)
    dest.mkdir(parents=True, exist_ok=True)
    # The published screen guide also has direct links to individual PNGs.
    guide = (HERE/"guide.md").read_text() if dest == ROOT/"dist/Coverage" else ""
    screenshots.archive_new(((p, dest/mode/p.name) for mode, paths in images.items() for p in paths
                             if f"/{mode}/{p.name}" not in guide), keep_png)
    for mode, paths in images.items():
        paths = [screenshots.resolve(p.with_suffix(".png")) for p in paths]
        copy(paths, dest/mode)
        copy(sorted((root/mode/"logs").glob("*.txt")), dest/"logs"/mode)
        shutil.copy2(root/mode/"pixels.tsv", dest/(mode+"-pixels.tsv"))
        check({p.name for p in paths} == {p.name for p in screenshots.images(dest/mode)},
              f"Unexpected files in {dest/mode}. Publish to a clean directory.")
    copy(sorted(COMBAT.glob("*-??.png")),dest/"hdart")
    check(len(list((dest/"hdart").glob("*-??.png")))==2352, "Model library incomplete")
    copy(pictures, dest/"pictures")
    check({p.name for p in pictures} == {p.name for p in (dest/"pictures").glob("*.png")},
          "Stale artwork in gallery. Publish to a clean directory.")
    paths = [root/name for name in FILESET]
    for path in (root/"previous-calls.tsv",root/"changed-files.tsv"):
        if path.exists():
            paths.append(path)
    copy(paths,dest)
    (dest/"index.html").write_text(gallery_page(dest, (root/"report.json").read_text()))
    print(dest/"index.html")


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--stage", type=Path, default=ROOT/".build/coverage/release")
    ap.add_argument("--out", type=Path, default=ROOT/"dist/Coverage")
    ap.add_argument("--original", type=Path, default=ROOT/".build/coverage/original")
    ap.add_argument("--current", action="store_true", help="run without a preserved original project or paired captures")
    ap.add_argument("--tables-only", action="store_true")
    ap.add_argument("--refresh-page", action="store_true",help="rebuild HTML only, using verified data and previously copied images")
    ap.add_argument("--keep-png", action="store_true", help="skip compression of new screenshots")
    ap.add_argument("--inventory", action="store_true",help="only write the changed files and hashes into the source tree")
    ap.add_argument("--keep-index", action="store_true",help="write small navigation tables to macos/coverage")
    args = ap.parse_args()
    root, dest = args.stage.resolve(),args.out.resolve()
    base = args.original.resolve() if not args.current else None
    if args.inventory:
        check(base and (base/"game/magic").is_dir(), "Missing original sources")
        (HERE/"changed-files.tsv").write_text(changes(base))
        return
    if args.refresh_page:
        check((dest/"report.json").is_file(), "Run a full report first")
        (dest/"index.html").write_text(gallery_page(dest, (dest/"report.json").read_text()))
        return
    groups = surfaces()
    baseline, bdiag, sources, old = {}, {}, {}, {}
    if base:
        check((base/"game/magic").is_dir(), "Missing original tree. Use --current to check today's sources alone.")
        baseline, bdiag, sources, _ = captures(root/"before",True)
        old = readtraces(root/"before")[2]
        original = scan(base)
        save(root/"previous-calls.tsv", original)
        (root/"changed-files.tsv").write_text(changes(base))
    frames, diag, _, figures = captures(root/"after",False)
    calls = cover(root)
    inventory(root,root/"after",base,True)
    models = formations(root,diag,figures)
    by_frame, topics = catalogue(root, diag, models, old)
    books = describe(root, frames, diag, models, by_frame, topics)
    icons = by_frame["all"]
    units = list(models.values())
    pictures = validate_pictures(root,baseline,frames,icons)
    sheets = assign_draws(root,frames,groups)
    images = {"after":screenshots.images(root/"after/frames")}
    if baseline:
        images["before"] = screenshots.images(root/"before/frames")
    checksums = screenshot_hashes([path for files in images.values() for path in files])
    annotate(root,groups,frames,baseline,sources,icons,units,books,checksums)
    totals = summarize(root, groups, frames, baseline, units, icons, calls, diag, bdiag, sources)
    print("Scores at 7, 3, 5 and 10 pixels",totals["scores"])
    data = dict(stats=totals,groups=groups,frames=frames,albums=albums,icons=icons,poses=poses,units=units,
                sources=code_index(calls),sheets=sheets)
    (root/"totals.json").write_text(json.dumps(totals,ensure_ascii=False,indent=2)+"\n")
    (root/"report.json").write_text(json.dumps(data,ensure_ascii=False,separators=(",",":")))
    if args.keep_index:
        for name in ("groups.tsv","totals.json","formations.tsv","icons.tsv","frames.tsv","assets.tsv"):
            shutil.copy2(root/name,HERE/name)
    if not args.tables_only:
        publish(root,dest,pictures,images,args.keep_png)


if __name__ == "__main__":
    main()
