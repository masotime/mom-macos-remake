"""Publish the verified Freya campaign locally. Never include a save or game archive."""
import argparse
import csv
import hashlib
import json
from pathlib import Path
import re

from gallery import base, framesize, here, publish_frames, root, screenshots
from verify_standard import campaign_result, require, stalemate_lines, verify


RUN = "solstice131"
DEST = root / "dist/Freya 131"
JOURNAL = root / "docs/rules/campaign.md"
SCORE = "s09744"
REFERENCE = re.compile(r"`([^`]+)`")
RUN_NAME = re.compile(r"\bverify\w+131\w*")
LINK = re.compile(r"\[([^\]]+)\]\(([^)]+)\)")
TIMELINE = {
    "1–5": "First orders",
    "26–28": "Torogaar holds",
    "34–35": "Another stalemate, then occupation",
    "35–40": "Unrest at Torogaar",
    "323": "Oberic falls",
    "484": "Raven falls",
    "534–537": "The fall of Lanerell",
    "538–551": "In exile",
    "552–558": "The return to Sacred Vale",
    "608": "Stalemate at Bangaak",
    "609": "Victory by conquest",
}


def plain(text):
    return LINK.sub(r"\1", text).replace("**", "").replace("`", "").strip()


def entries(text, frames, last):
    """Use recorded command numbers. Generated screenshot names may be off by one."""
    refs = {f["name"]: f["step"] for f in frames}
    refs.update({f["save"]: f["step"] for f in frames if f.get("save")})
    cursor = refs["initial"] + 1
    yield dict(turns="Opening", start=0, end=cursor-1, title="A new game as Freya",
               note="Average difficulty, three rival wizards, Medium land, Normal magic and raiders. "
                    "High Elves started in Lanerell with 4,000 residents, 75 gold, no mana and two "
                    "untrained units. Only 21 tiles of Arcanus were visible. Myrror was unexplored.",
               featured=["film", "openingEnd", "average", "freya", "races", "initial"])
    for line in text.split("## Journal\n", 1)[1].split("## Issues", 1)[0].splitlines():
        if not re.match(r"^\| \d", line):
            continue
        turns, note, evidence = (s.strip() for s in line.split("|")[1:-1])
        interval = re.match(r"^(\d+)–(\d+)\b", evidence)
        require(interval, f"Missing command interval at {turns}")
        start, end = map(int, interval.groups())
        require(start == cursor and end >= start, f"Journal gap or overlap at {turns}")
        cursor = end + 1
        featured = []
        for key in REFERENCE.findall(evidence):
            if key == "play.log":
                continue
            require(key in refs and start <= refs[key] <= end, f"Check {key} in {turns}")
            featured.append(key)
        note = plain(note)
        yield dict(turns=turns, start=start, end=end, title=TIMELINE.get(turns, note.split(". ")[0]),
                   note=note, featured=featured)
    require(cursor == last+1, "Journal ends before or after the recorded exit")


def timeouts(text, lines, frames):
    """Join all three records for each draw. A timeout never supplies a game result."""
    table = re.findall(r"^\| (\d+) \| ([^|]+) \| (\d+) \| (\d+) \| `([\w-]+)` \|$", text, re.M)
    require(len(table) == len(lines) == 7, "Unexpected number of recorded stalemates")
    by_step = {f["step"]: f for f in frames}
    previous = -1
    for (turn, town, line, step, key), observed in zip(table, lines):
        f = by_step.get(int(step))
        require(int(line) == observed and f and f["turn"] == int(turn) and f["name"] == key
                and f["step"] > previous and "game.doCombat" in f["trace"],
                f"Check battle log and image for {town} on turn {turn}")
        previous = f["step"]
        f["draw"] = dict(town=town, line=observed)


def collect(folder, rows):
    frames = []
    seen = set()
    for i, r in enumerate(rows):
        require(r["step"] == i, f"Gap at {folder.name}/{i}")
        name = r["action"]["Shot"]
        if not name or r["ended"]:
            continue
        require(name not in seen and re.fullmatch(r"[\w-]+", name), "Invalid capture name")
        seen.add(name)
        path = folder/"captures"/(name+".png")
        require(framesize(path) == (2560, 1440), f"Check {path.name}")
        f = dict(run=folder.name, name=name, step=i, turn=None if r.get("menu") else r["turn"]+1,
                 trace=[s for s in r.get("trace") or [] if s])
        if r.get("saved"):
            f["save"] = r["saved"]
        if r.get("player") == 0 and r.get("gold") and r.get("mana"):
            f.update(gold=r["gold"][0], mana=r["mana"][0], towns=len(r["cities"]))
        frames.append(f)
    require(seen == {p.stem for p in screenshots.images(folder/"captures")}, f"Unlinked frame in {folder.name}")
    return frames


