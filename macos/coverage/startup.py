"""Exercise the HD launch path with synthetic input in a private Metal process.

The QA overlay changes the input source and records completed draws. It never
selects a screen, constructs a wizard, changes a campaign, or writes to user saves.
"""
import argparse
from contextlib import contextmanager
import csv
from html import escape
import json
import re
import os
from pathlib import Path
import shutil
import subprocess
import sys
import time
import tempfile

from journey import data, here, root, saves, digest
sys.path.insert(0, str(root/"macos"))
from opening import picture


binary = root/".build/coverage/build-startup/coverage"


def inputs(game, build, inject, replace):
    """Add key and committed text input to the mouse-only campaign recorder."""
    inject(game/"inputmanager/input.go", [
        ("x, y := 0.0, 0.0", 'x, y := 0.0, 0.0\n    if StartupInput=="wheel-down" {y=-1}'),
        ("theInputManager.Counter++", "theInputManager.Counter++\n    StartupInput=button"),
        # A native mouse-up has its own position. A sampled cursor can still
        # be at the press point or have moved away by the next game update.
        ("    CoveragePointer(x,y,button)", """    theInputManager.hasRelease=false
    if button=="up-moved" || button=="up-drag" {
        theInputManager.hasRelease=true
        theInputManager.releaseX,theInputManager.releaseY=x,y
        x,y=theInputManager.mouseX,theInputManager.mouseY
        if button=="up-moved" { x,y=0,0 }
        button="up"
    }
    CoveragePointer(x,y,button)"""),
    ], """
var StartupInput string
func StartupKey(key ebiten.Key) bool {
    return StartupInput=="key="+key.String() || inpututil.IsKeyJustPressed(key)
}
""")
    inject(game/"main.go", [
        ('    "github.com/hajimehoshi/ebiten/v2/inpututil"\n', ''),
        ("inpututil.IsKeyJustPressed(", "inputmanager.StartupKey(", 4),
        ("    game.Drawer = intro.Draw", '    test.stage="cinematic"\n    game.Drawer = intro.Draw'),
        ("        game.Drawer = newGame.Draw", """        test.stage="options"
        game.Drawer = func(screen *ebiten.Image) {
            startupSettings=newGame.Settings
            startupDropdown=newGame.UI.GetHighestLayerValue()>0
            newGame.Draw(screen)
        }"""),
        ("        game.Drawer = newWizard.Draw", """        game.Drawer = func(screen *ebiten.Image) {
            test.stage=newWizard.State.String()
            startupWizard = wizardDetails(newWizard.CustomWizard)
            startupWizard["preview"] = newWizard.CurrentWizard
            startupWizard["nameSelected"] = newWizard.UI != nil && newWizard.UI.NameSelected()
            startupWizard["modal"] = newWizard.UI != nil && newWizard.UI.GetHighestLayerValue()>0
            newWizard.Draw(screen)
        }"""),
    ])
    inject(game/"mainview/view.go", [
        ("    ui.AddGroup(gameScreen)", """    ui.AddGroup(gameScreen)
    StartupLoading = true
    defer func() {StartupLoading=false}()""")
    ], "\nvar StartupLoading bool\n")
    # Exercise both music and speech players without changing system sound
    # settings or playing audible sound during repeated checks.
    inject(game/"music/music.go", [
        ("    player.Play()\n\n    // Position", """    player.SetVolume(0)
    player.Play()
    log.Printf("Music player started")

    // Position""")
    ])
    inject(game/"intro/cinema.go", [
        ("intro.score.Play()", "intro.score.SetVolume(0)\n\t\t\tintro.score.Play()")
    ])
    inject(game/"intro/intro.go", [
        ("player.Play()", """player.SetVolume(0)
                player.Play()
                log.Printf("Opening cue %d",id)""")
    ])
    inject(game/"ui/ui.go", [
        ("keys := inpututil.AppendJustPressedKeys(nil)", """keys := inpututil.AppendJustPressedKeys(nil)
        for _, key:=range []ebiten.Key{ebiten.KeyEscape,ebiten.KeyTab,ebiten.KeyArrowDown,ebiten.KeyArrowUp,ebiten.KeyHome,ebiten.KeyEnd,ebiten.KeySpace,ebiten.KeyDelete,ebiten.KeyPageDown,ebiten.KeyEnter,ebiten.KeyF10} {
            if inputmanager.StartupInput=="key="+key.String() { keys=append(keys,key) }
        }"""),
        ("handled, err = ui.textField.HandleInputWithBounds(rect)", """handled, err = ui.textField.HandleInputWithBounds(rect)
                if value:=inputmanager.StartupInput; strings.HasPrefix(value,"paste=") || value=="select-all" {
                    if ui.focusedElement.nameEntry == nil { panic("Name field not focused") }
                    ui.focusedElement.nameEntry <- nameEdit{all:value=="select-all", text:strings.TrimPrefix(value,"paste=")}
                }"""),
        ("inpututil.IsKeyJustPressed(ebiten.KeyBackspace)", "inputmanager.StartupKey(ebiten.KeyBackspace)"),
        ("inpututil.IsKeyJustPressed(ebiten.KeyEnter)", "inputmanager.StartupKey(ebiten.KeyEnter)"),
    ])
    # Use the native editor's command queue. This never changes the system pasteboard.
    # The report reads the wizard from the actual human player after setup.
    inject(game/"journey.go", [
        # Press and release are edges. A drag keeps the button down for every
        # tick between them, so the UI can distinguish it from a lost release.
        ("if test.remaining == a.Ticks {", 'if test.remaining == a.Ticks || a.Button == "hold" {'),
        ('"github.com/kazzmir/master-of-magic/game/magic/scale"',
         '"github.com/kazzmir/master-of-magic/game/magic/scale"\n    "github.com/kazzmir/master-of-magic/game/magic/setup"\n    "github.com/kazzmir/master-of-magic/game/magic/mainview"'),
        ('info["turn"] = test.lastTurn', '''info["turn"] = test.lastTurn
    if game.campaign == nil {
        info["stage"] = test.stage
        if mainview.StartupLoading { info["stage"]="load" }
        if test.stage=="options" {info["settings"]=startupSettings; info["dropdown"]=startupDropdown}
        if test.stage!="options" && test.stage!="main.runMainMenu" {info["wizard"]=startupWizard}
    } else {
        g:=game.campaign
        info["stage"]="campaign"
        info["settings"]=g.Model.Settings
        info["sample"]=g.Sample
        if p:=g.Model.GetHumanPlayer(); p!=nil {
            info["wizard"]=wizardDetails(p.Wizard)
            if g.Model.TurnNumber == 0 && !g.Sample {
                info["fame"]=p.GetFame()
                info["castingPower"]=p.CastingSkillPower
                info["remainingSkill"]=p.RemainingCastingSkill
                info["battleSkill"]=p.ComputeCombatCastingSkill()
                var troops []any
                for _,stack:=range p.Stacks {
                    for _,unit:=range stack.Units() {
                        troops=append(troops,[]any{unit.GetExperience(),unit.GetExperienceLevel().Name(),unit.GetWeaponBonus().String()})
                    }
                }
                info["troops"]=troops
            }
            var pool []string
            for _,sp:=range p.ResearchPoolSpells.Spells { pool=append(pool,sp.Name) }
            info["researchPool"]=pool
        }
    }
    info["cursor"]=ebiten.CursorMode()==ebiten.CursorModeVisible''')
    ], """
var startupWizard map[string]any
var startupSettings setup.NewGameSettings
var startupDropdown bool
func wizardDetails(w setup.WizardCustom) map[string]any {
    books:=map[string]int{}
    for _,b:=range w.Books { if b.Count>0 { books[b.Magic.String()]=b.Count } }
    var choices,research []string
    for _,s:=range w.StartingResearch.Spells {research=append(research,s.Name)}
    for _,s:=range w.StartingSpells.Spells {choices=append(choices,s.Name)}
    return map[string]any{"name":w.Name,"base":int(w.Base),"banner":w.Banner.String(),
        "race":w.Race.String(),"books":books,"abilities":setup.JoinAbilities(w.Retorts),"choices":choices,"research":research}
}
""")


