"""Cross-check the Metal readbacks against the production dependency inventory."""
from collections import Counter, defaultdict
import csv
from pathlib import Path
import re
import sys

from assets import inventory, readtraces, roster
from register import HERE, ROOT, tsv
from suite import FOCUSED, batches

sys.path.insert(0, str(HERE.parent))
import screenshots


def check(test, message):
    if not test:
        raise ValueError(message)


def read(path):
    with path.open(newline="") as fp:
        return list(csv.DictReader(fp, delimiter="\t"))


def save(path, rows):
    path.write_text(tsv([list(rows[0]), *[r.values() for r in rows]]))


def surfaces():
    rows = read(HERE/"surfaces.tsv")
    groups = {g for b in batches() for g in b}
    check(len(rows) == len(groups) and {r["Group"] for r in rows} == groups, "Surface/probe mismatch")
    table = {}
    for r in rows:
        g = r["Group"]
        files = ["game/magic/"+p for p in r["Source"].split()]
        for path in files:
            check((ROOT/path).is_file(), path)
        probe, = [f for f in HERE.glob("probe_*.go.txt") if f'probes["{g}"]' in f.read_text()]
        table[g] = dict(area=r["Area"], name=r["Title"], review=r["Inspection and change"],
                        files=files, probe=probe.relative_to(ROOT).as_posix())
    return table


def picks(lines, earlier):
    result = {}
    for line in lines:
        key, pt, box, x, y, label, hit = line.split()
        point = [int(i) for i in pt.strip("()").split(",")]
        tile = [int(x),int(y)]
        index = int(key[2:])-1
        expected = [1093,685+index] if index < 3 else [1030+index-3,796]
        check(point == expected, f"Unexpected position {line}")
        left, top, right, bottom = map(int, re.findall(r"\d+",box))
        inside = left <= point[0] < right and top <= point[1] < bottom
        check(inside == (hit == "true") == (not (earlier and index in (1,4))), f"Bad outline {line}")
        wet = index % 3 == 0 or (earlier and not inside)
        expected_tile = [50,48 if wet else 49] if index < 3 else [99 if wet else 0,50]
        check(tile == expected_tile and label==("Shore" if wet else "Grasslands"), f"Wrong terrain {line}")
        check(key not in result, f"Repeated pointer {key}")
        result[key] = dict(point=point, rect=box, tile=tile, label=label, hit=inside)
    check(set(result) == {f"PK{i:02d}" for i in range(1,7)}, "Incomplete shoreline picks")
    return result


