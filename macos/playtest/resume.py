"""Open a recorded position in the signed app, with an isolated save folder."""
import argparse
import csv
import gzip
import hashlib
import json
import os
from pathlib import Path
import re
import tempfile

root = Path(__file__).resolve().parents[2]
dist = root/"dist"
app = dist/"Master of Magic HD.app/Contents/MacOS/Master of Magic HD"


def read_checkpoint(ref, expected_turn=None):
    if not re.fullmatch(r"[a-zA-Z0-9_-]+/[a-zA-Z0-9_-]+", ref):
        raise ValueError("Use run/name, e.g. lastlight/VigilHD")
    with (dist/"Playtest/checkpoints.tsv").open(newline="") as fp:
        rows = [row for row in csv.DictReader(fp, delimiter="\t") if row["ref"]==ref]
    if not rows:
        raise ValueError("No recorded position called "+ref)
    if len(rows)>1 and expected_turn is None:
        raise ValueError("Reused name. Supply --turn with the correct HUD turn. "+
                         ", ".join(f'T{r["turn"]} {r["state"]}' for r in rows))
    found = [r for r in rows if r["state"]=="available" and
             (expected_turn is None or int(r["turn"])==expected_turn)]
    if len(found)!=1:
        raise ValueError("No surviving copy of this checkpoint for that turn")
    entry = found[0]
    path = dist/"Playtest Saves"/(ref+".magic-save")
    data = path.read_bytes()
    if hashlib.sha256(data).hexdigest()!=entry["sha256"]:
        raise ValueError("The archived save has changed")
    turn = json.loads(gzip.decompress(data))["turn"]+1
    if turn!=int(entry["turn"]):
        raise ValueError("The archive and save disagree about the turn")
    return path,turn


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("checkpoint", nargs="?", default="lastlight/VigilHD")
    p.add_argument("--turn", type=int, help="Verify HUD turn, required for reused names")
    p.add_argument("--check", action="store_true", help="Verify the save and executable without launching")
    p.add_argument("--music", action="store_true")
    args = p.parse_args()
    try:
        save,turn = read_checkpoint(args.checkpoint, args.turn)
    except (ValueError, OSError, KeyError) as err:
        p.error(str(err))
    if not app.is_file() or not os.access(app,os.X_OK):
        p.error("Build the HD app first with python3 macos/build.py --hd")
    print(f"{args.checkpoint} · HUD turn {turn}", flush=True)
    if args.check:
        return
    base = root/".build/manual-replays"
    base.mkdir(parents=True, exist_ok=True)
    work = tempfile.mkdtemp(prefix=f"T{turn}-", dir=base)
    print(f"Isolated home for saves and log → {work}", flush=True)
    os.chdir(work)
    os.execve(app, [str(app),"-music="+str(args.music).lower(),"-load",str(save)],
              dict(os.environ, HOME=work, TMPDIR=work))


if __name__=="__main__":
    main()
