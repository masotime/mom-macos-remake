"""Verify the release app independently of all instrumentation and player saves."""
import argparse
from datetime import datetime
import json
import os
from pathlib import Path
import plistlib
import subprocess
import sys
import tempfile
import time

from evidence import check
from register import HERE, ROOT, tsv
from report import sha
sys.path.insert(0, str(ROOT/"macos"))
from opening import picture


def archives(folder):
    files={p.name.upper():sha(p) for p in folder.iterdir() if p.suffix.lower()==".lbx"}
    check(len(files)==101, f"Expected 101 English GOG data files in {folder}")
    return files


def output(*args):
    return subprocess.check_output(args,text=True).strip()


def launch(binary, name, save, stage, helper=None):
    cmd=[binary, "-music=false"]
    message="Restored campaign" if save else "Main menu displayed"
    limit=30 if save else 100
    if save:
        cmd.extend(["-load",save.resolve(strict=True)])
    with tempfile.TemporaryDirectory(prefix="launch-",dir=stage) as temp:
        log=stage/(name+".log")
        app_log=Path(temp)/"Library/Application Support/Master of Magic HD/Latest.log"
        if helper:
            try:
                subprocess.run([helper, binary.parents[2], temp, str(limit), message, *cmd[1:]], check=True, timeout=limit+35)
            finally:
                if app_log.is_file():
                    log.write_text(app_log.read_text())
        else:
            with log.open("wb") as fp:
                process=subprocess.Popen(cmd,env={**os.environ,"HOME":temp,"TMPDIR":temp},cwd=temp,stdout=fp,stderr=fp)
                try:
                    end=time.monotonic()+limit
                    while time.monotonic()<end:
                        check(process.poll() is None, f"{name} exited early. Check {log}")
                        if app_log.exists() and message in app_log.read_text():
                            try:
                                process.wait(timeout=3)
                                raise RuntimeError(f"{name} exited early. Check {log}")
                            except subprocess.TimeoutExpired:
                                break
                        time.sleep(.15)
                    else:
                        raise RuntimeError(f"Timed out waiting for {message}. Check {log}")
                finally:
                    if process.poll() is None:
                        process.terminate()
                        try:
                            process.wait(timeout=7)
                        except subprocess.TimeoutExpired:
                            process.kill()
                            process.wait()
        lines=app_log.read_text()
        elapsed=None
        check("Renderer: Metal (darwin/arm64)" in lines and "Contents/Resources/GameData" in lines, lines[-600:])
        check("Saves: "+str(app_log.parent/"Saves") in lines, "Unexpected save directory")
        check("Arcanus sample" not in lines, f"Unexpected demonstration in {log}")
        if save:
            check("Opening cinematic:" not in lines and "Main menu displayed" not in lines, log)
        else:
            order=["Opening cinematic: 13 scenes", *[f"Opening scene {i} of 13 " for i in range(1,14)],
                   "Finished opening cinematic: 330 frames (330 HD)", message]
            if (binary.parents[1]/"Resources/GameData/Opening.mp4").is_file():
                order.insert(-2, f"Cinematic pictures decoded: {picture.TOTAL}")
            check(all(lines.count(part)==1 for part in order), lines[-1200:])
            check([lines.index(part) for part in order]==sorted(lines.index(part) for part in order), log)
            def timestamp(marker):
                stamp=next(line[:26] for line in lines.splitlines() if marker in line)
                return datetime.strptime(stamp,"%Y/%m/%d %H:%M:%S.%f")
            elapsed=(timestamp(order[-2])-timestamp(order[0])).total_seconds()
            original = binary.parents[1]/"Resources/GameData/INTRO.LBX"
            expected = picture.TOTAL/picture.FPS if picture.picture_digest(original) == picture.ORIGINAL else 55
            check(expected - 1 <= elapsed <= expected + 20, f"Unexpected opening duration {elapsed:.2f}s")
            print(f"13 scenes in {elapsed:.2f}s",flush=True)
            check("Restored campaign" not in lines and "Starting game with" not in lines and
                  "Create neutral player" not in lines and not list((app_log.parent/"Saves").glob("*.magic-save")), log)
        check(message in lines and not any(word in log.read_text() for word in ("panic:", "fatal error:", "Error: unable to load game")),log)
        status=next(l[l.index(message):] for l in lines.splitlines() if message in l)
        print(name, status,flush=True)
        return status,elapsed


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--app",type=Path,default=ROOT/"dist/Master of Magic HD.app")
    p.add_argument("--data",type=Path,default=Path.home()/"Downloads/master_of_magic_classic/DOS")
    method=p.add_mutually_exclusive_group()
    method.add_argument("--launch",action="store_true",help="start the app with isolated HOME for each smoke check")
    method.add_argument("--background",action="store_true",help="use Launch Services in a new hidden app instance for each check")
    p.add_argument("--menu-only",action="store_true",help="check startup without the two private campaign saves")
    p.add_argument("--out",type=Path,default=ROOT/".build/coverage/bundle")
    args=p.parse_args()
    if args.menu_only and not (args.launch or args.background):
        p.error("--menu-only needs --launch or --background")
    app=args.app.resolve(strict=True)
    stage=args.out.resolve()
    stage.mkdir(exist_ok=True,parents=True)
    info=app/"Contents/Info.plist"
    subprocess.run(["plutil","-lint",info],check=True)
    plist=plistlib.loads(info.read_bytes())
    check(plist["CFBundleIdentifier"]=="local.masotime.masterofmagic.hd" and plist["NSHighResolutionCapable"],"Wrong target")
    binary=app/"Contents/MacOS"/plist["CFBundleExecutable"]
    subprocess.run(["codesign","--verify","--deep","--strict","--verbose=2",app],check=True)
    check(output("lipo","-archs",binary)=="arm64","Wrong architecture")
    build=output("go","version","-m",binary)
    check("GOOS=darwin" in build and "-trimpath=true" in build and "-cover" not in build and "-overlay" not in build, "Wrong build flags")
    symbols=output("go","tool","nm",binary)
    for token in ("game/magic/game.(*Game).coverage","game/magic/game.(*audit).", "ebiten/v2.CoverageDraw"):
        check(token not in symbols, f"QA symbol found {token}")
    original=archives(args.data)
    check(original==archives(app/"Contents/Resources/GameData"),"Archive digest mismatch")
    film=app/"Contents/Resources/GameData/IntroHD/index.json"
    opening={}
    if original["INTRO.LBX"]==picture.ORIGINAL:
        opening["picture"]=picture.verify(film.parents[1])
        opening["picture_frames"]=picture.TOTAL
    if film.exists() or not opening:
        manifest=json.loads(film.read_text())
        check(manifest["source"]==original["INTRO.LBX"] and len(manifest["frames"])==330, film)
        check(set(manifest["frames"].values())==set(manifest["sha256"]) and len(manifest["sha256"])==206, film)
        for key,value in manifest["sha256"].items():
            check(sha(film.parent/(key+".png"))==value, f"Damaged movie frame {key}")
        opening["opening"]=sha(film)
        opening["opening_frames"]=len(manifest["frames"])
    (stage/"archives.tsv").write_text(tsv([["File","SHA256"],*sorted(original.items())]))
    result={"identifier":plist["CFBundleIdentifier"],"sha256":sha(binary),"bytes":binary.stat().st_size,
            **opening,
            "architecture":"arm64","archives":len(original),"signature":"ad hoc, verified",
            "go":build.splitlines()[0].split()[-1]}
    print(result,flush=True)
    if args.launch or args.background:
        helper=None
        if args.background:
            helper=stage/"launch"
            subprocess.run(["swiftc",HERE/"launch.swift","-o",helper],check=True)
            result["method"]="Launch Services, background"
        else:
            result["method"]="direct"
        cases=[("new",None)]
        if not args.menu_only:
            cases.extend([("early",ROOT/"dist/Playtest Saves/quest/T001.magic-save"),
                          ("vigil",ROOT/"dist/Playtest Saves/lastlight/VigilHD.magic-save")])
        for name, save in cases:
            result[name],elapsed=launch(binary,name,save,stage,helper)
            if elapsed is not None:
                result["opening_seconds"]=round(elapsed,3)
    (stage/"bundle.json").write_text(json.dumps(result,indent=2)+"\n")


if __name__=="__main__":
    main()