def captures(directory, before):
    expected = [",".join(cases)+".txt" for cases in batches(before)]
    logs = directory/"logs"
    check(set(expected) == {f.name for f in logs.glob("*.txt")}, f"Stale or missing logs in {logs}")
    frames, diag, sources, figures = {}, defaultdict(list), defaultdict(list), {}
    for logfile in expected:
        lines = (logs/logfile).read_text().splitlines()
        check(lines[-1] == "COMPLETE", f"Truncated output {logfile}")
        check(any("Renderer: Metal" in x for x in lines), f"No Metal report in {logfile}")
        check([x[6:] for x in lines if x.startswith("GROUP ")] == logfile[:-4].split(","),
              f"Unexpected group sequence in {logfile}")
        pending, notes = [], []
        for line in lines:
            if not line or line[0].isdigit():
                continue
            tag = line.split()[0]
            if tag == "GROUP":
                group = line[6:]
                pending = []
            elif tag == "FRAME":
                key = line[6:]
                check(key not in frames and re.fullmatch(r"[A-Z0-9a-z-]+", key), f"Duplicate or invalid ID {key}")
                frames[key] = {"g":group, "log":logfile}
                if key.startswith("XF"):
                    figures[key] = pending
                if notes:
                    frames[key]["captions"] = notes
                pending, notes = [], []
            elif tag == "CAPTION":
                notes.append(line[8:])
            elif tag == "FORMATION":
                pending.append(line.split("\t")[1:])
            elif tag == "SOURCE":
                _, key, count, src = line.split(maxsplit=3)
                sources[key].append([src, int(count)])
            elif tag in ["SHORT", "NIL", "panic:", "fatal"]:
                check(before and tag == "NIL", line)
                diag[tag].append(line[4:])
            elif tag not in ["ART", "CROP", "PAINT", "COMPLETE"]:
                diag[tag].append(line[len(tag)+1:])
    files = set(f.stem for f in screenshots.images(directory/"frames"))
    check(files == set(frames), f"Captured file mismatch {files^set(frames)}")
    check(set(sources) <= set(frames), f"Unattributed draws {sources.keys()-frames.keys()}")
    for key in frames:
        path = screenshots.resolve(directory/"frames"/(key+".png"))
        check(screenshots.size(path) == (2560, 1440), f"Wrong resolution {key}")
    metrics = read(directory/"pixels.tsv")
    check(len(metrics) == len(frames) and {r["capture"] for r in metrics} == set(frames),
          f"Rerun pixelcheck in {directory}")
    for r in metrics:
        key = r["capture"]
        frames[key]["corners"] = [int(r[f+s]) for s in ("", "3", "5", "10") for f in ("corners", "x", "y")]
    print(directory.name, len(frames), "frames,", sum(n for ss in sources.values() for _, n in ss),
          "archive draws in", len(sources), "capture intervals")
    for key, record in picks(diag["AIM"],before).items():
        frames[key]["aim"] = record

    if not before:
        expected = ["Foresters Guild", "Maritime Guild", "Animists Guild", "Wizards Guild", "City Walls", "Smithy",
                    "", "", "", "", "", "Destroyed Maritime Guild", ""]
        for i, label in enumerate(expected, 1):
            key = f"ES{i:02d}"
            check(frames[key].get("captions", []) == ([label] if label else []), f"Check caption {key}")
        check(diag["SALE"] == ["true 133"] and diag["PROJECT"] == ["Engineers"], "Sale or production mismatch")
        check(diag["EXTRA"] == ["Fire Bolt applied 12 effective 17"], "Power and cost mismatch")
        check(diag["KEYS"] == ["19 restored"], "Bindings were not restored")
        choices = {v.split()[0]: v.split()[3] for v in diag["CHOICE"]}
        check(choices == {"raze":"true", "occupy":"false", "leave":"false", "enter":"true"}, "Decision hit areas")
        check(len(diag["COAST"]) == 8 and all(int(v.split()[4]) == 0 and float(v.split()[5]) <= .1
                                              for v in diag["COAST"]), "Shore alignment")
        planets = [v.split() for v in diag["PLANET"]]
        check(len(planets)==4 and Counter(r[0] for r in planets) == {"Arcanus":2, "Myrror":2}
              and all(int(w)*int(h)==int(n) for plane,w,h,n in planets), "Missing globe centers")
        seams = [v.split() for v in diag["MERIDIAN"]]
        check(len(seams)==2 and {v[0] for v in seams}=={"Arcanus","Myrror"} and
              all(int(n)==262144 and int(bad)*500<=int(n) and int(total)*10<=int(n)*3
                  for _,n,bad,total in seams),"Globe seam")
        check(not sources, f"Unexpected archive draw {list(sources.items())[:4]}")
    return frames, diag, sources, figures


def formations(root, diag, figures):
    models = roster()
    units = {(m["File"], m["Index"]): dict(code=m["Model"], file=m["File"], index=int(m["Index"]),
                    name=m["Unit"], race=m["Race"], recipe=m["Recipe"], cycle=m["Cycle"]) for m in models.values()}
    for row in diag["COMPANY"]:
        board, slot, file, index, race, name, x, y = row.split("\t")
        model = units[file, index]
        check("board" not in model and (model["race"],model["name"]) == (race, name), f"Check company {model}")
        model.update(board=board, slot=int(slot), x=int(x), y=int(y))
    for row in diag["RECRUIT"]:
        frame, file, index, race, name, ability_count = row.split("\t")
        model = units[file, index]
        check("offer" not in model and model["race"] in (race,"All") and model["name"] == name, f"Check recruit {model}")
        model.update(offer=frame, cityRace=race)
    check(len(diag["RECRUIT"]) == 117 and diag["RECRUITS"] == ["117"], "Production roster")
    check(len(units) == len(diag["COMPANY"]) == 196 and len(figures) == 44, "Muster coverage")
    table = [["Frame","Slot","File","Index","Race","Unit","Model","Recipe","Cycle","Facing","Pose","X","Y","Production"]]
    for frame, entries in sorted(figures.items()):
        expect = {k for k, v in units.items() if v["board"] == frame[2:4]}
        check(len(expect) == len(entries), f"Wrong formation count in {frame}")
        for file, index, model, facing, pose in entries:
            expect.remove((file, index))
            u = units[file, index]
            valid = {"I": {0,1}, "M": {3}, "S": {9}, "G": {11}}
            check(u["code"] == model and int(pose) in valid[frame[-1]], f"Unmapped formation {frame} {model} {pose}")
            check(0 <= int(facing) < 8, f"Bad direction for {model}")
            u.setdefault("poses", {})[frame[-1]] = [int(facing), int(pose)]
            table.append([frame, u["slot"], file, index, u["race"], u["name"], model, u["recipe"],
                          u["cycle"], facing, pose, u["x"], u["y"], u.get("offer","")])
        check(not expect, f"Missing formations {frame}")
    (root/"formations.tsv").write_text(tsv(table))
    return units


