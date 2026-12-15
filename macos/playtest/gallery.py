"""Build a local offline index and fail on missing or mismatched evidence.

The mutable run directory is never the destination. APFS clones keep the
local proof available if the build cache is cleared. A separate directory
stores QA checkpoints. No game archives or player saves are collected.
"""
import argparse
import csv
import ctypes
import json
import os
from pathlib import Path
import re
import shutil
import sys
import checkpoints

here = Path(__file__).resolve().parent
sys.path.insert(0, str(here.parent))
import screenshots

root = here.parents[1]
base = root/".build/campaign"
dest = root/"dist/Playtest"
categories = {
    "W": "Overworld", "U": "Unit cards", "C": "Cities", "B": "Battles",
    "A": "Advisors", "M": "Magic", "S": "Spells", "I": "Equipment",
    "H": "Recruitment & heroes", "E": "Events", "D": "Diplomacy",
    "N": "New game", "P": "Game menu", "F": "Finale"
}


def framesize(path):
    return screenshots.size(screenshots.resolve(path))


if sys.platform == "darwin":
    clonefile = ctypes.CDLL(None).clonefile
    clonefile.argtypes = [ctypes.c_char_p, ctypes.c_char_p, ctypes.c_uint32]
    clonefile.restype = ctypes.c_int


def archive(path, copy):
    copy.parent.mkdir(parents=True, exist_ok=True)
    if copy.exists():
        a,b = path.stat(),copy.stat()
        if a.st_size == b.st_size and a.st_mtime_ns == b.st_mtime_ns:
            return
    tmp = copy.with_suffix(".part")
    tmp.unlink(missing_ok=True)
    if sys.platform!="darwin" or clonefile(os.fsencode(path),os.fsencode(tmp),0)!=0:
        shutil.copy2(path,tmp)
    tmp.replace(copy)


def publish_frames(refs, site, keep_png):
    originals = {}
    for ref in refs:
        run, name = ref.split("/")
        originals[ref] = base/run/"captures"/(name+".png")
    candidates = ((screenshots.resolve(src), site/"frames"/(ref+".png"))
                  for ref, src in originals.items())
    screenshots.archive_new(candidates, keep_png)
    published = {}
    for ref, png in originals.items():
        path = screenshots.resolve(png)
        target = site/"frames"/(ref+path.suffix)
        if target.with_suffix(".png" if path.suffix == ".jxl" else ".jxl").exists():
            raise ValueError(f"Conflicting formats for {target}. Use a clean publication directory.")
        archive(path, target)
        published[ref] = path, target
    return published


def read_runs():
    frames, history, runs = {}, [], {}
    recorded = []
    for folder in sorted(base.glob("*/out"), key=lambda p: (p.parent.name!="quest", p.parent.name)):
        run = folder.parent.name
        origin = folder.parent/"origin.json"
        context = json.loads(origin.read_text()) if origin.exists() else {}
        last, last_step, last_save = {}, -1, None
        last_played = None
        for filename in sorted(folder.glob("*.json")):
            entry = json.loads(filename.read_text())
            step = entry["step"]
            if step != last_step+1 or step != int(filename.stem):
                raise ValueError(f"Missing step before {filename}")
            last_step = step
            action = entry["action"]
            trace = entry.get("trace") or []
            turn = None if entry.get("menu") else entry.get("turn", -1)+1
            if entry.get("saved"):
                if not re.fullmatch("[a-zA-Z0-9_-]+",entry["saved"]):
                    raise ValueError(f"Check save name at {filename}")
                last_save = dict(ref=run+"/"+entry["saved"],turn=turn,step=step)
                recorded.append(last_save)
            if turn is None:
                last_save = None
            if turn:
                last_played = turn
            shot = action.get("Shot")
            if run=="quest":
                history.append(dict(step=step, turn=turn, ticks=entry.get("ticks"), command=action, saved=entry.get("saved",""),
                                    phase=trace, ended=entry.get("ended",False)))
            if shot:
                name = run+"/"+shot
                path = folder.parent/"captures"/(shot+".png")
                if entry.get("ended") and not screenshots.resolve(path).exists():
                    continue
                if name in frames or framesize(path)!=(2560,1440):
                    raise ValueError(f"Check {name}")
                mode = "Campaign" if run=="quest" else (
                    "Presentation replay" if "game.review" in trace else "Separate check")
                frames[name] = dict(ref=name, turn=turn, step=step, kind=mode, save=last_save,
                                    phase=" / ".join(dict.fromkeys(trace)), ids=[])
            last = entry
        if last:
            runs[run] = dict(**context, steps=last_step+1, lastTurn=last_played, ended=last.get("ended",False))
    if not history or not history[-1]["ended"]:
        raise ValueError("The complete original quest run is required to rebuild this archive")
    checkpoints.index(base, dest, archive, runs, recorded)
    for f in frames.values():
        saved = f["save"]
        f["save"] = ""
        if saved:
            suffix = " (superseded)" if saved["state"]=="superseded" else ""
            f["save"] = f'{saved["ref"]} · T{saved["turn"]}{suffix}'
    return frames, history, runs


