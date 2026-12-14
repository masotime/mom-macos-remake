"""Join the source review to measured execution of enclosing Go source blocks.

Block entry is a lead for reviewing indirect dispatch. It is not proof that
an individual call ran, or that a composed image reached a visible screen.
A batch also includes the launch and restore of the short-lived QA process.
"""
import argparse
from bisect import bisect_left
from collections import Counter, defaultdict
import csv
import json
from pathlib import Path
import re

from register import tsv
from locations import column_location

BLOCK=re.compile(r"^github\.com/kazzmir/master-of-magic/([^:]+):(\d+)\.(\d+),(\d+)\.(\d+) \d+ (\d+)$")

def measure(stage,rows):
    src=json.loads((stage/"offsets.json").read_text())
    locations=defaultdict(list)
    matches=[{} for row in rows]
    for i,r in enumerate(rows):
        f=r["File"]
        if r["Build"]=="unused": continue
        y, x = int(r["Line"]), int(r["Column"])
        if f in src:
            position = column_location(src[f], y, x)
            if not position:
                continue
            y, x = position
        locations[f].append((y,x,i))
    for target in locations.values(): target.sort()
    # Counter files from this binary have the same source spans. Merge
    # per-batch hits before joining code locations, keeping unexecuted spans.
    ranges=defaultdict(set)
    found=0
    for path in sorted((stage/"blocks").glob("*/blocks.txt")):
        found+=1
        with path.open() as raw:
            for line in raw:
                m=BLOCK.match(line)
                if not m or m[1] not in locations:continue
                k=(m[1],int(m[2]),int(m[3]),int(m[4]),int(m[5]))
                seen=ranges[k]
                if int(m[6]): seen.add(path.parent.name)
    if not found or not ranges: raise RuntimeError("No blocks, rerun the QA build with --blocks")
    for (f,y,x,ye,xe),batches in ranges.items():
        table=locations[f]
        a=bisect_left(table,(y,x))
        b=bisect_left(table,(ye,xe))
        for _,_,i in table[a:b]:
            matches[i][(ye-y,xe-x,y,x)]=batches
    for row,matched in zip(rows,matches):
        labels=sorted(matched[min(matched)]) if matched else []
        if row["Build"]=="unused": status="unused"
        elif not matched: status="no counter"
        elif labels: status="entered"
        else: status="not entered"
        yield {**row,"Block":status,"Batches":" ".join(labels)}

def run(stage,review,out):
    with review.open(newline="") as src:
        rows=list(measure(stage,list(csv.DictReader(src,delimiter="\t"))))
    out.parent.mkdir(parents=True,exist_ok=True)
    out.write_text(tsv([list(rows[0]),*(r.values() for r in rows)]))
    print("Enclosing blocks",dict(Counter(r["Block"] for r in rows)))
    print("By source review")
    for result in sorted(set(r["Result"] for r in rows)):
        sub=[r for r in rows if r["Result"]==result]
        print(result,dict(Counter(r["Block"] for r in sub)))
    return rows

if __name__=="__main__":
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("stage",type=Path)
    p.add_argument("review",type=Path)
    p.add_argument("--out",type=Path)
    args=p.parse_args()
    run(args.stage,args.review,args.out or args.stage/"executed.tsv")