def appearances():
    # The item list has 250 named entries with repeated appearances. Match
    # each of the 116 actual paintings to its permissible workshop type.
    code = (ROOT/"game/magic/artifact/catalog.go").read_text()
    ranges = code.split("func ImageRange(", 1)[1].split("\n}", 1)[0]
    labels = {}
    for kind, lo, hi in re.findall(r"case ArtifactType(\w+):\s*return\s+(\d+),\s*(\d+)", ranges):
        for n in range(int(lo), int(hi)+1):
            check(n not in labels, f"Overlapping item ranges at {n}")
            labels[n] = kind
    check(set(labels) == set(range(116)), "Unmatched artifact types")
    return labels


def catalogue(root, diag, units, old):
    kinds = appearances()
    entries = read(root/"icons.tsv")
    unique, total = defaultdict(set), Counter()
    lookup = defaultdict(list)
    for row in entries:
        frame, slot = row["Frame"], row["Slot"]
        kind = frame[0]
        unique[kind].add(row["Pixel SHA256"])
        total[kind] += 1
        earlier = old.get((frame, slot))
        name, ref = row["Name"], row["Reference"]
        if earlier:
            # named() gives every numeric ability strength 3. Two more cards
            # display that value since e8777a0 and 13b9e60. Keep exact slot,
            # reference and label checks in both builds.
            previous = earlier[:2]
            if previous in {("Ability   39", "Poison Touch"), ("Ability   49", "Transport")}:
                previous = (previous[0], previous[1]+" 3")
            check((ref, name) == previous, f"Different subjects at {frame} {slot} {(ref,name)} {earlier[:2]}")
        item = dict(k=kind, frame=frame, slot=int(slot), name=name, ref=ref, dim=row["Size"],
                    sha=row["Pixel SHA256"], old=earlier[-1] if earlier else "",
                    file=row["Sheet"], bounds=row["Texture rectangle"])
        if kind == "U":
            file, index = ref.split()[-1].split(".")
            u = units["units"+file+".lbx", str(int(index))]
            check(name == u["name"] and "pic" not in u, f"Check portrait {name}")
            u.update(pic=len(lookup["all"]))
            item["model"] = u["code"]
        if kind == "T":
            item["topic"] = "H"+ref.split()[-1]
            if name.endswith(" delete"):
                item.update(alias=name, name=name.removesuffix(" delete"))
        if kind == "R":
            item["kind"] = kinds[int(name)]
        lookup[frame].append(item)
        lookup["all"].append(item)
    expected = {"U":196,"A":111,"N":76,"R":116,"I":214,"T":807}
    check(total == expected, f"Catalogue sizes {total}")
    for k, n in {**expected, "A":104}.items():
        if k != "T":
            check(len(unique[k]) == n, f"Check duplicate art {k} {len(unique[k])}")
    check(all("pic" in u for u in units.values()), "Unmatched portraits")
    print("Unique pictures", {k:len(v) for k,v in unique.items()})
    topics = [l.split("\t") for l in diag["TOPIC"]]
    check(len(topics) == 807 and all(str(n)==r[0] and r[-2:]==["true","false"]
          for n,r in enumerate(topics)), "Missing illustration or default staff in help")
    fallback = [l for l in diag["ENTRY"][1:] if l.split("\t")[3] == "true"]
    check(not fallback, f"Unexpected generic badges {fallback}")
    return lookup, topics


