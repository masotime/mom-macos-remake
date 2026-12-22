"""Run the HD renderer fixtures in isolated groups. Paths relative to the caller."""
import argparse
from collections import Counter
from pathlib import Path
import re
import subprocess
import sys

HERE=Path(__file__).resolve().parent
# Keep scenarios which intentionally change a fixture's model in separate
# processes. In particular, the final turns, terrain and event spells mutate it.
BATCHES=[
    "menu retry preferences",
    "setup",
    "watch fizzle atlas",
    "casting",
    "books",
    "workshop paging vault",
    "wards combatui targets",
    "choices buttons",
    "sites",
    "notices reports works",
    "roster council audience",
    "towns citizens",
    "terrain coast",
    "events loot",
    "rituals globals",
    "battle pointers fields",
    "cards index catalogue manual",
    "siege",
    "arrivals",
    "crown",
    "ending",
    "civic scout construction citylists",
    "market study",
    "orders",
    "champion muster",
    "realm treaties recenter",
    "ceremonies mementos storage",
    "embassy library grimoire",
    "help",
    "emergence variants charges",
    "recruits",
    "transitions",
    "hover",
    "handoff",
    "estate",
    "boundary",
    "planet",
    "picking",
    "opening",
    "ground",
    "score",
    "targetmirror",
    "accounts",
    "fieldorders",
    "tribute",
    "holdout",
    "founding",
]
AFTER_ONLY={"founding","accounts","fieldorders","tribute","holdout","ground","score","targetmirror","opening","planet","buttons","retry","paging","targets","citylists","storage","emergence","variants","charges","recruits"}

# These probes use their own fixtures or extra animation frames. They are
# registered for focused runs, outside the fixed before/after comparison.
FOCUSED = {
    "actors", "apparition", "autocast", "battlehelp", "buildturn", "census",
    "chamber", "corruption", "detected", "familiars", "finds", "firelight", "garrison", "idle", "income",
    "leaves", "metals", "names", "nodecast", "owners", "phantoms", "raising",
    "returning", "townorder", "victors", "witness",
}

def batches(before=False):
    names=Counter(" ".join(BATCHES).split())
    registered=set()
    for probe in HERE.glob("probe_*.go.txt"):
        registered.update(re.findall(r'probes\["(\w+)"\]',probe.read_text()))
    names.update(FOCUSED)
    if set(names)!=registered or max(names.values())!=1:
        raise ValueError(f"Check probe list {set(names)^registered} {names.most_common(1)}")
    for batch in BATCHES:
        cases=[g for g in batch.split() if not before or g not in AFTER_ONLY]
        if cases:
            yield cases

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--out",required=True,type=Path)
    p.add_argument("--before",action="store_true")
    p.add_argument("--load",type=Path)
    p.add_argument("--reuse",action="store_true",help="use the last QA build for this edition")
    p.add_argument("--blocks",action="store_true")
    p.add_argument("--start",type=int,default=1)
    p.add_argument("--stop",type=int)
    args=p.parse_args()
    built=args.reuse
    root=args.out.resolve()
    root.mkdir(parents=True,exist_ok=True)
    captured={}
    for i,groups in enumerate(batches(args.before),1):
        if i<args.start or (args.stop and i>args.stop): continue
        run=[sys.executable,HERE/"render.py","--out",root]
        if built:run+=["--reuse"]
        if args.before:run+=["--before"]
        if args.load:run+=["--load",args.load.resolve(strict=True)]
        if args.blocks:run+=["--blocks"]
        print(f"Batch {i}",*groups,flush=True)
        subprocess.run(run+groups,check=True)
        log=root/"logs"/(",".join(groups)+".txt")
        for frame in re.findall(r"(?m)^FRAME (\S+)$",log.read_text()):
            if frame in captured:
                raise ValueError(f"Frame {frame} repeated in {log} and {captured[frame]}")
            if not (root/"frames"/(frame+".png")).exists():
                raise ValueError(f"Missing {frame} from {log}")
            captured[frame]=log
        built=True

if __name__=="__main__": main()
