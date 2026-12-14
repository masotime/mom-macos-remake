"""Repeat recorded player commands on a separate running check.
Stop on the first unexpected panel. No progress is copied back to the source.
"""
from play import Run, brief
import argparse
import json

def replay(source, target, first, last):
    if target.d==source.d or target.d.name=="quest":
        raise ValueError("Replays need their own process and directory")
    for i in range(first, last+1):
        expected=json.loads((source.d/"out"/f"{i:06d}.json").read_text())
        a=expected["action"]
        result=target.do(a["X"], a["Y"], a["Button"], a["Ticks"], a["Shot"])
        print(brief(result),flush=True)
        for key in ("turn","layer","depth","wide","trace","ended"):
            if expected.get(key)!=result.get(key):
                raise SystemExit(f"Step {i} diverged on {key}. Inspect the frame before continuing.")
        if result.get("ended"): break

if __name__=="__main__":
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source")
    parser.add_argument("target")
    parser.add_argument("first",type=int)
    parser.add_argument("last",type=int)
    args=parser.parse_args()
    replay(Run(args.source),Run(args.target),args.first,args.last)
