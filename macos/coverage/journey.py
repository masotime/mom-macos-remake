"""Replay selected campaign inputs using the current rendering code on Metal.

Run from the project root. Each invocation uses fresh private input, capture and
settings directories. The original logs and campaign saves are strictly inputs.
"""
import argparse
import csv
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
import time

here = Path(__file__).resolve().parent
root = here.parents[1]
archives = root/"dist/Playtest"
saves = root/"dist/Playtest Saves"
data = root/"dist/Master of Magic HD.app/Contents/Resources/GameData"
binary = root/".build/coverage/build-journey/coverage"
cases = {"opening": "quest/T001", "temple": "quest/Alder02", "victory": "lastlight/VigilHD"}


def install(game, build, inject, replace):
    """Extend the bitmap probes with the campaign driver's pointer protocol.

    Record every tick, even when several thousand ticks separate commands.
    Keep only the campaign's update and draw logic. No staged event hooks.
    """
    inject(game/"main.go", [
        ("func (game *MagicGame) Update() error {", "func (game *MagicGame) tick() error {"),
        ("    inputmanager.Update()", ""),
        ("func (game *MagicGame) Draw(screen", "func (game *MagicGame) render(screen"),
        ("menu := mainview.MakeMainScreen(", 'test.stage="main.runMainMenu"\n    menu := mainview.MakeMainScreen('),
        ("ebiten.SetRunnableOnUnfocused(true)", """ebiten.SetRunnableOnUnfocused(true)
    ebiten.SetScreenClearedEveryFrame(false)
    ebiten.SetTPS(ebiten.SyncWithFPS)"""),
    ])
    inject(game/"inputmanager/input.go", [("x, y := ebiten.Wheel()", "x, y := 0.0, 0.0")], """
func TestPointer(x,y int, button string) {
    theInputManager.Counter++
    CoveragePointer(x,y,button)
}
""")
    driver = (here.parent/"playtest/driver.go.txt").read_text()
    # Remove the ability to write games and drive the original render method
    # for each single update. SyncWithFPS also covers long waits in combat.
    start = driver.index('\t\t\tif a.Save != ""')
    stop = driver.index("\n\t\t}", start)
    driver = driver[:start]+driver[stop:]
    for old, new in [
        ('\t"time"\n', ''),
        ('\tgamelib "github.com/kazzmir/master-of-magic/game/magic/game"\n', ''),
        ('info["turn"] = test.lastTurn', '''info["turn"] = test.lastTurn
    info["rendered"] = rendered
    info["textures"] = textures
    info["updates"] = updates
    info["lastDraw"] = lastDraw
    info["legacy"] = legacy
    textures = map[string]int{}
    legacy = map[string]int{}
    updates = map[string]int{}'''),
        ('until := time.Now().Add(30 * time.Millisecond)', 'if pendingDraw { return nil }'),
        ('err := game.tick()', '''ebiten.CoverageDraw = observeUpdate
        err := game.tick()
        ebiten.CoverageDraw = nil
        pendingDraw = true'''),
        ('if time.Now().After(until) {\n\t\t\tbreak\n\t\t}', 'break'),
        ('if test.current == nil || test.remaining > 0 {', 'if test.current == nil || !pendingDraw {'),
        ('game.render(test.frame)', '''lastDraw = map[string]int{}
    ebiten.CoverageDraw = observeDraw
    game.render(test.frame)
    ebiten.CoverageDraw = nil
    pendingDraw = false
    rendered++
    if rendered != test.elapsed { panic("missed frame") }'''),
        ('screen.DrawImage(test.frame, nil)', '''screen.DrawImage(test.frame, nil)
    if test.remaining > 0 { return }'''),
    ]:
        if driver.count(old) != 1:
            raise ValueError(old)
        driver = driver.replace(old, new)
    path = build/"journey.go"
    path.write_text(driver+"""
var rendered int64
var pendingDraw bool
var textures = map[string]int{}
var updates = map[string]int{}
var lastDraw = map[string]int{}
var legacy = map[string]int{}

func observeDraw(path string) {
    if strings.HasPrefix(path, "@") {
        textures[path[1:]]++
        lastDraw[path[1:]]++
    } else { legacy[path]++ }
}
func observeUpdate(path string) {
    if strings.HasPrefix(path, "@") {
        updates[path[1:]]++
    } else { legacy[path]++ }
}
""")
    replace[str(game/"journey.go")] = str(path)