def read_run(folder):
    return [json.loads(p.read_bytes()) for p in sorted((folder/"out").glob("*.json"))]


def rechecks(text, saves, frames):
    replays = {}
    for title, body in re.findall(r"^- \*\*(.+?)\*\*\. (.+)$", text, re.M):
        runs = list(dict.fromkeys(RUN_NAME.findall(body)))
        for name in runs:
            if name in replays:
                continue
            folder = base/name
            origin = json.loads((folder/"origin.json").read_text())
            save = origin["checkpoint"]
            require(save in saves and not origin["campaign"], f"Check the source of {name}")
            frames[name] = collect(folder, read_run(folder))
            replays[name] = save
            for f in frames[name]:
                f["from"] = save
        if not runs:
            continue
        refs = [re.sub(r"\.(png|jxl)$", "", v.split("/")[-1]) for v in REFERENCE.findall(body)]
        ids = [f for name in runs for f in frames[name]]
        require(ids, "No frames for "+title)
        links = []
        for label, target in LINK.findall(body):
            if target.startswith("https://"):
                continue
            path = (JOURNAL.parent/target.partition("#")[0]).resolve()
            require(path.is_file(), f"Missing source {path}")
            links.append([label, path.relative_to(root).as_posix()])
        yield dict(title=title, note=plain(body), runs=runs, links=links,
                   featured=[f["name"] for f in ids if f["name"] in refs])


def index(binary):
    run = base/RUN
    verify(run, binary, expect_stalemates=7)
    text = JOURNAL.read_text()
    rows = read_run(run)
    require(rows[-1]["ended"] and len(rows) == 9751, "Missing campaign exit")
    live = collect(run, rows)
    frames = {RUN: live}
    saves = {f["save"]: f for f in live if "save" in f}
    require(len(saves) == 146 and len(live) == 2723, "Missing campaign records")
    with (run/"play.log").open() as log:
        timeouts(text, stalemate_lines(log), live)
    chapters = list(entries(text, live, rows[-1]["step"]))
    for c in chapters:
        scope = [f for f in live if c["start"] <= f["step"] <= c["end"]]
        require(scope, f"Missing illustrations for {c['turns']}")
        refs = set(c["featured"])
        c["featured"] = [f["name"] for f in scope if f["name"] in refs or f.get("save") in refs]
    fixes = list(rechecks(text, saves, frames))
    score = next(f for f in live if f["name"] == SCORE)
    require(campaign_result(rows[score["step"]]) == "Victory by conquest" and score["turn"] == 609,
            "Unexpected scorecard")
    with (base/"verifyBattle131/play.log").open() as log:
        require(stalemate_lines(log) == [18] and
                any(f["name"] == "timeout" and f["turn"] == 28
                    and "game.doCombat" in f["trace"] for f in frames["verifyBattle131"]),
                "Missing stalemate replay")
    return dict(run=RUN, frames=frames, chapters=chapters, fixes=fixes, score=SCORE)


def digest(path):
    with path.open("rb") as f:
        return hashlib.file_digest(f, "sha256").hexdigest()


def publish(db, keep_png=False):
    DEST.mkdir(parents=True, exist_ok=True)
    refs = (run+"/"+f["name"] for run, frames in db["frames"].items() for f in frames)
    published = publish_frames(refs, DEST, keep_png)
    manifest = DEST/"captures.tsv"
    with manifest.with_suffix(".part").open("w", newline="") as output:
        table = csv.writer(output, delimiter="\t", lineterminator="\n")
        table.writerow(["run", "command", "turn", "file", "save", "replayed_from", "sha256"])
        for run, frames in db["frames"].items():
            for f in frames:
                src, dst = published[run+"/"+f["name"]]
                checksum = digest(src)
                require(checksum == digest(dst), f"Archive mismatch for {dst}")
                table.writerow([run, f["step"], f["turn"], dst.relative_to(DEST).as_posix(),
                                f.get("save"), f.get("from"), checksum])
    manifest.with_suffix(".part").replace(manifest)
    data = json.dumps(db, separators=(",", ":")).replace("<", r"\u003c")
    template = screenshots.viewer((here/"standard_journal.html").read_text(), DEST, "frames")
    require(template.count("__JOURNAL__") == 1, "Check the journal template")
    page = DEST/"index.html"
    page.with_suffix(".part").write_text(template.replace("__JOURNAL__", data))
    page.with_suffix(".part").replace(page)
    print(f'{len(db["chapters"])} chapters and {len(db["fixes"])} checks in {len(db["frames"])-1} replays')
    print(f'{sum(map(len, db["frames"].values())):,} verified captures in {page}')


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", type=Path, default=base/"campaign-player")
    parser.add_argument("--keep-png", action="store_true", help="skip compression of new screenshots")
    args = parser.parse_args()
    publish(index(args.binary), args.keep_png)