@contextmanager
def session(path, *args, slot=None, recovery=None, folder=data, shared_home=None):
    """Never touch Application Support. Only copies of archived saves are visible."""
    path = path.resolve()
    path.mkdir(parents=True)
    for sub in ("in", "out", "captures", "home"):
        (path/sub).mkdir(mode=0o700)
    slots = (slot if isinstance(slot, tuple) else (slot,)) if slot else ()
    for i, file in enumerate(slots,1):
        shutil.copyfile(file, path/f"file{i}.magic-save")
    if recovery:
        shutil.copyfile(recovery, path/"autosave.magic-save")
    env = dict(os.environ, HOME=str(shared_home or path/"home"), TMPDIR=str(path/"home"), MOM_PLAYTEST_TITLE="1")
    serial = 0

    def send(stage="", x=0, y=0, button="", ticks=10, shot=""):
        nonlocal serial
        action = dict(X=160+x*7+3, Y=20+y*7+3, Button=button, Ticks=ticks, Shot=shot, Save="")
        name = f"{serial:06}.json"
        tmp = path/"input.tmp"
        tmp.write_text(json.dumps(action))
        tmp.rename(path/"in"/name)
        end = time.monotonic() + max(90, ticks/4)
        reply = path/"out"/name
        while not reply.is_file():
            if proc.poll() is not None:
                raise ChildProcessError((serial,(path/"game.log").read_text()[-2000:]))
            if time.monotonic() > end:
                raise TimeoutError((path.name,serial))
            time.sleep(.012)
        r = json.loads(reply.read_bytes())
        current = "exit" if r["ended"] else r["stage"]
        print(path.name,serial,shot or button,current, (r["trace"] or [""])[0], r["legacy"], flush=True)
        if r["step"] != serial or r["action"] != action or (not r["ended"] and r["rendered"] != r["ticks"]):
            raise ValueError(f"Incomplete input or skipped draw in {reply}")
        if stage and current != stage:
            raise ValueError(f"Expected {stage}, got {current} after {action}. See {reply}")
        if not r["ended"] and current != "cinematic" and not r["cursor"]:
            raise ValueError(f"Cursor not restored after intro at {reply}")
        if r["legacy"]:
            raise ValueError(f"Legacy art in {reply}: {r['legacy']}")
        serial += 1
        return r

    with (path/"game.log").open("w") as log, subprocess.Popen(
            [binary, "-music=false", "-data", folder, *args],
            cwd=path, env=env, stdout=log, stderr=subprocess.STDOUT) as proc:
        try:
            yield send
        finally:
            if proc.poll() is None:
                proc.terminate()
                proc.wait(timeout=10)
    for i,file in enumerate(slots,1):
        if digest(path/f"file{i}.magic-save") != digest(file):
            raise ValueError("Menu changed a save")
    if any(x in (path/"game.log").read_text() for x in ("panic:", "fatal error:", "Error: unable to load game")):
        raise RuntimeError(path/"game.log")



MENU = "main.runMainMenu"
EARLY = saves/"quest/T001.magic-save"
LATE = saves/"lastlight/VigilHD.magic-save"


def check(value, why):
    if not value:
        raise ValueError(why)


def opening(out):
    with session(out/"opening", "-music=true") as s:
        first = s("cinematic", ticks=3)
        check(not first["cursor"], "Cursor visible over movie")
        deadline = time.monotonic() + 100
        while time.monotonic() < deadline:
            status = s(ticks=32)
            if status["stage"] == MENU:
                break
            check(status["stage"] == "cinematic", "Entered campaign without selecting it")
        else:
            raise TimeoutError("Cinematic did not end")
        s(MENU, ticks=20, shot="main-menu")
        s("exit", 52, 181, "left", 15)
    log = (out/"opening/game.log").read_text()
    opening_log(log, require_cinema=(data/"Opening.mp4").is_file())


def opening_log(log, require_cinema=False):
    # Keep earlier galleries verifiable. A new package must actually play
    # its picture and premix, with no duplicate live dialogue players.
    cues = list(map(int, re.findall(r"Opening cue (\d+)", log)))
    if require_cinema or "Cinematic picture:" in log or "Cinematic soundtrack:" in log:
        check("Cinematic soundtrack: mixed score and 9 cues" in log and not cues and
              log.count("Music player started")==1, log[-1250:])
        if require_cinema or "Cinematic picture:" in log:
            decoded = re.search(r"Cinematic pictures decoded: (\d+)", log)
            valid = {picture.TOTAL} if require_cinema else {1650, picture.TOTAL}
            check(decoded and int(decoded[1]) in valid, log[-1250:])
    else:
        check(cues == [115, 4, 116, 1, 27, 27, 118, 27, 3], f"Unexpected audio cues {cues}")
        check(log.count("Music player started")==2, log[-1000:])
    check("Finished opening cinematic: 330 frames (330 HD)" in log, log[-1000:])


def skip(s, button):
    s("cinematic", ticks=4)
    # A click exactly on the future New Game button must only skip the film.
    s(MENU, 57, 131, button, 15)


def start(s, name):
    s("options",57,131,"left",6,"options")
    s("options",248,46,"left",4)
    chosen=s("options",248,93,"left",4,"average")
    check(chosen["settings"]["Difficulty"]==2,"Custom requires Easy or higher")
    s("select wizard",266,177,"left",6,"wizards")
    s("custom picture",167,185,"left",6,"portraits")
    s("custom name",265,78,"left",6,"default-name")
    s("custom name",0,0,"paste="+name,6,"typed-name")
    s("custom books",216,146,"left",6,"books")


def check_opening_wizard(turn):
    """Check the launched campaign, independently of setup tooltips and previews."""
    wizard = turn["wizard"]
    retorts = wizard["abilities"]
    ranks = wizard["books"].values()
    books = sum(ranks)
    base = 2 * books
    skill = base + (10 if "Archmage" in retorts else 0)
    power = base * (base-1) + 1 if books else 0
    check(turn["castingPower"] == power, "Wrong initial skill investment")
    check(turn["remainingSkill"] == turn["skill"] == turn["battleSkill"] == skill,
          f"Wrong opening skill for {books} books with {retorts}")
    check(turn["mastery"] == (57000 if 11 in ranks else 60000), "Initial Mastery research price")
    check(turn["fame"] == (10 if "Famous" in retorts else 0), "Opening Fame")
    rank = "Regular" if "Warlord" in retorts else "Recruit"
    weapon = "magic" if "Alchemy" in retorts else "none"
    check(turn["troops"] == [[0, rank, weapon]] * 2, f"Opening company {turn['troops']}")
    chosen = wizard["choices"] or []
    expected = sum(13 if n == 11 else n - 1 for n in ranks)
    check(len(set(chosen)) == len(chosen) == expected, "Wrong number of starting realm spells")
    known = {"Magic Spirit", "Spell of Return"} | set(chosen)
    if "Artificer" in retorts:
        known.update(("Enchant Item", "Create Artifact"))
    check(set(turn["known"]) == known and len(known) == len(turn["known"]), "Starting spells")
    research = set(wizard["research"] or [])
    check(not known.intersection(research), "Free research spell")
    # Starting realm totals include chosen spells. The Arcane pool is separate.
    totals = (0, 4, 8, 12, 16, 20, 24, 29, 33, 36, 40, 40)
    pool = set(turn["researchPool"])
    check(len(pool) == len(turn["researchPool"]) == 14 + sum(totals[n] for n in ranks),
          f"Wrong library for {wizard['books']}")
    check((known | research) <= pool, "Spell missing from the starting library")