def observe_route(game, inject):
    """Observe the rendered tile and result page only in the private replay."""
    inject(game/"inputmanager/input.go", [], """
var VisibleRider [2]int
var EndingPage string
""")
    draw = "            if !combat.drawGuardFormation(screen, unit, unitOptions, dying, use) {"
    inject(game/"combat/combat-screen.go", [(draw, """
            if !unit.Moving && unit.Unit.GetName() == "Death Knights" {
                x, y := int(scale.Scale(tx)), int(scale.Scale(ty))
                if !scale.Wide {
                    x += scale.PanelX
                    y += scale.PanelY
                }
                inputmanager.VisibleRider = [2]int{x,y}
            }
""" + draw)])
    inject(game/"score/view.go", [('func (p *Pages) Draw(dst *ebiten.Image) {', """
func (p *Pages) Draw(dst *ebiten.Image) {
    inputmanager.EndingPage = "hall"
    if p.Report != nil { inputmanager.EndingPage = "score" }
""")])
    inject(game/"journey.go", [
        ('game.render(test.frame)', '''inputmanager.VisibleRider = [2]int{}
    inputmanager.EndingPage = ""
    game.render(test.frame)'''),
        ('info["rendered"] = rendered', '''info["rendered"] = rendered
    info["routeVersion"] = 2
    if inputmanager.VisibleRider != [2]int{} { info["rider"] = inputmanager.VisibleRider }
    if inputmanager.EndingPage != "" { info["endPage"] = inputmanager.EndingPage }'''),
        ('c.Workers, c.Farmers}', 'c.Workers, c.Farmers, c.WorkRemaining()}'),
    ])


def digest(path):
    with path.open("rb") as source:
        return hashlib.file_digest(source, "sha256").hexdigest()


def origin(case):
    with (archives/"checkpoints.tsv").open() as fp:
        row, = (r for r in csv.DictReader(fp, delimiter="\t") if r["ref"] == cases[case])
    file = saves/(row["ref"]+".magic-save")
    if row["state"] != "available" or digest(file) != row["sha256"]:
        raise ValueError(f"Changed source checkpoint {file}")
    return file, row


def commands(case):
    interval = range(19) if case == "opening" else range(52,71)
    with (archives/"commands.jsonl").open() as fp:
        for line in fp:
            entry = json.loads(line)
            step = entry["step"]
            if step > interval[-1]:
                break
            if step in interval:
                command = entry["command"]
                command["Save"] = ""
                # These are the centers of controls in the rebuilt UI. The
                # pre-audit save lacks map-view state and selects the garrison
                # on load, so explicitly select the six-member field army.
                targets = {3:(1240,799), 8:(468,867), 17:(1578,866), 53:(1578,941),
                           59:(1820,1236), 60:(1815,868), 61:(2130,1074)}
                if step in targets:
                    command["X"],command["Y"] = targets[step]
                if step == 10:
                    # The values are printed in the card now.
                    command["Shot"] = "stats"
                if step == 55:
                    # Let the defender finish moving. Step 56 opens Info.
                    command = wait(19, "combat-ready")
                # Both marches cross two squares. Preview, cancel the first
                # one once, then use Move to issue the actual order.
                if step in (3, 52):
                    preview = "march-preview" if step == 3 else "temple-preview"
                    yield None, dict(command, Ticks=12, Shot=preview)
                    if step == 3:
                        yield None, dict(X=2231,Y=1353,Button="left",Ticks=10,Shot="march-cancel",Save="")
                        yield None, dict(command, Ticks=12, Shot="march-again")
                    command = dict(command, X=2429, Y=1353)
                yield step, command
                if step == 0:
                    yield None, dict(X=936,Y=799,Button="right",Ticks=32,Shot="selected",Save="")
                    for i, name in enumerate(("gold", "mana", "food")):
                        yield None, dict(X=2202+i*128,Y=467,Button="left",Ticks=12,Shot="income-"+name,Save="")
                        yield None, dict(X=1240,Y=799,Button="right",Ticks=12,Shot="",Save="")


def wait(ticks, shot=""):
    return dict(X=0, Y=0, Button="", Ticks=ticks, Shot=shot, Save="")


