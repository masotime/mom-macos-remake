"""Refresh or verify the code audit. Run from any working directory.

review.tsv captures the non-local decisions. The checked-in signatures cover
each function's ordered sequence of relevant calls, excluding source line
numbers. Shifting code will change clickable line numbers in the expanded
export but will not trigger a review of unrelated functions.
"""
import argparse
from collections import Counter, defaultdict
import csv
import hashlib
import io
from pathlib import Path
import re
import subprocess
import sys

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent.parent
SNAPSHOT = HERE / "routes.tsv"
SCANNER = ["go", "run", "-mod=readonly", "./macos/coverage/scan"]
DEFAULTS = {
    "canvas": ("canvas", "Allocates a render target. Its image inputs and downstream draws are tracked separately."),
    "shader": ("shader", "Compiles or selects a shader. Its sampled images are checked at draw sites."),
    "paint": ("HD art", "Sheet registration, embedded artwork, or shader program data."),
    "vector": ("vector", "Geometry primitive or path rendered directly on the current canvas."),
    "type": ("metrics/vector", "LBX supplies widths, advances and color. HD print paths use the scalable face in lib/font/hd.go or text/v2 directly."),
    "art": ("HD art", "Painted sheet, HD panel, vector decoration or live type. Trace the source call and its draw separately."),
    "dispatch": ("composition", "Passes a render target or executes a layer callback. The image reads and draws inside it are listed by their defining function."),
}


def tsv(rows):
    buf = io.StringIO(newline="")
    w = csv.writer(buf, delimiter="\t", lineterminator="\n")
    w.writerows(rows)
    return buf.getvalue()


def inventory(root=ROOT):
    rows = subprocess.check_output([*SCANNER, "-root", str(root)], text=True, cwd=ROOT)
    # Ask Go which local files the native build selects. This is a
    # dependency check, not evidence of runtime reachability.
    # Include locally replaced Go dependencies if they enter the game in
    # the future. A new tree needs a deliberate scanner scope decision.
    template = '{{.Dir}}{{range .GoFiles}}\t{{.}}{{end}}{{range .CgoFiles}}\t{{.}}{{end}}'
    records = subprocess.check_output(["go","list","-mod=readonly","-deps","-f",template,"./game/magic"],text=True,cwd=root)
    files=set()
    for record in records.splitlines():
        if not record: continue
        directory,*names=record.split("\t")
        if not Path(directory).is_relative_to(root):
            continue
        for src in names:
            name = (Path(directory)/src).relative_to(root).as_posix()
            if not name.startswith(("game/magic/", "lib/", "data/")):
                raise ValueError(f"The scanner does not yet cover {name}")
            files.add(name)
    result=list(csv.DictReader(io.StringIO(rows), delimiter="\t"))
    for row in result:
        row["Build"]="selected" if row["File"] in files else "unused"
    return result


def reviews():
    with (HERE / "review.tsv").open(newline="") as src:
        for r in csv.DictReader(src, delimiter="\t"):
            # File patterns are relative to game/magic except for lib/.
            if not r["Basis"]:
                raise ValueError(r)
            yield re.compile(r["File"]), re.compile(r["Owner"]), r


def decide(row, rules, used):
    if row.get("Build")=="unused":
        return "unused", "", "Outside the application dependency list reported by go list -deps."
    if row["Guard"] in {"classic", "dead"}:
        return "guarded", "", "The local branch excludes HD."
    if row["Operation"] in DEFAULTS:
        tag, why = DEFAULTS[row["Operation"]]
        return tag, "", why
    name = row["File"].removeprefix("game/magic/")
    matching = [n for n,(files, owners, r) in enumerate(rules)
                if files.fullmatch(name) and owners.fullmatch(row["Owner"])
                and r["Operation"] in ("*", row["Operation"])]
    if not matching:
        return "pending", "", ""
    if len(matching) != 1:
        nums = [i+2 for i in matching]
        raise ValueError(f"Overlapping review.tsv rows {nums} for {name} {row['Owner']} {row['Operation']}")
    used.add(matching[0])
    r = rules[matching[0]][2]
    return r["Result"], r["Cases"], r["Basis"]


def audit(rows, rules):
    expanded = [list(rows[0]) + ["Result", "Cases", "Basis"]]
    by_owner = defaultdict(list)
    pending = Counter()
    results = Counter()
    used = set()
    for row in rows:
        decision = decide(row, rules, used)
        expanded.append([*row.values(), *decision])
        owner = (row["File"], row["Owner"])
        results[decision[0]] += 1
        by_owner[owner].append([row[k] for k in ("Guard", "Operation", "Call", "Arguments")] + list(decision))
        if decision[0] == "pending":
            pending[owner] += 1
    if len(used) != len(rules):
        nums = [i+2 for i in range(len(rules)) if i not in used]
        raise ValueError(f"Unused review.tsv rows {nums}")
    signatures = [["File", "Owner", "Count", "Reviewed routes", "Signature"]]
    for owner, calls in sorted(by_owner.items()):
        tags = Counter(c[4] for c in calls)
        digest = hashlib.sha256(tsv(calls).encode()).hexdigest()[:24]
        tags = " / ".join(f"{name} {n}" for name, n in sorted(tags.items()))
        signatures.append([*owner, str(len(calls)), tags, digest])
    return expanded, signatures, pending, results


def main():
    args = argparse.ArgumentParser(description=__doc__)
    args.add_argument("--write", action="store_true", help="accept reviewed calls after checking the changes")
    args.add_argument("--out", type=Path, help="full call list for navigation")
    args.add_argument("--baseline", type=Path, help="also inventory a preserved pre-edit source tree")
    opt = args.parse_args()
    rows = inventory()
    rules = list(reviews())
    full, signatures, pending, results = audit(rows, rules)
    print(len(rows), "calls in", len(signatures)-1, "owners across", len({r["File"] for r in rows}), "files")
    print(dict(sorted(results.items())))
    if opt.out:
        opt.out.parent.mkdir(parents=True, exist_ok=True)
        opt.out.write_text(tsv(full))
    if opt.baseline:
        previous = inventory(opt.baseline.resolve())
        print(len(previous), "original calls", dict(Counter(r["Operation"] for r in previous)))
        if opt.out:
            opt.out.with_suffix(".original.tsv").write_text(tsv([list(previous[0]), *(r.values() for r in previous)]))
    if pending:
        for (name, owner), count in sorted(pending.items()):
            print(name.removeprefix("game/magic/"), owner, count)
        sys.exit(f"{sum(pending.values())} calls need review")
    old = SNAPSHOT.read_text() if SNAPSHOT.exists() else ""
    current = tsv(signatures)
    if current != old:
        previous = {tuple(x[:2]):x[2:] for x in csv.reader(io.StringIO(old),delimiter="\t")}
        for row in signatures:
            if previous.pop(tuple(row[:2]), None) != row[2:]:
                print("changed", *row[:-1])
        for key in previous:
            print("removed", *key)
        if not opt.write:
            sys.exit("Inspect changed calls with --out, update review.tsv where needed, then pass --write.")
        SNAPSHOT.write_text(current)
    print("Source review matches")


if __name__ == "__main__":
    main()
