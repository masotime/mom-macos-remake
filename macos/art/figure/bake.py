"""Rebuild named models or recipes using the same ID table as the game."""
import argparse
import csv
from pathlib import Path
import subprocess
import sys

from sheets import complete

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[2]
ART=ROOT/"game/magic/combat/hdart"
WORK=ROOT/".build/figure"
CATALOGUE=ART/"roster.tsv"


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("names",nargs="+",help="model names, recipe filenames without .py or all")
    p.add_argument("--preview",action="store_true",help="two example frames under .build/figure")
    mode=p.add_mutually_exclusive_group()
    mode.add_argument("--resume",action="store_true",help="skip models whose sheets pass the PNG checks")
    mode.add_argument("--verify",action="store_true",help="check existing sheets without invoking Blender")
    args=p.parse_args()
    WORK.mkdir(parents=True,exist_ok=True)
    with CATALOGUE.open() as f:
        models=list(csv.DictReader(f,delimiter="\t"))
    names=set(args.names)
    unknown=names-{"all"}-{r[c] for c in ("Model","Recipe") for r in models}
    if unknown:
        p.error(f"Unknown names {sorted(unknown)}")
    errors=[]
    for row in models:
        name,script=row["Model"],row["Recipe"]
        if not names.intersection(("all",name,script)):
            continue
        out=WORK if args.preview else ART
        outputs=[out/f"{name}-{i:02}.png" for i in ((0,9) if args.preview else range(12))]
        if args.verify:
            errors.extend(f.name for f in outputs if not complete(f))
            continue
        if args.resume and all(complete(f) for f in outputs):
            continue
        log=WORK/(name+".log")
        print(f"Baking {name}",flush=True)
        cmd=[sys.executable,str(HERE/(script+".py")),name]
        if args.preview:
            cmd+=["--preview"]
        with log.open("w") as dst:
            run=subprocess.run(cmd,stdout=dst,stderr=subprocess.STDOUT)
        if run.returncode or not all(complete(f) for f in outputs):
            print(f"Failed {name}. See {log}",flush=True)
            errors.append(name)
    if errors:
        raise SystemExit(f"Missing or broken assets: {', '.join(errors)}")


if __name__=="__main__":
    main()