def return_from_battle(send, command):
    # The battle report may lead to a second, optional modal. Only click
    # again if that specific notice still owns the input layer.
    state = send(dict(command, Shot=""))
    if "game.raisedCompany" in (state["trace"] or []):
        notice = send(wait(40, "the-dead-rise"))
        if "game.raisedCompany" not in (notice["trace"] or []) or notice["layer"] != 1 or notice["wide"]:
            raise ValueError("Unexpected screen before dismissing the undead notice")
        return send(dict(command, X=1280, Y=1134))
    return send(wait(1, command["Shot"]))


def advance_result(state):
    """Only click a visible results button after the Mastery film."""
    trace = state.get("trace") or []
    if "game.endCampaign" not in trace or "game.doSpellOfMasteryVictory" not in trace:
        return None
    if state.get("endPage") == "score":
        return dict(X=1925, Y=1305, Button="left", Ticks=22, Shot="hall", Save="")
    if state.get("endPage") == "hall":
        return dict(X=1985, Y=1305, Button="left", Ticks=22, Shot="menu", Save="")


def run(case, out):
    file, row = origin(case)
    d = out/case
    d.mkdir(parents=True)
    for sub in ("in", "out", "captures", "home"):
        (d/sub).mkdir(mode=0o700)
    (d/"origin.json").write_text(json.dumps(row, indent=2)+"\n")
    env = {**os.environ, "HOME":str(d/"home"), "TMPDIR":str(d/"home"), "MOM_PLAYTEST_TITLE":""}
    serial = 0

    def send(command):
        nonlocal serial
        if command["Save"]:
            raise ValueError("Unexpected save request")
        name = f"{serial:06}.json"
        tmp = d/"input.tmp"
        tmp.write_text(json.dumps(command))
        tmp.rename(d/"in"/name)
        end = time.monotonic() + max(90, command["Ticks"] * 0.25)
        reply = d/"out"/name
        while not reply.is_file():
            if proc.poll() is not None:
                raise ChildProcessError((case,serial,(d/"game.log").read_text()[-2000:]))
            if time.monotonic() > end:
                raise TimeoutError((case,serial))
            time.sleep(0.035)
        r = json.loads(reply.read_bytes())
        if r["action"] != command or serial != r["step"] or r["ended"] or r["rendered"] != r["ticks"]:
            raise ValueError((case,serial,command))
        if serial==0 and r["turn"]+1 != int(row["turn"]):
            raise ValueError(f"Wrong turn on {case} load")
        if command["Shot"] or r["legacy"] or serial%10==0 or r.get("menu"):
            print(case, serial, r["turn"]+1, r["ticks"], command["Shot"],
                  ",".join((r["trace"] or [])[:2]), sum(r["textures"].values()), r["legacy"], flush=True)
        serial += 1
        return r

    with (d/"game.log").open("w") as log, subprocess.Popen(
            [binary, "-music=false", "-data", data, "-load", file],
            cwd=d, env=env, stdout=log, stderr=subprocess.STDOUT) as proc:
        try:
            if case == "victory":
                send(wait(32, "ready"))
                r = send(dict(X=2302,Y=1312,Button="left",Ticks=64,Shot="handover",Save=""))
                for k in range(450):
                    if any("LabVortexScreen" in name for name in r["trace"] or []):
                        break
                    r = send(wait(38))
                else:
                    raise RuntimeError(f"Timed out before mastery on {r['trace']}")
                r = send(wait(2,"ritual"))
                phase, frame = "vortex", 0
                for k in range(36):
                    if r.get("endPage") == "score":
                        for expected in ("hall", "menu"):
                            command = advance_result(r)
                            if not command or command["Shot"] != expected:
                                raise ValueError(f"Expected a button for {expected}")
                            r = send(command)
                        break
                    if any("EndScreen" in name for name in r["trace"] or []) and phase!="throne":
                        phase, frame = "throne", 0
                    frame+=1
                    r = send(wait(92, f"{phase}-{frame:02}"))
                else:
                    raise RuntimeError(f"Timed out before returning to the menu on {r['trace']}")
            else:
                if case == "temple":
                    send(wait(24, "ready"))
                for step, command in commands(case):
                    if step == 58:
                        # The defender can move before the first human order.
                        # Right-click the tile actually drawn on the last frame.
                        if not r.get("rider"):
                            raise ValueError("No Death Knights in view after Info")
                        command["X"], command["Y"] = r["rider"]
                    r = return_from_battle(send, command) if step == 70 else send(command)
                    if step == 55:
                        for _ in range(30):
                            if (r["trace"] or [""])[0] == "game.doCombat":
                                break
                            r = send(wait(12))
                        else:
                            raise ValueError("Never reached the player's turn")
                    if step == 69 and r.get("depth") != 3:
                        # A longer auto battle must not consume the click
                        # meant for its debrief.
                        for i in range(1,25):
                            r = send(wait(200, f"outcome-{i:02}"))
                            if r.get("depth") == 3:
                                break
                        else:
                            raise ValueError("Auto battle did not finish")
        finally:
            if proc.poll() is None:
                proc.terminate()
                try:
                    proc.wait(timeout=8)
                except subprocess.TimeoutExpired:
                    proc.kill()
    origin(case)