def finish(s, x, y, city=""):
    first=s("campaign",x,y,"left",24,"new-capital")
    check(not first["sample"] and "game.doInput" in (first["trace"] or []), "Missing capital prompt")
    if city:
        editing=s("campaign",105,50,"left",6,"edit-city")
        check("game.doInput" in (editing["trace"] or []), "Click on city entry confirmed the name")
        s("campaign",0,0,"select-all",4,"select-city")
        s("campaign",0,0,"paste="+city+"\n",5,"city-name")
    turn=s("campaign",0,0,"key=Enter",26,"turn-one")
    check(turn["turn"]==0 and turn["wide"] and not turn["trace"] and not turn["sample"], "Not at the start of a campaign")
    check(turn["cities"] and (not city or turn["cities"][0][0]==city), "Capital name did not persist")
    check_opening_wizard(turn)
    return turn


def select_options(s, indexes):
    for (field, y, top, height), index in zip((
        ("difficulty",46,58,14), ("opponents",75,87,14),
        ("land-size",104,116,14), ("magic",133,86,12),
    ), indexes, strict=True):
        old = s("options",293,y,"left",4)
        check(old["dropdown"], f"Missing {field} list")
        row = top+index*height+height//2
        preview=s("options",248,row,"",4,field)
        check(preview["dropdown"] and preview["settings"]==old["settings"],f"Hover changed {field}")
        updated=s("options",248,row,"left",4,"world" if field=="magic" else "")
        check(not updated["dropdown"],f"{field} did not close")
    expected=dict(Difficulty=indexes[0],Opponents=indexes[1]+1,LandSize=indexes[2],Magic=indexes[3],DisableRaiders=False)
    check(updated["settings"]==expected,updated["settings"])
    return expected


def preferences(out):
    private=out/"options"/"home"
    path=private/"Library/Application Support/Master of Magic HD/NewGame.json"
    with session(out/"options") as s:
        skip(s,"key=Space")
        initial=s("options",57,131,"left",6,"first")["settings"]
        check(initial==dict(Difficulty=0,Opponents=3,LandSize=1,Magic=1,DisableRaiders=False),initial)
        opened=s("options",258,46,"left",4,"open")
        check(opened["dropdown"] and opened["settings"]==initial,"Opening toggled a value")
        # Choose nothing by clicking outside. The same event must not press OK.
        outside=s("options",267,176,"left",5,"outside")
        check(not outside["dropdown"] and outside["settings"]==initial,"Click fell through")
        s("options",0,0,"key=Tab",4,"tab")
        end=s("options",0,0,"key=End",4,"highlight-impossible")
        check(end["dropdown"] and end["settings"]==initial,"End committed a choice")
        escaped=s("options",0,0,"key=Escape",5,"escape")
        check(not escaped["dropdown"] and escaped["settings"]==initial,"Escape committed a choice")
        s("options",0,0,"key=End",4)
        keyboard=s("options",0,0,"key=Enter",4,"choose-impossible")
        check(not keyboard["dropdown"] and keyboard["settings"]["Difficulty"]==5,keyboard["settings"])
        # A drag from a field should commit just one choice on release,
        # even when the index was different before the list opened.
        held=s("options",248,46,"left",1)
        aimed=s("options",248,93,"hold",4,"drag-average")
        check(held["dropdown"] and aimed["dropdown"] and aimed["settings"]==keyboard["settings"],"Early dropdown commit")
        released=s("options",248,93,"up",4,"drop-average")
        check(not released["dropdown"] and released["settings"]=={**initial,"Difficulty":2},released)
        s("options",282,133,"left",4)
        switched=s("options",282,46,"left",4,"switch-list")
        check(switched["dropdown"] and switched["settings"]==released["settings"],"Switching fields changed settings")
        closed=s("options",249,65,"right",4)
        check(not closed["dropdown"] and closed["settings"]==released["settings"],"Right click changed settings")
        expected=select_options(s,(3,1,0,2))
        check(not path.exists(),"Unconfirmed settings were stored")
        s("select wizard",262,179,"left",7,"confirmed")
        saved=path.read_bytes()
        check(json.loads(saved)==dict(difficulty="Hard",opponents="Two",landSize="Small",magic="Powerful"),saved)
    with session(out/"remember",shared_home=private) as s:
        skip(s,"left")
        restored=s("options",57,131,"left",6,"restored")
        check(restored["settings"]==expected and not restored["dropdown"],"Preferences lost on relaunch")
        select_options(s,(0,3,2,0))
        s(MENU,172,176,"left",9,"cancel")
        check(path.read_bytes()==saved,"Cancel modified preferences")
        again=s("options",57,131,"left",6,"unchanged")
        check(again["settings"]==expected,"Unexpected cancelled edit")
        s("select wizard",265,177,"left",6,"proceed")
        s("options",56,185,"left",7,"back")
        s(MENU,0,0,"key=Escape",7,"return")
        check(path.read_bytes()==saved,"Back changed preferences")


def shelves(out):
    with session(out/"shelves") as s:
        skip(s,"key=Escape")
        start(s,"Thalia")
        def step(x,y,button,shot,books,ability="",ticks=5):
            info=s("custom books",x,y,button,ticks,shot)
            w=info["wizard"]
            check(w["books"]==books and w["abilities"]==ability,(shot,w))
            return info
        step(0,0,"","empty",{})
        step(215,75,"","runemaster-hint",{},ticks=45)
        step(215,75,"right","runemaster-help",{},ticks=16)
        step(160,107,"left","close-runemaster",{},ticks=16)
        step(226,103,"","preview",{})
        step(198,103,"left","press",{},ticks=1)
        step(233,103,"hold","drag",{})
        six={"Life":6}
        step(233,103,"up","release",six)
        step(269,151,"","capped",six)
        step(218,151,"left","mixed",dict(Life=6,Nature=4))
        step(260,41,"left","nature-mastery",dict(Life=6,Nature=4),"Nature Mastery")
        step(218,151,"right","nature-bonus",dict(Life=6,Nature=4),"Nature Mastery",16)
        step(160,107,"left","close-nature",dict(Life=6,Nature=4),"Nature Mastery",16)
        # Pass through an ineligible count while dragging. Only the release
        # may invalidate a selected ability. Releasing outside cancels.
        step(195,151,"left","reduction",dict(Life=6,Nature=4),"Nature Mastery",1)
        step(195,119,"up","cancel-drag",dict(Life=6,Nature=4),"Nature Mastery")
        step(218,151,"left","same",dict(Life=6,Nature=4),"Nature Mastery")
        step(211,151,"left","lost-mastery",dict(Life=6,Nature=3),ticks=16)
        step(165,106,"left","notice-closed",dict(Life=6,Nature=3),ticks=17)
        step(191,151,"left","clear-nature",six)
        step(212,103,"left","fewer",{"Life":3})
        step(191,103,"left","clear-all",{})
        step(261,119,"left","ten",{"Death":10})
        step(261,119,"right","ten-library",{"Death":10},ticks=16)
        step(160,107,"left","close-ten",{"Death":10},ticks=16)
        step(269,119,"left","eleven",{"Death":11})
        step(269,119,"right","eleven-library",{"Death":11},ticks=16)
        step(160,107,"left","close-eleven",{"Death":11},ticks=16)
        step(191,119,"left","clear-death",{})
        step(219,135,"right","chaos-help",{},ticks=16)
        step(160,107,"left","close-help",{},ticks=16)
        step(219,135,"left","chaos",{"Chaos":4})
        step(269,167,"left","fill-remaining",dict(Chaos=4,Sorcery=7))
        step(269,132,"left","no-picks",dict(Chaos=4,Sorcery=7),ticks=15)
        step(160,107,"left","dismiss",dict(Chaos=4,Sorcery=7),ticks=17)
        s("select spells",268,185,"left",6,"chaos-spells")
        s("select spells",275,184,"left",6,"sorcery-spells")
        w=s("select race",275,184,"left",7,"mixed-races")["wizard"]
        check(w["books"]=={"Chaos":4,"Sorcery":7} and len(w["choices"])==9 and len(w["research"])==36, w)
        s("select banner",165,116,"left",6,"mixed-banner")
        turn=finish(s,215,76)
        check(turn["mastery"]==60000 and turn["skill"]==22,"Eleven books split across realms")