def readbooks(root, icons):
    books = {}
    for logfile in sorted((root/"after/logs").glob("*.txt")):
        pending = {}
        for line in logfile.read_text().splitlines():
            if line.startswith("BOOK\t"):
                _, idx, name = line.split("\t")
                pending[int(idx)] = name
            elif line.startswith("FRAME "):
                if pending:
                    books[line[6:]] = pending
                pending = {}
        check(not pending, f"Unattributed book pages {logfile}")
    spells = {int(it["ref"].split()[-1]):it for it in icons if it["k"] == "I"}
    for prefix, pages, entries in [("GR",28,214), ("K",9,92), ("O",14,152)]:
        keys = [k for k in books if k.startswith(prefix)]
        numbers = {n for k in keys for n in books[k]}
        check(len(keys) == pages and len(numbers) == entries, f"Coverage for book {prefix}")
    for key, items in books.items():
        for n, name in items.items():
            # The LBX lookup key for entry 62 has a typo which DisplayName repairs.
            if n == 62 and spells[n]["name"] == "Invisiblity":
                spells[n].update(alias=spells[n]["name"], name="Invisibility")
            check(spells[n]["name"] == name, f"Different spell in {key} slot {n} {name} vs {spells[n]['name']}")
            spells[n].setdefault("pages", []).append(key)
    return books


albums = {"U":"Unit portraits", "I":"Spell art", "A":"Abilities", "N":"Enchantments",
          "T":"Help illustrations", "R":"Artifacts"}
poses = {"I":"Idle", "M":"In motion", "S":"Strike", "G":"Guard"}


def describe(root, frames, diag, units, icons, topics):
    named = read(HERE/"titles.tsv")
    titles = {r["ID"]:r["Scene"] for r in named}
    check(len(titles) == len(named), "Duplicate title")
    books = readbooks(root, icons["all"])
    projects = {v.split()[0]:v.split()[1] for v in diag["PROJECTILE"]}
    check(len(projects) == 63, "Projectile constructor count")
    volleys = dict(v.split(" ",1) for v in diag["VOLLEY"])
    check(len(volleys) == 3, "Ranged attack count")
    phases = Counter()
    for v in diag["PHASES"]:
        k, n, *desc = v.split()
        phases[k] += int(n)
    check(set(phases) == projects.keys() | volleys.keys() and min(phases.values()) > 0, "Effect phases")
    print("Full effect frame submissions", sum(phases[k] for k in projects), sum(phases[k] for k in volleys))
    items = {k:desc.rsplit(" ",1)[0] for k,desc in (v.split(" ",1) for v in diag["CATALOG"])}
    offers = {u["offer"]:u for u in units.values() if "offer" in u}
    pages = {"GR":"Spell descriptions", "O":"Overland casting", "K":"Combat casting"}
    consumed = set()
    for key, frame in frames.items():
        group = frame["g"]
        def title(id, suffix=""):
            consumed.add(id)
            return titles[id] + suffix
        if key in titles:
            label = title(key)
        elif re.fullmatch(r"(E|CM|XS)\d+-\d+", key):
            id, tick = key.split("-")
            label = title(id, f" • frame {int(tick)}")
        elif group in ("sites","events","reports","cards","rituals"):
            suffix = {"Y":{"b":"Battlefield"}, "J":{"e":"Effect ends"}, "MN":{"b":"After advance"},
                      "D":{"b":"Next page", "c":"Context help"}, "L":{"in":"Early", "out":"Late"}}
            prefix, n, ending = re.fullmatch(r"([A-Z]+)(\d+)([a-z]+)", key).groups()
            label = title(prefix+n, " • "+suffix[prefix][ending])
        elif group == "help":
            t = topics[int(key[1:])]
            label = t[1].removesuffix(" delete")
            if t[1] != label:
                frame["alias"] = t[1]
            frame["topic"] = int(t[0])
        elif key in icons:
            label = albums[key[0]]+" • page "+str(int(key[1:]))
            frame["list"] = [f'{it.get("kind", it["ref"])} {it["name"]}'.strip() for it in icons[key]]
        elif key in offers:
            u = offers[key]
            label = u["cityRace"]+" • "+u["name"]
            frame["unit"] = u["code"]
        elif key.startswith("XF"):
            label = f'Company {int(key[2:4])} • {poses[key[-1]]}'
            frame["models"] = [u["code"] for u in sorted(units.values(), key=lambda u:u["slot"])
                               if u["board"] == key[2:4]]
        elif group == "arrivals":
            u = units["units2.lbx",str(int(key[1:]))]
            label = u["name"]
            frame["unit"] = u["code"]
        elif group == "battle":
            id = key.removesuffix("f")
            if id in projects:
                method = projects[id]
                label = re.sub("([a-z])([A-Z])",r"\1 \2",method.removeprefix("Create").removesuffix("Projectile"))
                label = label.replace(" Of "," of ").replace(" The "," the ")
                frame["method"] = method
            else:
                label = volleys[id]
            label += " • in flight" if key.endswith("f") else " • impact"
            frame["phases"] = phases[id]
        elif key in items:
            label = items[key]
        elif key in books or key == "GR29":
            prefix, n = re.fullmatch(r"([A-Z]+)(\d+)", key).groups()
            label = pages[prefix]+" • spread "+str(int(n)) if key != "GR29" else "No spells left to research"
        else:
            raise ValueError("Missing scene name "+key)
        if key in books:
            frame["spells"] = list(books[key])
        frame["name"] = label
    check(consumed == titles.keys(), f"Unmatched scene titles {titles.keys()-consumed}")
    check(books.keys() <= frames.keys(), f"Unmatched book IDs {books.keys()-frames.keys()}")
    check(all(it["frame"] in frames and it.get("topic",it["frame"]) in frames for it in icons["all"]),
          "Unmatched illustration")
    return books