def check_orders(case, frames):
    from evidence import check
    opening = case == "opening"
    original = frames["selected" if opening else "ready"]
    def check_unchanged(name):
        current = frames[name]
        for field in ("selected", "stacks", "turn", "gold", "mana", "food"):
            check(current.get(field) == original.get(field), f"{name} changed {field}")
        return current

    for name in (["march-preview", "march-again"] if opening else ["temple-preview"]):
        state = check_unchanged(name)
        check("game.confirmRoute" in (state["trace"] or []), f"Missing preview at {name}")
    if opening:
        state = check_unchanged("march-cancel")
        check(state["wide"] and "game.confirmRoute" not in (state["trace"] or []), "March did not cancel")
        for name in ("income-gold", "income-mana", "income-food"):
            state = check_unchanged(name)
            check(not state["wide"] and state["layer"] > original["layer"], f"Missing report at {name}")


def milestones(case, frames):
    """Check observable endpoints as well as art usage, so a missed click fails."""
    from evidence import check
    def seen(name, src):
        return frames[name]["lastDraw"].get("game/magic/"+src,0)
    def phase(name, path):
        return any(path in f for f in (frames[name]["trace"] or []))
    if case=="opening":
        check(frames["selected"].get("selected")==1, "Field army was not selected")
        for name in ("field-orc","orc","stats"):
            check(seen(name,"skin/orders.png") >= 12 and seen(name,"skin/deed5.png"), name)
        check(frames["field-orc"]["layer"] == 1 and phase("orc","doCityScreen"), "Unit inspection")
        check(len(frames["march"]["stacks"])==1 and len(frames["march"]["stacks"][0][2])==8, "Army did not merge")
        check(seen("shield-help","skin/orders.png") > seen("orc","skin/orders.png"), "Shield help")
        check(seen("rank-help","skin/deed5.png") > seen("orc","skin/deed5.png"), "Experience help")
        for name in ("production","stables","granary"):
            check(seen(name,"skin/recruits.png") and seen(name,"cityview/hdart/district.png"), name)
        check(frames["chosen"]["cities"][0][4]=="Granary" and frames["chosen"]["cities"][0][5]>1, "Project")
        check(frames["buy"]["gold"][0] == 280 and seen("buy","skin/leather.png") > seen("chosen","skin/leather.png"), "Confirmation")
        # Version 2 reports the delivery turn and remaining production
        # separately. The published gallery predates that distinction.
        project = frames["decision"]["cities"][0]
        if frames["decision"].get("routeVersion") == 2:
            check(project[5] == 1 and project[8] == 0, "Granary due next turn")
        else:
            check(project[5] == 0, "Granary funded")
        check(frames["decision"]["gold"][0]==120 and project[4]=="Granary", "Purchase")
        check(frames["after-buy"]["wide"] and frames["after-buy"]["depth"] == 1, "City did not close")
    elif case=="temple":
        check(phase("ruins","confirmLairEncounter") and phase("temple","doCombat"), "Fallen Temple")
        check(seen("info","skin/leather.png") > seen("combat-ready","skin/leather.png"), "Battlefield effects")
        check(seen("rider-card","combat/hdart/knight-00.png") and seen("rider-card","skin/orders.png")>=35, "Death Knights")
        check(seen("traits","skin/deed1.png")>=4, "Immunities page")
        check(seen("close-card","skin/orders.png") < 5 and seen("combat-cast","skin/codex.png"),"Inspection did not close")
        check(frames["combat-cast"]["mana"][0] - frames["active-info"]["mana"][0]==20, "Spell payment")
        check(seen("active-info","skin/charms.png")>=2 and seen("active-info","skin/leather.png")>2,"True Light")
        check(any(f["depth"]==3 for f in frames.values()), "No post-battle report")
        if "the-dead-rise" in frames:
            check(phase("the-dead-rise","raisedCompany") and frames["the-dead-rise"]["layer"]==1, "Undead notice")
        world = frames["loss-return"]
        check(world["depth"]==1 and world["wide"] and world["layer"]==0, "Battle did not close")
    elif case=="victory":
        check(frames["ready"]["casting"][0]=="Spell of Mastery" and frames["ready"]["turn"]==1354, "Winning turn")
        check(phase("ritual","doSpellOfMasteryVictory") and phase("ritual","LabVortexScreen"), "Campaign victory")
        check(len(frames["ritual"]["cities"])==4 and frames["ritual"]["turn"]==1355, "Wrong campaign")
        check(any(phase(k,"mastery.EndScreen") for k in frames), "Victory screen")
        if frames["ready"].get("routeVersion") == 2:
            check(frames["hall"].get("endPage") == "hall" and phase("hall", "game.endCampaign"), "Hall of Fame")
            check(any(f.get("endPage") == "score" for f in frames.values()), "Campaign score")
        check(frames["menu"].get("menu") and phase("menu","main.runMainMenu") and seen("menu","skin/spire.png"), "Postgame menu")