def catalog(frames):
    index = {}
    with (here/"surfaces.tsv").open(newline="") as fp:
        for row in list(csv.reader(fp,delimiter="\t"))[1:]:
            code,title,before,after,observed,files,note = row
            if code in index or not re.fullmatch("[A-Z][0-9]{2,3}",code):
                raise ValueError("Invalid ID "+code)
            if not (before or after or observed) or (observed and before):
                raise ValueError("Check evidence fields for "+code)
            sources=[]
            for name in files.split(","):
                name=name.strip()
                source=next((d/name for d in (root,root/"game/magic") if (d/name).is_file()),None)
                if source is None:
                    raise ValueError(f"Check source {name} at {code}")
                sources.append(str(source.relative_to(root)))
            for name in filter(None,[before,after,observed]):
                if name not in frames:
                    raise ValueError(f"Missing capture metadata for {code} {name}")
                frames[name]["ids"].append(code)
            index[code]=dict(id=code, title=title, area=categories[code[0]], before=before,
                             after=after, observed=observed, source=sources, note=note)
    return list(index.values())


def dump(path,data):
    path.write_text(json.dumps(data,ensure_ascii=False,indent=2)+"\n")


def write_page(data):
    js = json.dumps(data, ensure_ascii=False, separators=(",",":")).replace("<",r"\u003c")
    template = screenshots.viewer((here/"gallery.html").read_text(), dest, "frames")
    page = dest/"index.html"
    page.with_suffix(".part").write_text(template.replace("/*__DATA__*/", js, 1))
    page.with_suffix(".part").replace(page)
    for file in ("README.md", "changes.md"):
        shutil.copy2(here/file, dest/file)


def refresh_page():
    """Keep this historical run list separate from later campaigns."""
    old = (dest/"index.html").read_text()
    data, _ = json.JSONDecoder().raw_decode(old.split("const db=", 1)[1])
    stored = {p.relative_to(dest/"frames").with_suffix("").as_posix()
              for p in (dest/"frames").rglob("*") if p.suffix in {".png", ".jxl"}}
    if stored != data["frames"].keys():
        raise ValueError("Archived frames differ from the recorded campaign")
    for ref in stored:
        screenshots.resolve(dest/"frames"/(ref+".png"))
    write_page(data)


def build(keep_png=False):
    dest.mkdir(parents=True, exist_ok=True)
    frames, history, runs=read_runs()
    items=catalog(frames)
    missing=[p for folder in base.glob("*/captures") for p in screenshots.images(folder)
             if p.parents[1].name+"/"+p.stem not in frames]
    if missing:
        raise ValueError(f"Missing matching action for {len(missing)} frames, first {missing[0]}")
    publish_frames(frames, dest, keep_png)
    dump(dest/"surfaces.json",items)
    dump(dest/"runs.json",runs)
    with (dest/"commands.jsonl").open("w") as out:
        for item in history:
            print(json.dumps(item, ensure_ascii=False, separators=(",",":")),file=out)
    with (dest/"captures.tsv").open("w",newline="") as out:
        writer=csv.writer(out,delimiter="\t",lineterminator="\n")
        writer.writerow(["Capture","Turn","Step","Type","Save","Call path","IDs"])
        for f in frames.values():
            writer.writerow([f["ref"],f["turn"],f["step"],f["kind"],f["save"],f["phase"]," ".join(f["ids"])])
    for file in ("surfaces.tsv","journal.md","changed-files.tsv"):
        if (here/file).exists():
            shutil.copy2(here/file,dest/file)
    data=dict(items=items, frames=frames, runs=runs, maxTurn=max(h["turn"] for h in history),
              last=history[-1], categories=categories)
    print(len(items),"entries,",len(frames),"native captures,",len(history),"campaign actions,",len(runs),"recorded runs")
    write_page(data)


if __name__=="__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--keep-png", action="store_true", help="skip compression of new screenshots")
    parser.add_argument("--refresh-page", action="store_true", help="reuse the offline campaign index and saved frames")
    args = parser.parse_args()
    if args.refresh_page:
        refresh_page()
    else:
        build(args.keep_png)