def cover(root):
    """Separate observed paths, redirects and unexercised guard cases."""
    from register import audit, inventory as scan_code, reviews
    from blocks import run
    stage = root/"after"
    current, signatures, pending, _ = audit(scan_code(), list(reviews()))
    check(not pending and tsv(signatures) == (HERE/"routes.tsv").read_text(),
          "Source review changed. Run register.py and review the diff.")
    check(tsv(current) == (stage/"scan.tsv").read_text(), "Source lines moved since the Metal run")
    expected = {"+".join(b) for b in batches()}
    # A review may point to a separate campaign probe. Only the recorded
    # blocks below count as execution in this particular comparison.
    registered = {case for batch in batches() for case in batch} | FOCUSED
    actual = {p.parent.name for p in (stage/"blocks").glob("*/blocks.txt")}
    check(actual == expected, f"Block sets differ {actual ^ expected}")
    rows = run(stage, stage/"scan.tsv", stage/"executed.tsv")
    rules = read(HERE/"inactive.tsv")
    used = set()
    for r in rows:
        tag, block = r["Result"], r["Block"]
        short = r["File"].removeprefix("game/magic/")
        pos = f'{short}:{r["Line"]} {r["Owner"]}'
        check(set(filter(None,r["Cases"].split(","))) <= registered, r)
        if block == "entered":
            check(tag not in ("unused","guarded","upstream"), pos+" contradicted source review")
            if tag in ("rebound","layer","layout"):
                check(r["Operation"] == "source", pos+" drew through a replaced layer")
                state = "setup read"
            else:
                state = "block entered"
            note = r["Basis"]
        elif block == "unused":
            state, note = "outside build", r["Basis"]
        elif block == "no counter":
            check(r["Owner"]=="init" and r["Call"] in ("atlas","battlefield"), pos+" has no counter")
            state, note = "registration", "Package-level definition of a sheet. The asset inventory checks live uses separately."
        elif tag in ("guarded","upstream","layer","rebound"):
            state, note = {"guarded":"excluded branch", "upstream":"classic caller",
                           "layer":"replaced layer", "rebound":"replaced layer"}[tag], r["Basis"]
        else:
            matches = [(i,s) for i,s in enumerate(rules) if short == s["File"] and re.fullmatch(s["Owner"], r["Owner"])]
            check(len(matches)==1, f"Review missing or ambiguous for {pos}")
            i, decision = matches[0]
            used.add(i)
            state, note = decision["Finding"], decision["Inspection"]
        r.update(Finding=state, Inspection=note)
    check(len(used)==len(rules), "Stale inactive rows "+str([n+2 for n in set(range(len(rules)))-used]))
    save(root/"calls.tsv", rows)
    return rows