def verify(out, write=False, keep_png=False):
    from evidence import screenshots
    with screenshots.png_reader(any(out.glob("*/captures/*.jxl"))) as read_png:
        verify_cases(out, write, keep_png, read_png)


def verify_cases(out, write, keep_png, read_png):
    from evidence import check, read, screenshots
    from register import tsv
    from verify import checked_png, png
    totals = {}
    log = [["case","step","turn","cumulative_ticks","input","x","y","ticks","phase","draws","updates",
            "legacy","capture","png_sha256","command_sha256","reply_sha256"]]
    for case in cases:
        d=out/case
        _, row = origin(case)
        check(json.loads((d/"origin.json").read_bytes()) == row, f"Checkpoint {case}")
        check("Renderer: Metal (darwin/arm64)" in (d/"game.log").read_text(), f"Renderer {case}")
        inputs = sorted((d/"in").glob("*.json"))
        replies = sorted((d/"out").glob("*.json"))
        check(len(inputs)==len(replies)>0 and not list(d.rglob("*.magic-save")), f"Driver files {case}")
        ticks, count, updates, frames, art = 0, 0, 0, {}, set()
        previous = {}
        for i,(a,b) in enumerate(zip(inputs,replies)):
            cmd = json.loads(a.read_bytes())
            r = json.loads(b.read_bytes())
            label = f"{case}/{i}"
            shot = cmd["Shot"]
            check(a.name==b.name==f"{i:06}.json" and r["step"]==i and cmd==r["action"], label)
            ticks += cmd["Ticks"]
            check(r["ticks"]==ticks==r["rendered"] and not r["legacy"] and not r["ended"] and not cmd["Save"], label)
            check(i or r["turn"]+1 == int(row["turn"]), label)
            if write or previous.get("routeVersion") == 2:
                check(r.get("routeVersion") == 2, "Missing route observations")
            if case=="victory":
                expected = advance_result(previous)
                if i == 1:
                    check(cmd == dict(X=2302,Y=1312,Button="left",Ticks=64,Shot="handover",Save=""), "End Turn")
                elif expected:
                    check(cmd == expected, "Wrong result button")
                else:
                    check(not cmd["Button"], "Unexpected input during the ritual")
            if case == "temple" and shot == "rider-card" and r.get("routeVersion") == 2:
                check(cmd["Button"] == "right" and [cmd["X"], cmd["Y"]] == previous.get("rider"), "Inspect visible tile")
            previous = r
            hits=sum(r["textures"].values())
            prepared=sum(r["updates"].values())
            count+=hits
            updates+=prepared
            art.update(r["textures"])
            art.update(r["updates"])
            for path,n in r["lastDraw"].items():
                check(0 < n <= r["textures"][path], f"Impossible last draw at {label}")
            capture, stamp = "", ""
            if shot:
                check(shot not in frames and Path(shot).name == shot, label)
                frames[shot]=r
                path = screenshots.resolve(d/"captures"/(shot+".png"))
                capture = path.relative_to(out).as_posix()
                stamp = checked_png(path, 2560, 1440, read_png)[1]
            log.append([case,i,r["turn"]+1,ticks,cmd["Button"] or "wait",cmd["X"],cmd["Y"],cmd["Ticks"],
                        " > ".join(r["trace"] or ["Map"]),hits,prepared,0,capture,stamp,digest(a),digest(b)])
        check(set(frames)=={p.stem for p in screenshots.images(d/"captures")},case)
        # Previously published galleries predate route confirmation. Require
        # the new checkpoints on every new run and verify them on reinspection.
        if case in ("opening", "temple") and (write or any(k.endswith("-preview") for k in frames)):
            check_orders(case,frames)
        milestones(case,frames)
        previews = d/"previews"
        if write:
            previews.mkdir()
            # File URLs can load every image at once. Keep the contact sheet
            # light and leave each full Metal capture untouched.
            subprocess.run(["/usr/bin/sips", "--resampleWidth", "1024",
                            *sorted((d/"captures").glob("*.png")), "--out", previews],
                           stdout=subprocess.DEVNULL, check=True)
        paths = sorted(previews.glob("*.png"))
        check(set(frames)=={p.stem for p in paths}, f"Preview names in {case}")
        stamps = {}
        for path in paths:
            stamps[path.name] = digest(path)
            png((path, stamps[path.name], 1024, 576))
        scan = d/"pixels.tsv"
        if write:
            with scan.open("x") as fp:
                subprocess.run(["go","run","-mod=readonly","./macos/playtest/pixelcheck","-multi","-dir",d/"captures"], cwd=root,stdout=fp,check=True)
        rows=read(scan)
        check(len(rows)==len(frames) and {r["capture"] for r in rows}==set(frames), f"Scanner {case}")
        peaks={str(q):max(int(row["corners"+(str(q) if q!=7 else "")]) for row in rows) for q in (3,5,7,10)}
        check(max(peaks.values())<7,f"Review pixel clusters in {case}: {peaks}")
        totals[case]=dict(source=row["ref"],save_sha256=row["sha256"],turn=int(row["turn"]),commands=len(inputs),
                          ticks=ticks,captures=len(frames),legacy=0,draws=count,updates=updates,
                          labels=len(art),peaks=peaks,scan_sha256=digest(scan),
                          log_sha256=digest(d/"game.log"),previews=stamps)
        print(case, len(inputs),"commands,",ticks,"ticks,",len(frames),"captures, 0 legacy submissions, maxima",peaks)
    if write:
        screenshots.archive_new(((p, None) for p in out.glob("*/captures/*.png")), keep_png)
        column = log[0].index("capture")
        for row in log[1:]:
            if row[column]:
                row[column] = screenshots.resolve(out/row[column]).relative_to(out).as_posix()
    from route_page import page
    for name,s in (("steps.tsv",tsv(log)),("results.json",json.dumps(totals,indent=2)+"\n"),
                   ("index.html",page(log,totals))):
        if write:
            with (out/name).open("x") as fp:
                fp.write(s)
        check((out/name).read_text()==s, f"Report differs in {name}")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument("--out",type=Path,help="new directory to create for replays and validation")
    mode.add_argument("--verify",type=Path,help="verify earlier evidence with the original checkpoint directory present")
    parser.add_argument("--keep-png",action="store_true",help="skip compression of new screenshots")
    args = parser.parse_args()
    if args.verify:
        verify(args.verify.resolve(strict=True))
        return
    out=args.out.resolve()
    out.mkdir(parents=True)
    for case in cases:
        origin(case)
    subprocess.run([sys.executable,here/"render.py","--journey"],cwd=root,check=True)
    for case in cases:
        run(case,out)
    verify(out,write=True,keep_png=args.keep_png)


if __name__=="__main__":
    main()
