"""Local player for isolated UI runs. Run build.py first. See README."""
from pathlib import Path
import hashlib
import json
import os
import re
import sys
import time

root = Path(__file__).resolve().parents[2]
base = root/".build/campaign"
data = root/"dist/Master of Magic HD.app/Contents/Resources/GameData"

class Run:
    def __init__(self, name):
        assert re.fullmatch(r"[a-zA-Z0-9_-]+",name)
        self.d = base/name

    def start(self, *args, campaign=False):
        binary = base/("campaign-player" if campaign else "play")
        if campaign:
            if args:
                raise ValueError("Start a clean campaign from the menu without flags")
            os.environ["MOM_PLAYTEST_TITLE"] = "1"
            os.environ.pop("MOM_PLAYTEST_REVIEW", None)
        if "-load" in args:
            args = list(args)
            i = args.index("-load")+1
            args[i] = str(Path(args[i]).resolve(strict=True))
        elif not args and os.getenv("MOM_PLAYTEST_TITLE") != "1":
            args = ("-sample",)
        command = [binary.name, "-music=false", "-data", str(data), *args]
        fingerprint = hashlib.sha256(binary.read_bytes()).hexdigest()
        self.d.mkdir()
        for subdir in ("in","out","captures","home"):
            (self.d/subdir).mkdir(mode=0o700)
        # Keep the replay origin explicit for future UI comparisons.
        origin = Path(args[args.index("-load")+1]).stem if "-load" in args else ""
        (self.d/"origin.json").write_text(json.dumps(dict(
            command=command, binary_sha256=fingerprint, campaign=campaign,
            checkpoint=origin, title=os.getenv("MOM_PLAYTEST_TITLE")=="1", panels=os.getenv("MOM_PLAYTEST_REVIEW",""))))
        os.chdir(self.d)
        os.environ["HOME"]=str(self.d/"home")
        os.environ["TMPDIR"]=str(self.d/"home")
        (self.d/"pid").write_text(str(os.getpid()))
        with open("play.log","w") as log:
            os.dup2(log.fileno(),1)
            os.dup2(log.fileno(),2)
        os.execv(binary,command)

    def last(self):
        files = sorted((self.d/"out").glob("*.json"))
        return json.loads(files[-1].read_text()) if files else {}

    def do(self, x=0, y=0, button="", ticks=15, shot="", save=""):
        assert ticks>0 and button in ("","left","right","in","out")
        assert not shot or re.fullmatch(r"[a-zA-Z0-9_-]+",shot)
        if shot and any((self.d/"captures"/(shot+ext)).exists() for ext in (".png",".jxl")):
            raise ValueError("Capture already recorded: "+shot)
        if save:
            if not re.fullmatch(r"[a-zA-Z0-9_-]+", save):
                raise ValueError("Expected a checkpoint name")
            if (self.d/(save+".magic-save")).exists():
                raise ValueError("Checkpoint already recorded: "+save)
        idx = getattr(self,"idx",None)
        if idx is None:
            idx = len(list((self.d/"in").glob("*.json")))
        cmd = dict(X=x,Y=y,Button=button,Ticks=ticks,Shot=shot,Save=save)
        file = f"{idx:06d}.json"
        path = self.d/"in"/file
        assert not path.exists()
        tmp=path.with_suffix(".tmp")
        tmp.write_text(json.dumps(cmd))
        tmp.rename(path)
        answer=self.d/"out"/file
        limit=time.monotonic()+75
        while not answer.exists():
            if time.monotonic()>limit:
                raise TimeoutError((self.d/"play.log").read_text()[-900:])
            try: os.kill(int((self.d/"pid").read_text()),0)
            # A sandboxed controller can write to the run directory yet have
            # no permission to signal the app. Use the bounded file wait.
            except PermissionError: pass
            except ProcessLookupError: raise RuntimeError((self.d/"play.log").read_text()[-1200:])
            time.sleep(.006)
        self.idx=idx+1
        reply = json.loads(answer.read_text())
        if save and reply.get("saved") != save:
            print(f"Recorder declined {save} at step {idx}. Request a new save on the world map.", file=sys.stderr)
        return reply

    def execute(self, command):
        if command=="?": return self.last()
        pointer, *data = command.split(",")
        button = dict(l="left",r="right",i="in",o="out",m="",w="")[pointer.lower()]
        if pointer.lower()=="w": x=y=0
        else:
            x,y = map(float,data[:2])
            data=data[2:]
            if pointer.isupper(): x,y=160+x*7,20+y*7
        ticks,shot,save = (data+["","",""])[:3]
        return self.do(round(x),round(y),button,int(ticks or 15),shot,save)

def brief(r):
    trace="/".join(r.get("trace") or [])
    when = "Menu" if r.get("menu") else f'T{r["turn"]+1}.{r.get("player")}'
    return (f'#{r["step"]} {when} {r["action"]["Shot"]} '
            f'{trace or ("End" if r["ended"] else "World")} '
            f'{"wide" if r["wide"] else "panel"} {r.get("depth")}/{r.get("layer")} '
            f'stack {r.get("selected","-")} {r.get("saved","")}')

if __name__=="__main__":
    run=Run(sys.argv[1])
    if sys.argv[2]=="campaign": run.start(*sys.argv[3:],campaign=True)
    if sys.argv[2]=="start": run.start(*sys.argv[3:])
    for command in sys.argv[2:]:
        r=run.execute(command)
        print(json.dumps(r) if command=="?" else brief(r),flush=True)
        if r["ended"]: break