def custom(out):
    with session(out/"custom") as s:
        skip(s,"left")
        s(MENU,0,0,"",15,"menu")
        s(MENU,57,131,"",4,"new-game")
        s(MENU,57,165,"",4,"quick-start")
        s("options",57,131,"left",7,"options")
        select_options(s, (1,3,2,2))
        s("select wizard",268,177,"left",7,"wizards")
        s("select wizard",167,185,"",4,"custom")
        s("custom picture",167,185,"left",6,"portraits")
        for i in range(14):
            w=s("custom picture",165+i//7*95,36+i%7*21,"",3,f"portrait-{i+1:02}")["wizard"]
            check(w["preview"]==i and not w["name"],f"Portrait {i} committed on hover")
        suggested = s("custom name",265,78,"left",6,"default-name")["wizard"]
        check(suggested["nameSelected"] and suggested["name"]=="Freya", "Default name should be ready for typing")
        suffix = s("custom name",205,88,"left",5,"edit-suffix")["wizard"]
        check(not suffix["nameSelected"] and suffix["name"]=="Freya","Click should allow appending to a name")
        selected = s("custom name",205,88,"left",5,"selected-name")["wizard"]
        check(selected["nameSelected"],"Double-click should select the name")
        s("custom name",0,0,"key=Backspace",5,"blank-name")
        s("custom name",216,146,"left",6)
        s("custom name",0,0,"paste=Elowen",6,"typed-name")
        s("custom books",216,146,"left",7,"books")
        s("custom books",218,150,"left",5,"nature-books")
        s("custom books",218,167,"left",5,"sorcery-books")
        s("custom books",143,42,"left",5,"warlord")
        s("custom books",143,65,"left",5,"archmage")
        nature=s("select spells",275,184,"left",7,"nature")["wizard"]["choices"]
        # Swap a real randomly selected spell through the two visible columns.
        school=["Earth to Mud","Resist Elements","Wall of Stone","Giant Strength","Web",
                "War Bears","Stone Skin","Water Walking","Sprites","Earth Lore"]
        check(len(nature)==3 and set(nature)<=set(school),nature)
        remove=nature[0]
        add=next(spell for spell in school if spell not in nature)
        for spell,shot in ((remove,"one-left"),(add,"changed-spell")):
            i=school.index(spell)
            changed=s("select spells",164+i//5*95,58+i%5*22,"left",5,shot)["wizard"]["choices"]
        check(set(changed)==(set(nature)-{remove})|{add}, "Manual spell was ignored")
        both=s("select spells",275,184,"left",7,"sorcery")["wizard"]["choices"]
        check(len(both)==6 and set(changed)<=set(both), "Expected three spells per school")
        s("select spells",56,185,"left",6,"spells-back")
        s("select spells",275,184,"left",6,"spells-next")
        s("select race",275,184,"left",7,"race")
        s("select banner",158,98,"left",7,"banner")
        turn=finish(s,215,141,"Wildmere")
        w=turn["wizard"]
        check(w["name"]=="Elowen" and w["base"]==9 and w["books"]=={"Nature":4,"Sorcery":4} and
              w["abilities"]=="Warlord and Archmage" and set(w["choices"])==set(both) and
              w["race"]=="High Elf" and w["banner"]=="purple" and turn["plane"]=="Arcanus", w)
        check(turn["settings"]==dict(Difficulty=1,Opponents=4,LandSize=2,Magic=2,DisableRaiders=False), turn["settings"])


def myrror(out):
    with session(out/"myrror") as s:
        skip(s,"key=Escape")
        s("options",57,131,"left",6)
        s("options",264,44,"left",5)
        s("options",264,79,"left",5,"updated-options")
        s("select wizard",263,175,"left",5)
        s("custom picture",167,186,"left",4)
        s("custom name",264,101,"left",6)
        s("custom name",0,0,"paste=Melisande",5)
        s("custom books",0,0,"key=Enter",5)
        s("custom books",215,43,"left",4)
        s("custom books",250,151,"left",6,"myrran")
        before=s("select spells",268,185,"left",6,"first-spells")["wizard"]
        for stage in ("custom books","custom name","custom picture","select wizard","options"):
            s(stage,56,184,"left",6,"back-"+stage.replace(" ","-"))
        s("select wizard",263,175,"left",6)
        s("custom picture",167,186,"left",5,"draft")
        revised = s("custom name",167,56,"left",6,"changed-portrait")["wizard"]
        check(not revised["nameSelected"] and revised["name"]=="Melisande","Retain the edited name when going back")
        s("custom books",214,145,"left",5,"kept-books")
        after=s("select spells",268,185,"left",6,"kept-spells")["wizard"]
        check(before["base"]==10 and after["base"]==1, (before,after))
        for w in (before,after):
            check(w["name"]=="Melisande" and w["books"]=={"Nature":8} and w["abilities"]=="Myrran",w)
        check(len(before["choices"])==7 and set(before["choices"])==set(after["choices"]), "Back lost spells")
        s("select race",265,184,"left",6,"myrror")
        s("select banner",253,82,"left",6,"draconian")
        turn=finish(s,205,44)
        w=turn["wizard"]
        check(turn["plane"]=="Myrror" and w["race"]=="Draconian" and w["banner"]=="green" and
              w["name"]=="Melisande" and set(w["choices"])==set(before["choices"]) and
              turn["settings"]["Difficulty"]==1, w)


def bookless(out):
    with session(out/"bookless") as s:
        skip(s,"key=Enter")
        start(s,"Rowan")
        for x, y in [(143,32), (143,43), (143,54), (143,76), (215,43), (215,65)]:
            s("custom books",x,y,"left",6)
        w=s("custom books",119,112,"",6,"six-retorts")["wizard"]
        check(not w["books"] and w["abilities"] ==
              "Alchemy, Warlord, Channeler, Artificer, Myrran and Famous",w)
        w=s("select race",268,185,"left",6,"skip-spells")["wizard"]
        check(not w["choices"] and not w["research"],w)
        s("select banner",253,82,"left",6,"draconian")
        turn=finish(s,205,44)
        check(turn["plane"]=="Myrror" and turn["wizard"]["race"]=="Draconian",turn["wizard"])
        check(len(set(turn["researchPool"]))==14 and len(turn["known"])==4,
              "No realm spells with zero books")


def advanced(out):
    with session(out/"advanced") as s:
        skip(s,"key=Enter")
        start(s,"Verdant")
        s("custom books",269,151,"left",5,"eleven-books")
        w=s("select spells",268,185,"left",6,"rare")["wizard"]
        check(w["books"]=={"Nature":11} and len(w["choices"])==13,w)
        s("select race",265,184,"left",6,"races")
        s("select banner",165,116,"left",6,"banners")
        s("select race",56,184,"left",6,"change-race")
        s("select banner",165,48,"left",6,"changed-race")
        turn=finish(s,210,173)
        w=turn["wizard"]
        check(w["name"]=="Verdant" and w["race"]=="Barbarian" and w["banner"]=="yellow" and len(w["choices"])==13,w)


def ten_books(out):
    with session(out/"ten-books") as s:
        skip(s,"key=Space")
        start(s,"Aster")
        s("custom books",261,151,"left",5,"ten-books")
        s("custom books",143,65,"left",5,"archmage")
        w=s("select spells",268,185,"left",6,"nine-commons")["wizard"]
        check(w["books"]=={"Nature":10} and w["abilities"]=="Archmage" and len(w["choices"])==9,w)
        s("select race",265,184,"left",6,"saved")
        s("select banner",165,116,"left",6,"banner")
        turn=finish(s,215,76)
        check(set(turn["known"])==set(w["choices"])|{"Magic Spirit","Spell of Return"},turn["known"])
        check(len(set(turn["wizard"]["research"]))==31 and len(set(turn["researchPool"]))==54,
              "Ten starting books should unlock all 40 Nature spells and the 14 Arcane spells")


def preset(out):
    with session(out/"preset") as s:
        skip(s,"key=Space")
        s("options",57,131,"left",6,"options")
        s("select wizard",263,175,"left",7,"presets")
        s("select wizard",167,185,"left",5,"intro-no-custom")
        s("select wizard",261,185,"left",5,"intro-no-presets")
        s("custom name",165,35,"left",6,"merlin")
        s("select race",216,146,"left",6,"race")
        s("select banner",165,116,"left",6,"banner")
        turn=finish(s,215,76)
        w=turn["wizard"]
        check(w["name"]=="Merlin" and w["race"]=="High Men" and w["banner"]=="blue" and
              w["books"]=={"Nature":5,"Life":5} and w["abilities"]=="Sage Master",w)



def wizard_presets(out):
    """Replay the earlier wizards through separate processes and private homes."""
    def original(case):
        home=out/case/"home"
        directory=home/"Library/Application Support/Master of Magic HD/WizardPresets"
        files=list(directory.glob("*.json"))
        check(len(files)==1,"Expected one automatically saved wizard")
        turn=json.loads(sorted((out/case/"out").glob("*.json"))[-1].read_bytes())
        record=json.loads(files[0].read_bytes())
        check(set(record["starting-spells"] or [])==set(turn["wizard"]["choices"] or []),record)
        check(set(record["research-spells"] or [])==set(turn["wizard"]["research"] or []),record)
        check(set(turn["known"]).isdisjoint(record["research-spells"] or []),"Granted research spells")
        return home,directory,turn

    def open_list(s):
        skip(s,"key=Space")
        s("options",57,131,"left",5)
        s("select wizard",265,178,"left",6,"picker")
        s("select preset",262,184,"left",6,"saved")

    def compare(s,source,old_draw=None):
        race=s("select race",263,185,"left",6,"use-preset")["wizard"]
        for k in ("name","base","books","abilities","choices"):
            check(race[k]==source["wizard"][k],f"Preset lost {k}")
        if old_draw is None:
            check(race["research"]==source["wizard"]["research"],"Preset lost research")
        else:
            check(race["research"][:len(old_draw)]==old_draw,"Changed the old draw")
            check(sorted(race["research"])==sorted(source["wizard"]["research"]),"Incomplete repair")
        s("select preset",57,185,"left",6,"returned")
        s("select race",0,0,"key=Enter",6)
        s("select banner",166,48,"left",6,"fresh-banner")
        turn=finish(s,215,76)
        check(turn["wizard"]["race"]=="Barbarian" and turn["wizard"]["banner"]=="blue",turn["wizard"])
        for k in ("known","researchPool"):
            check(sorted(turn[k])==sorted(source[k]),f"Preset changed {k}")
        check(turn["settings"]==source["settings"],"Wizard reuse changed Game Options")

    empty_home,_,empty=original("bookless")
    with session(out/"reuse-bookless",shared_home=empty_home) as s:
        open_list(s)
        s("select preset",54,15,"left",5,"spell-list")
        s("select preset",90,15,"left",5,"research-list")
        compare(s,empty)

    home,directory,original_turn=original("custom")
    snapshots=lambda:{p.name:digest(p) for p in directory.glob("*.json")}
    one=snapshots()
    with session(out/"reuse-wizard",shared_home=home) as s:
        open_list(s)
        s("select preset",54,15,"left",5,"starting")
        s("select preset",90,15,"left",5,"research")
        s("select preset",57,106,"wheel-down",5,"wheel")
        s("select preset",107,74,"left",1)
        s("select preset",106,168,"hold",4,"drag")
        s("select preset",106,168,"up",5,"research-end")
        compare(s,original_turn)
        check(snapshots()==one,"Reusing created a duplicate or changed an entry")

    with session(out/"copy-wizard",shared_home=home) as s:
        open_list(s)
        w=s("custom name",166,184,"left",6,"edit")["wizard"]
        check(w["name"]=="Elowen" and len(w["choices"])==6,w)
        s("custom books",215,145,"left",6,"prefilled")
        w=s("select spells",275,184,"left",6,"original-picks")["wizard"]
        school=["Earth to Mud","Resist Elements","Wall of Stone","Giant Strength","Web",
                "War Bears","Stone Skin","Water Walking","Sprites","Earth Lore"]
        drop=next(x for x in school if x in w["choices"])
        new=next(x for x in school if x not in w["choices"])
        for spell in (drop,new):
            i=school.index(spell)
            s("select spells",164+i//5*95,58+i%5*22,"left",5)
        variant=s("select spells",274,185,"left",5,"variant")["wizard"]["choices"]
        check(set(variant)==(set(original_turn["wizard"]["choices"])-{drop})|{new},"Copy lost previous picks")
        check(snapshots()==one,"Incomplete wizard auto-saved")
        s("select race",275,184,"left",6,"saved-at-race")
        two=snapshots()
        check(len(two)==2 and one.items()<=two.items(),"Changed the original")
        # This wizard is already reusable even though no campaign was started.
        for stage in ("select spells","custom books","custom name","custom picture","select preset"):
            s(stage,55,184,"left",6)
        s("select preset",0,0,"",5,"both")
        s("select preset",54,15,"left",5,"variant-picks")
        s("select preset",254,38,"left",5,"older")
        s("select preset",54,15,"left",5,"older-picks")
        w=s("select race",260,186,"left",6,"original")["wizard"]
        check(w["choices"]==original_turn["wizard"]["choices"],"Wrong same-name preset")
        check(snapshots()==two,"Changing selection rewrote a preset")

    with session(out/"delete-wizard",shared_home=home) as s:
        open_list(s)
        confirm=s("select preset",0,0,"key=Delete",13,"confirm")
        check(confirm["wizard"]["modal"],"Delete key did not open the dialog")
        # Escape now uses the common seven-tick fade. Pressing Delete during
        # that fade is correctly absorbed by the closing modal.
        escaped=s("select preset",0,0,"key=Escape",13,"escape")
        check(not escaped["wizard"]["modal"] and snapshots()==two,"Escape must keep both wizards")
        reopened=s("select preset",81,184,"left",13,"confirm-again")
        check(reopened["wizard"]["modal"],"Delete button did not reopen the dialog")
        s("select preset",202,119,"left",1)
        drag=s("select preset",202,151,"up-drag",14,"drag-out")
        check(drag["wizard"]["modal"] and snapshots()==two,"Dragging off Delete changed the list or closed the dialog")
        s("select preset",116,119,"left",1)
        cancel=s("select preset",116,119,"up-moved",14,"cancelled")
        check(not cancel["wizard"]["modal"] and snapshots()==two,"Cancel must close the dialog and keep both wizards")
        s("select preset",0,0,"key=End",5,"last")
        s("select preset",0,0,"key=Home",5,"first")
        s("select preset",81,184,"left",13)
        s("select preset",202,119,"left",1)
        remove=s("select preset",202,119,"up-moved",14,"remaining")
        check(not remove["wizard"]["modal"] and snapshots()==one,"Expected the original wizard only")
        s("select preset",81,184,"left",13,"confirm-last")
        s("select preset",202,119,"left",15,"empty")
        check(snapshots()=={},"Could not delete the last preset")

    with session(out/"empty-presets",shared_home=home) as s:
        open_list(s)
        check(snapshots()=={},"Deleted entries returned")
        s("select wizard",57,185,"left",6,"back")
        s("select preset",262,185,"left",6)
        s("custom picture",211,115,"left",6,"create")
        s("select wizard",57,185,"left",6)
        s("custom name",166,35,"left",6,"stock")
        s("select race",216,146,"left",6,"no-preset")
        check(snapshots()=={},"Saved a stock wizard")

    home,directory,advanced=original("advanced")
    with session(out/"reuse-eleven",shared_home=home) as s:
        open_list(s)
        s("select preset",0,0,"key=Tab",6,"advanced-picks")
        s("select preset",0,0,"key=Tab",6,"all-spells")
        s("select preset",0,0,"key=PageDown",6,"research-page")
        compare(s,advanced)
        check(len(snapshots())==1,"Duplicate eleven-book wizard")

    home,directory,ten=original("ten-books")
    # The same 40 Nature spell names must be present regardless of which
    # nine commons were chosen at ten or which advanced picks were made at eleven.
    def library(turn):
        return set(turn["wizard"]["choices"]) | set(turn["wizard"]["research"])
    check(len(library(ten))==40 and library(ten)==library(advanced),"Nature libraries differ")
    with session(out/"reuse-ten",shared_home=home) as s:
        open_list(s)
        s("select preset",54,15,"left",5,"nine-commons")
        s("select preset",90,15,"left",5,"all-spells")
        for page in ("uncommon-and-rare","very-rare","arcane","spell-of-mastery"):
            s("select preset",0,0,"key=PageDown",6,page)
        compare(s,ten)
        check(len(snapshots())==1,"Duplicate ten-book wizard")

    # Reproduce a previous HD release's incomplete draw on a private copy.
    # The two Very Rare names were absent from the pool, never from the picks.
    old_home=out/"old-ten-profile"
    shutil.copytree(home,old_home)
    directory=old_home/directory.relative_to(home)
    file=next(directory.glob("*.json"))
    record=json.loads(file.read_bytes())
    draw=record["research-spells"]
    for name in ("Earth Gate","Entangle"):
        draw.remove(name)
    check(len(draw)==29,"Unexpected old library size")
    file.write_text(json.dumps(record,indent=2)+"\n")
    before=snapshots()
    with session(out/"old-ten",shared_home=old_home) as s:
        open_list(s)
        s("select preset",90,15,"left",5,"restored")
        s("select preset",0,0,"key=PageDown",6)
        s("select preset",0,0,"key=PageDown",6,"very-rare")
        compare(s,ten,draw)
    check(snapshots()==before,"Replaying a legacy wizard changed its file")


def resume(out):
    with session(out/"continue",slot=EARLY,recovery=LATE) as s:
        skip(s,"key=NumpadEnter")
        s(MENU,0,0,"",6,"with-saves")
        s("load",57,147,"left",15,"slots")
        s(MENU,0,0,"key=Escape",13,"escape")
        r=s("campaign",57,114,"left",25,"latest")
        check(r["turn"]==1354 and r["casting"]==["Spell of Mastery",39162,39285], "Continue used a different save")
        recovery=out/"continue"/"autosave.magic-save"
        check(digest(recovery)==digest(LATE), "Continue rewrote the checkpoint")
        s("campaign",button="key=F10",ticks=8)
        check(digest(recovery)!=digest(LATE), "F10 did not update the checkpoint")
        quick = digest(recovery)
        s("campaign",button="key=Escape",ticks=20)
        s("campaign",62,46,"left",9)
        r = s("campaign",97,177,"left",40)
        check(r["turn"]==0 and digest(recovery)==quick, "Loading midgame overwrote the checkpoint")
        s("campaign",button="key=Escape",ticks=20)
        s("campaign",160,22,"left",18)
        r = s("campaign",button="key=Escape",ticks=18)
        check(r["turn"]==0, "Cancelling Load autosave changed the game")
        s("campaign",180,22,"left",15)
        r = s("campaign",118,116,"left",45)
        check(r["turn"]==1354, "Load autosave did not restore the F10 snapshot")
        s("campaign",button="key=Escape",ticks=20)
        s(MENU,50,177,"left",45)
        check(digest(recovery)!=quick, "Quit did not update the checkpoint")
    with session(out/"load",slot=(EARLY,LATE)) as s:
        skip(s,"key=Space")
        s("load",57,147,"left",15,"slots")
        s("load",106,45,"left",10,"selected")
        r=s("campaign",94,177,"left",22,"first")
        check(r["turn"]==0 and r["cities"][0][0]=="Alderkeep", "Load used a different save")
        check((out/"load"/"autosave.magic-save").is_file(), "Title Load failed to initialize Continue")
    with session(out/"load-back") as s:
        skip(s,"key=Escape")
        s("load",57,147,"left",15,"empty")
        s(MENU,251,177,"left",18,"back")
        s("load",57,147,"left",15)
        s("exit",58,178,"left",20)


def cancel(out):
    with session(out/"cancel") as s:
        skip(s,"key=Space")
        start(s,"Oldname")
        s("custom books",218,150,"left",5,"first-draft")
        for stage in ("custom name","custom picture","select wizard","options"):
            s(stage,56,184,"left",5)
        s(MENU,163,177,"left",15,"cancelled")
        s("options",57,131,"left",6)
        s("select wizard",263,175,"left",6)
        w=s("custom picture",167,186,"left",6,"clean-draft")["wizard"]
        check(not w["name"] and not w["books"] and not w["abilities"], w)
        for stage in ("select wizard","options",MENU):
            s(stage,0,0,"key=Escape",12)
        r=s("campaign",57,165,"left",23,"quick-start")
        check(not r["sample"] and r["turn"]==0 and r["settings"]["Difficulty"]==2, "Quick Start opened the demonstration")


def shortcuts(out):
    with session(out/"sample","-sample") as s:
        r=s("campaign",ticks=27,shot="alderkeep")
        check(r["sample"] and r["cities"][0][0]=="Alderkeep","Sample unavailable")
    with session(out/"random","-start") as s:
        r=s("campaign",ticks=27,shot="random-game")
        check(not r["sample"] and r["turn"]==0,"Random start failed")
    with session(out/"direct","-sample","-start","-load","file1.magic-save",slot=LATE) as s:
        r=s("campaign",ticks=27,shot="explicit-save")
        check(r["turn"]==1354,"Explicit -load lost priority")
    with session(out/"missing","-load","missing.magic-save") as s:
        s(MENU,ticks=20,shot="failed-load")


def notices(out):
    with session(out/"notices") as s:
        skip(s,"key=Space")
        s("load",57,147,"left",15)
        s("load",197,177,"left",15,"settings")
        s("load",234,182,"left",13,"keys")
        s("load",281,181,"left",20,"keys-return")
        s("load",281,181,"left",20,"settings-return")
        s(MENU,251,177,"left",18,"back")
        start(s,"Fenwick")
        s("custom books",218,103,"left",6,"life")
        r=s("custom books",218,119,"left",14,"life-death")
        check(r["wizard"]["books"]=={"Life":4},"Conflicting books")
        s("custom books",165,108,"left",15,"resume")
        s("custom books",147,41,"right",13,"warlord-help")
        s("custom books",161,104,"left",15,"exit-help")
        r=s("custom books",230,32,"left",14,"dependencies")
        check(not r["wizard"]["abilities"], "Sage Master with only one realm")
        s("custom books",154,101,"left",15,"book-return")
        s("custom books",269,103,"left",6,"life-books")
        s("select spells",271,184,"left",6,"spells")
        s("select race",271,184,"left",6,"race")
        r=s("select race",253,82,"left",14,"locked")
        check(r["wizard"]["race"]=="none","Locked race was selected")
        s("select race",155,118,"left",15,"race-return")
        s("select banner",158,98,"left",7,"pick-elf")


# Each case has its own process and private filesystem. The public copy of
# the evidence excludes save files, temporary home directories and commands
# outside this fixed set of inputs.
CASES = {
    "opening": ("Opening and main menu", "Let all 13 scenes play. The score, nine sound cues and title theme ran at zero output volume."),
    "options": ("Choose game options", "Dismiss without changes, navigate by keyboard, drag to a choice, switch lists, then select all four fields by mouse. Confirm and quit during wizard setup."),
    "remember": ("Options after relaunch", "Open a second process with the same private preferences. Edit and cancel, reopen New Game and compare all four choices."),
    "shelves": ("Spellbook shelves", "Hover, drag, release, cancel a drag, remove books, inspect help, reach the pick cap and test ability prerequisites."),
    "custom": ("Elowen on Arcanus", "Browse all fourteen portraits. Choose four Nature and four Sorcery books, Warlord and Archmage. Swap a starting spell, choose High Elves and name the capital Wildmere."),
    "myrror": ("Melisande on Myrror", "Return from spell selection to Game Options. Change Horus to Raven, keep eight books and seven spells, then start as the Draconians."),
    "ten-books": ("Ten starting books", "Choose ten Nature books and Archmage. Start with nine common spells and check that all 31 remaining Nature spells can be researched."),
    "reuse-ten": ("Restore ten books", "Inspect all 40 Nature spells across the starting and research lists. Use the preset and compare both lists with its first campaign."),
    "old-ten": ("Earlier ten-book preset", "Open a private copy with the old 38-spell draw. Check that Earth Gate and Entangle return, the original nine picks stay selected and the file stays unchanged."),
    "bookless": ("Six retorts and no books", "Skip realm picks. Check zero casting skill, ten Fame, four Arcane spells and two Regular units with magic equipment on Myrror."),
    "reuse-bookless": ("Restore a wizard with no books", "Reopen Rowan’s preset after restarting. Keep the Arcane library, choose a different race and check the initial army again."),
    "advanced": ("Eleven books", "Check uncommon and rare spells. Change the race from High Men to Barbarians and start with a yellow banner."),
    "reuse-wizard": ("Reuse a saved wizard", "Restart after creating Elowen. Inspect both spell lists, then use her with another race and banner. Compare every known and research spell on turn one."),
    "copy-wizard": ("Edit a copy", "Change a manually chosen spell, save a second Elowen and return to the original. Both builds keep their own picks."),
    "delete-wizard": ("Delete and cancel", "Cancel with Escape and the button, then confirm deletion of one version and finally the last wizard."),
    "empty-presets": ("Empty after relaunch", "Return to Select Wizard, open Custom from the empty list and check that selecting a standard wizard adds nothing."),
    "reuse-eleven": ("Restore eleven books", "Check Verdant’s advanced spell choices, all Nature spells and the exact research pool after a fresh launch."),
    "preset": ("Built-in wizard", "Choose Merlin, High Men and a blue banner. Check the normal first turn."),
    "notices": ("Settings, help and warnings", "Open keyboard shortcuts, request incompatible books and inspect ability help. Try a locked Myrran race, then choose High Elves."),
    "cancel": ("Cancel and Quick Start", "Discard a draft, verify the next wizard is blank, leave with Escape and start a random game."),
    "continue": ("Continue", "Continue restores turn 1,355 from the autosave with Spell of Mastery in progress. F10 updates that checkpoint and preserves the manual slot."),
    "load": ("Load", "Manually open the older first slot and check Alderkeep on turn one."),
    "load-back": ("Empty save list", "Use Back to return to the title. Reopen the empty list and use Quit to leave the app."),
    "sample": ("Explicit sample", "Only the -sample shortcut requests the Alderkeep demonstration."),
    "random": ("Random campaign", "The -start shortcut selects a random wizard and goes to the capital prompt."),
    "direct": ("Explicit save", "A named -load file takes priority over both quick launch flags."),
    "missing": ("Missing save", "A missing command-line save returns to the menu."),
}
NAMES = ["Merlin","Raven","Sharee","Lo Pan","Jafar","Oberic","Rjak","Sss’ra","Tauron","Freya","Horus","Ariel","Tlaloc","Kali"]


def collect(raw,dest,keep_png=False):
    """Copy only the non-save output, then scan the original full-size captures."""
    dest.mkdir(parents=True)
    with tempfile.TemporaryDirectory(prefix="startup-scan-") as tmp:
        scanner=Path(tmp)/"pixelcheck"
        subprocess.run(["go","build","-mod=readonly","-o",scanner,"./macos/playtest/pixelcheck"],cwd=root,check=True)
        for case in CASES:
            d=dest/case
            d.mkdir()
            for name in ("in","out","captures"):
                shutil.copytree(raw/case/name,d/name)
            shutil.copy2(raw/case/"game.log",d/"game.log")
            (d/"previews").mkdir()
            subprocess.run(["/usr/bin/sips","--resampleWidth","832",*sorted((d/"captures").glob("*.png")),
                            "--out",d/"previews"],stdout=subprocess.DEVNULL,check=True)
            with (d/"pixels.tsv").open("x") as fp:
                subprocess.run([scanner,"-dir",d/"captures","-multi"],stdout=fp,check=True)
    verify(dest,write=True,keep_png=keep_png)


def verify(dest,write=False,keep_png=False):
    from evidence import screenshots
    with screenshots.png_reader(any(dest.glob("*/captures/*.jxl"))) as read_png:
        verify_cases(dest, write, keep_png, read_png)


def verify_cases(dest, write, keep_png, read_png):
    from evidence import screenshots
    from register import tsv
    from verify import checked_png
    log=[["case","step","stage","action","x","y","requested_ticks","rendered_so_far","legacy","screenshot",
          "input_sha256","output_sha256","image_sha256","preview_sha256"]]
    totals={}
    # Earlier galleries predate both bookless routes and the army fields.
    # Their original steps, summary and HTML must still match exactly.
    extra = ("bookless", "reuse-bookless")
    earlier = not write and not any((dest/name).exists() for name in extra)
    for name in CASES:
        if earlier and name in extra:
            continue
        d=dest/name
        text=(d/"game.log").read_text()
        check("Renderer: Metal (darwin/arm64)" in text and not any(k in text for k in ("fatal error:","panic:")),name)
        check(not list(d.rglob("*.magic-save")),f"Unexpected save file in {name}")
        if name=="opening":
            opening_log(text)
            check("Main menu displayed" in text and "Create neutral player" not in text, "Cinematic incomplete")
        elif name not in {"sample","random","direct","missing"}:
            check("Skipped opening cinematic" in text and "Main menu displayed" in text,name)
        else:
            check("Opening cinematic:" not in text,name)
        inputs=sorted((d/"in").glob("*.json"))
        replies=sorted((d/"out").glob("*.json"))
        check(len(inputs)==len(replies)>0,name)
        shots=set()
        rendered=0
        for i,(a,b) in enumerate(zip(inputs,replies)):
            cmd=json.loads(a.read_bytes())
            r=json.loads(b.read_bytes())
            label=f"{name}/{i}"
            check(a.name==b.name==f"{i:06}.json" and r["step"]==i and cmd==r["action"],label)
            check(not r["legacy"] and not cmd["Save"],f"Unexpected legacy submission or write at {label}")
            if r["ended"]:
                check(name in {"opening","load-back"} and i==len(inputs)-1 and r["rendered"]==r["ticks"]-1,label)
            else:
                check(r["rendered"]==r["ticks"]==rendered+cmd["Ticks"],label)
                check(r["cursor"]==(r["stage"]!="cinematic"),f"Cursor at {label}")
            rendered=r["rendered"]
            shot=cmd["Shot"]
            if shot=="turn-one" and not earlier:
                check(r["stage"]=="campaign" and r["turn"]==0 and not r["sample"],label)
                check_opening_wizard(r)
            stamps=[]
            if shot:
                check(shot not in shots and Path(shot).name==shot,label)
                shots.add(shot)
                for folder,width,height in (("captures",2560,1440),("previews",832,468)):
                    file=d/folder/(shot+".png")
                    if folder == "captures":
                        file = screenshots.resolve(file)
                    stamps.append(checked_png(file, width, height, read_png)[1])
            log.append([name,i,"exit" if r["ended"] else r["stage"],cmd["Button"],cmd["X"],cmd["Y"],
                        cmd["Ticks"],rendered,0,shot,digest(a),digest(b),*(stamps or ["",""])])
        check(shots=={f.stem for f in screenshots.images(d/"captures")}=={f.stem for f in (d/"previews").glob("*.png")}, name)
        with (d/"pixels.tsv").open() as fp:
            scores=list(csv.DictReader(fp,delimiter="\t"))
        check(len(scores)==len(shots) and {p["capture"] for p in scores}==shots,name)
        peaks={str(n):max(int(p["corners"+("" if n==7 else str(n))]) for p in scores) for n in (3,5,7,10)}
        check(max(peaks.values())<7,f"Review enlarged grid in {name} {peaks}")
        totals[name]=dict(commands=len(inputs),draws=rendered,captures=len(shots),legacy=0,peaks=peaks,
                          log=digest(d/"game.log"),pixels=digest(d/"pixels.tsv"))
        print(name,rendered,"draws,",len(shots),"captures, peaks",peaks)
    if write:
        screenshots.archive_new(((p, None) for p in dest.glob("*/captures/*.png")), keep_png)
    for filename,content in (("steps.tsv",tsv(log)),("results.json",json.dumps(totals,indent=2)+"\n"),
                             ("index.html",page(log,totals,dest))):
        if write:
            with (dest/filename).open("x") as fp:
                fp.write(content)
        else:
            check((dest/filename).read_text()==content,filename)
    print(sum(x["commands"] for x in totals.values()),"commands,",sum(x["draws"] for x in totals.values()),"frames,",
          sum(x["captures"] for x in totals.values()),"captures, zero legacy submissions")


def page(log,totals,dest):
    from evidence import screenshots
    links=[]
    sections=[]
    for case,(title,description) in CASES.items():
        if case not in totals:
            continue
        links.append(f'<a href="#{case}">{escape(title)}</a>')
        cards=[]
        for key,step,stage,button,x,y,ticks,draws,legacy,shot,*_ in log[1:]:
            if key!=case or not shot:
                continue
            label=shot.replace("-"," ").capitalize()
            if shot.startswith("portrait-"):
                label=NAMES[int(shot[-2:])-1]
            tag=f"{case}-{shot}"
            image = screenshots.resolve(dest/case/"captures"/(shot+".png"))
            cards.append(f'''<article id="{tag}"><a href="{case}/captures/{image.name}">
<img loading="lazy" width="832" height="468" src="{case}/previews/{shot}.png" alt="{escape(label)}"></a>
<div><a href="#{tag}">{escape(label)}</a><a class="step" href="{case}/out/{step:06}.json">Step {step:02} ↗</a></div></article>''')
        sections.append(f'''<section id="{case}">
<small>{totals[case]["draws"]:,} frames · <a href="{case}/pixels.tsv">Pixel scan</a> · <a href="{case}/game.log">Log</a></small>
<h2>{escape(title)}</h2><p>{escape(description)}</p>
<div class="cards">{"".join(cards)}</div></section>''')
    return f'''<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Master of Magic HD · Starting a campaign</title>
<style>
:root{{color-scheme:dark}}*{{box-sizing:border-box}}body{{margin:auto;padding:0 clamp(18px,4vw,76px) 80px;max-width:1710px;background:#09171d;color:#f5e8cb;font:16px/1.55 system-ui}}
a{{color:#a7dad2;text-underline-offset:4px}}a:hover,a:focus{{color:#ffd283}}p{{color:#cbdbde;max-width:78ch;margin:10px 0 23px}}header{{padding:54px 0 25px}}
h1,h2{{font:normal clamp(36px,5.2vw,78px)/1.08 Georgia,serif;color:#ffd488;margin:.18em 0}}h2{{font-size:clamp(28px,3.2vw,48px)}}
nav{{display:flex;gap:8px 19px;flex-wrap:wrap;font-size:14px}}small{{color:#b6c9c6;font-size:14px;letter-spacing:.025em}}
section{{padding:36px 0 48px;border-top:1px solid #735b35}}.cards{{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,372px),1fr));gap:18px}}
article{{max-width:800px;overflow:hidden;border:1px solid #3a5158;background:#102831;border-radius:6px}}article:target,section:target h2{{outline:2px solid #dfa858;outline-offset:6px}}
article a{{color:inherit;text-decoration:none}}img{{display:block;width:100%;height:auto}}article div{{padding:13px 15px;display:flex;justify-content:space-between;align-items:center}}
.step{{color:#9accbf;font-size:13px}}.top{{position:fixed;bottom:18px;right:20px;background:#123138;padding:8px 17px;border-radius:6px}}
</style></head><body id="top">
<header><small>MASTER OF MAGIC HD　 /　 METAL　 /　 2560 × 1440</small><h1>Starting a campaign</h1>
<p>Follow the startup checks through {sum(v["draws"] for v in totals.values()):,} rendered frames and {sum(v["captures"] for v in totals.values())} screenshots. Each test used scripted input in a separate game process. Click any screenshot for its full-size capture.</p>
<p><a href="steps.tsv">Input and draw record</a> · <a href="results.json">Scan results</a> · <a href="../Coverage/index.html#check/opening">All 13 movie scenes</a> · <a href="../Coverage/index.html#check/setup">Setup checks</a></p>
<nav>{"".join(links)}</nav></header>{"".join(sections)}
<a class="top" href="#top">↑ Index</a></body></html>
'''


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--out",type=Path,default=root/"dist/Startup",help="new evidence directory")
    parser.add_argument("--reuse",action="store_true",help="reuse the private binary built with render.py --startup")
    parser.add_argument("--verify",type=Path,help="check a finished gallery without playing again")
    parser.add_argument("--keep-png",action="store_true",help="skip compression of new screenshots")
    opt=parser.parse_args()
    if opt.verify:
        verify(opt.verify.resolve(strict=True))
        return
    if opt.out.exists():
        parser.error("Choose a new --out directory or use --verify to check a previous run")
    if not opt.reuse:
        subprocess.run([sys.executable,here/"render.py","--startup"],cwd=root,check=True)
    with tempfile.TemporaryDirectory(prefix="launch-",dir=binary.parent) as stage:
        raw=Path(stage)
        for task in (opening,preferences,shelves,custom,myrror,ten_books,bookless,advanced,preset,wizard_presets,notices,cancel,resume,shortcuts):
            task(raw)
        collect(raw,opt.out.resolve(),opt.keep_png)


if __name__=="__main__":
    main()
