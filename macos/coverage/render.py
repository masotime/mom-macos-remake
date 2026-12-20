"""Compile temporary UI branch probes and bitmap draw tracing into a separate binary.

The overlay leaves the source tree, module cache and shipping app untouched.
"""
import argparse
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
from locations import offsets as source_offsets
import tempfile

here = Path(__file__).resolve().parent
root = here.parent.parent
stage = root/".build/coverage"
args = argparse.ArgumentParser(description=__doc__)
args.add_argument("groups",nargs="*",default=[])
args.add_argument("--before",action="store_true")
args.add_argument("--blocks",action="store_true",help="record which Go source blocks ran, including indirect callbacks")
args.add_argument("--reuse",action="store_true")
args.add_argument("--load",type=Path)
args.add_argument("--journey", action="store_true", help="build only the saved-campaign replay driver")
args.add_argument("--startup", action="store_true", help="build the independent startup input checks")
args.add_argument("--out",type=Path)
opt = args.parse_args()
replay = opt.journey or opt.startup
if replay and (opt.groups or opt.before or opt.load or opt.out or opt.blocks or opt.reuse or (opt.journey and opt.startup)):
    args.error("--journey and --startup each build a separate replay binary. Pass no other arguments.")
base = stage/"original" if opt.before else root
edition = "before" if opt.before else "after"
game = base/"game/magic"
build = stage/("build-"+edition+("-blocks" if opt.blocks else ""))
if replay:
    build = stage/("build-startup" if opt.startup else "build-journey")
out = build if replay else (opt.out or (stage/edition)).resolve()
if not replay and any((out/"frames").glob("*.jxl")):
    args.error("This run contains archived screenshots. Use --out with a fresh directory.")
for d in [build,out,out/"home",out/"logs",out/"frames"]:
    d.mkdir(parents=True,exist_ok=True)
binary = build/"coverage"
replace = {}

def inject(src, pairs, suffix=""):
    source = Path(replace.get(str(src),src)).read_text()
    for old,new,*counts in pairs:
        assert source.count(old)==(counts[0] if counts else 1),(src,old)
        source = source.replace(old,new)
    # Map and banishment art both have an hdart/sheets.go. An overlay
    # must not substitute the other package's source at the same path.
    tmp = build/f"{src.parent.parent.name}_{src.parent.name}_{src.name}"
    tmp.write_text(source+suffix)
    replace[str(src)]=str(tmp)

if not opt.reuse:
    engine = Path(subprocess.check_output(["go","list","-mod=readonly","-f","{{.Dir}}",
        "github.com/hajimehoshi/ebiten/v2"],cwd=base,text=True).strip())/"image.go"
    # Go disallows overlays under the module cache. Use a private, versioned
    # copy and an alternate module file so the actual dependency stays intact.
    copy = stage/engine.parent.name
    if not copy.is_dir():
        shutil.copytree(engine.parent,copy)
    engine=copy/"image.go"
    mod=build/"qa.mod"
    mod.write_text((base/"go.mod").read_text()+'\nreplace github.com/hajimehoshi/ebiten/v2 => "'+str(copy)+'"\n')
    shutil.copyfile(base/"go.sum",build/"qa.sum")
    probes = [("type Image struct {","type Image struct {\n\tCoverageArchive, CoverageAsset string")]
    for line in engine.read_text().splitlines():
        if re.match(r"func \(i \*Image\) Draw(Image|Triangles32|TrianglesShader32|RectShader)\(",line):
            trace = "coverageObserve(img)" if "img *Image" in line else "if options!=nil { for _,src:=range options.Images { coverageObserve(src) } }"
            probes.append((line,line+"\n\t"+trace))
    assert len(probes)==5
    inject(engine,probes,"""
var CoverageDraw func(string)

func CoverageTag(i *Image, path string) *Image {
    i.CoverageAsset = "game/magic/"+path
    return i
}
func (i *Image) CoverageOrigin() string {
    if i.original!=nil { return i.original.CoverageAsset }
    return i.CoverageAsset
}

func coverageObserve(i *Image){
    if CoverageDraw == nil || i==nil { return }
    if i.original!=nil {i=i.original}
    if i.CoverageArchive!="" {CoverageDraw(i.CoverageArchive)}
    if i.CoverageAsset!="" {CoverageDraw("@"+i.CoverageAsset)}
}
""")
    needle="cache.Cache[key] = out"
    inject(game/"util/image-cache.go",[(needle,"for _, frame := range out { frame.CoverageArchive = key }\n    "+needle)])
    # Some archive users bypass util.ImageCache. Label the final textures,
    # not the reads used for metrics, palette decisions or event timings.
    def tag(path, needle, var, label):
        inject(path,[(needle,needle+'\n    '+var+'.CoverageArchive = "'+label+'"')])
    tag(base/"lib/font/font.go", "sheet := ebiten.NewImage(columns * maxWidth, rows * font.Height)", "sheet", "fonts.lbx")
    tag(base/"lib/mouse/mouse.go", "pic := ebiten.NewImageFromImage(scaler.ApplyScale(rawPic))", "pic", "mouse.lbx")
    tag(game/"util/graphics.go", "images = append(images, ebiten.NewImageFromImage(newImages[0]))", "images[len(images)-1]", "palette-cycle")
    terrain = "gpuImage := ebiten.NewImageFromImage(tileInfo.Images[animationCounter % uint64(len(tileInfo.Images))])"
    minimap = "screen.WritePixels(mapObject.miniMapPixels)"
    inject(game/"maplib/map.go", [
        (terrain, terrain+'\n    gpuImage.CoverageArchive = "terrain.lbx"'),
        (minimap, 'if ebiten.CoverageDraw!=nil { ebiten.CoverageDraw("indexed-minimap") }\n    '+minimap, 2)])
    if not opt.before:
        if not replay:
            replace[str(game/"maplib/coverage_planet.go")]=str(here/"planet.go.txt")
            replace[str(game/"combat/coverage_effects.go")]=str(here/"effects.go.txt")
        missing="func (combat *CombatScreen) drawReservePortrait(screen *ebiten.Image, u *ArmyUnit, opt ebiten.DrawImageOptions) {"
        shown="pose := combat.guardPose(unit)"
        inject(game/"combat/hd_figure.go",[("import (", 'import (\n    "fmt"'), (missing, missing+'\n    panic("missing formation: "+u.Unit.GetName())' ),
              (shown, shown+'\n    if ebiten.CoverageDraw != nil { fmt.Printf("FORMATION\\t%s\\t%d\\t%s\\t%d\\t%d\\n",unit.Unit.GetLbxFile(),unit.Unit.GetLbxIndex(),unitview.FormationFor(unit.Unit),unit.Facing,pose) }')])
        key="func (combat *CombatScreen) drawUnknownEffect(dst *ebiten.Image, p *Projectile) {"
        inject(game/"combat/hd_spellfx.go",[(key,key+'\n    panic("unmapped combat effect")')])
        # Index the spells actually drawn on each page. Use the renderer’s
        # sorted and filtered sequence so lookup stays valid as paging changes.
        title="skin.Text(dst, sp.DisplayName(), image.Rect("
        inject(game/"spellbook/hd.go",[(title,'if ebiten.CoverageDraw != nil { fmt.Printf("BOOK\\t%d\\t%s\\n",sp.Index,sp.DisplayName()) }\n\t\t'+title,2)])
        caption = "func drawPlotCaption(dst *ebiten.Image, name string, x, y float64, rubble bool, a float32) {"
        inject(game/"cityview/hd_panel.go", [(caption, caption+'\n\tif ebiten.CoverageDraw != nil { fmt.Println("CAPTION", name) }')])
        # Content-addressed movie frames replace their source image before
        # upload. Trace the fallback separately so a missing PNG cannot pass.
        # The archived Metal hashes are the optional PNG restoration at
        # the midpoint of each fixed 10-tick exposure. Use that clock and
        # fade curve only for this comparison. Other probes use the HD cut.
        if not replay:
            check_cut = "func matchCut(base fs.FS) bool {"
            inject(game/"intro/cinema.go", [(check_cut,
                check_cut+'\n\tif os.Getenv("MOM_CAPTURE_MOVIE") == "all" { return false }')])
        write_movie = "intro.image.WritePixels(next.picture.Pix)"
        inject(game/"intro/intro.go", [(write_movie,write_movie+"""
            if next.restored {
                intro.image.CoverageArchive = ""
            } else {
                intro.image.CoverageArchive = "intro.lbx"
            }
""")])
        from origins import label_paintings
        label_paintings(inject, game)
        if not replay:
            # A held short report has the same final frame as a full arrival.
            start = "defer summonObject.Close()"
            inject(game/"game/game.go", [(start, start+"""
    if summonObject.Counter != 0 { panic("skipped the start of a summoning") }
""")])
    if not replay:
        hook="func (game *Game) Update(yield coroutine.YieldFunc) GameState {"
        inject(game/"game/game.go",[(hook,hook+"\n    game.coverage(yield)")])
        replace[str(game/"game/coverage.go")]=str(here/"coverage.go.txt")
        replace[str(game/"maplib/coverage_coast.go")]=str(here/"coast.go.txt")
        if not opt.before:
            replace[str(game/"maplib/coverage_ranges.go")]=str(here/"ranges.go.txt")
        for snippet in here.glob("probe_*.go.txt"):
            if opt.before and snippet.name in ("probe_variants.go.txt", "probe_opening.go.txt", "probe_site.go.txt", "probe_score.go.txt", "probe_targetmirror.go.txt", "probe_classic.go.txt", "probe_founding.go.txt", "probe_feedback.go.txt", "probe_actors.go.txt", "probe_town_magic.go.txt"):
                continue
            replace[str(game/"game"/snippet.stem)]=str(snippet)
    # Supply deterministic press/release samples through normal pointer
    # translation and event dispatch. The overlay never moves the Mac cursor.
    inject(game/"inputmanager/input.go", [], """
var CoverageLeftHeld bool
func CoveragePointer(x,y int, button string) {
    CoverageLeftHeld=button=="left" || button=="hold"
    updated=true
    theInputManager.mouseX,theInputManager.mouseY=x,y
    theInputManager.leftClick=button=="left"
    theInputManager.leftClickReleased=button=="up"
    theInputManager.rightClick=button=="right"
}
""")
    inject(game/"ui/ui.go", [
        ("inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)", "inputmanager.LeftClick()"),
        ("inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft)", "inputmanager.LeftClickReleased()"),
        ("inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight)", "inputmanager.RightClick()")])
    if not opt.before:
        # A held press is distinct from the initial down edge and a missed
        # release. Never sample the physical mouse during a scripted hold.
        inject(game/"ui/ui.go", [
            ("ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)", "inputmanager.CoverageLeftHeld")])
    if opt.before:
        # The original terrain pass only applied fog after drawing the land.
        inject(game/"game/probe_terrain.go", [("m.CoverageRanges()", "")])
        inject(game/"maplib/coverage_coast.go", [
            ("patch.DrawLayer1(camera.MakeCamera(), 0, nil, surface, g, nil)", "patch.DrawLayer1(camera.MakeCamera(), 0, nil, surface, g)")
        ])
        # The two original notices were closures in package main. Extract
        # the unchanged debug draws for the equivalent centered panels.
        notices = [s for s in (game/"main.go").read_text().splitlines() if "ebitenutil.DebugPrintAt" in s]
        if len(notices) != 3:
            raise ValueError("Unexpected original app messages")
        status = build/"boundary.go"
        status.write_text("""package mainview
import (
    "github.com/hajimehoshi/ebiten/v2"
    "github.com/hajimehoshi/ebiten/v2/ebitenutil"
)
func DrawDataPrompt(screen *ebiten.Image) {
%s
}
func DrawClosing(screen *ebiten.Image) {
%s
}
""" % ("\n".join(notices[:2]), notices[2]))
        replace[str(game/"mainview/coverage_boundary.go")]=str(status)
        # The original wizard selectors took caches directly. The current
        # ones use the active game to open a nested Mirror.
        inject(game/"game/probe_cast.go", [
            (f"q.{name}(done, ", f"{name}(done, q.Cache, &q.ImageCache, ")
            for name in ("makeSelectSpellBlastTargetUI", "makeSelectTargetWizardUI")
        ])
        inject(game/"game/probe_battle.go", [
            ("c.CreateRangeAttack(u, target, true)", "c.CreateRangeAttack(u, target)")
        ])
        # The baseline had only three exile scenes, no distinct outcome
        # argument, and no item or building details on its result screen.
        def adapt_probe(name, first, after, body):
            source = (here/f"probe_{name}.go.txt").read_text()
            start = source.index(first)
            inject(game/f"game/probe_{name}.go", [(source[start:source.index(after, start)], body)])

        # Original summons use static UI artwork and own no cinema stream.
        adapt_probe("forces", "if err := s.Prepare()", "q.centered(id, s.Draw)", "")
        # Skip the two focused checks for newer UI. Keep the original seven
        # ceremonies, including the short rival reports that ended on their own.
        adapt_probe("civic", "func (q *audit) owners()", "func (q *audit) rivalTown()", "")
        inject(game/"game/probe_civic.go", [('probes["owners"] = (*audit).owners', "")])
        adapt_probe("ceremonies", "// Cycle the actual foreign", "// Check event dispatch", "")
        adapt_probe("ceremonies", "&GameEventSummonUnit{Unit: units.SkyDrake", 'q.window("CM08")',
                    '} {\n\t\tq.watchCeremony(fmt.Sprintf("CM%02d", i+1), ev, nil, 18, 65, 129, 188)\n\t}\n\t')
        inject(game/"game/probe_ceremonies.go", [
            ('probes["detected"] = (*audit).detected', ""),
            ('q.centered(id, q.expectActors(id, q.LastDrawer(), map[cinema.Role]data.WizardBase{cinema.Summon: enemy.Wizard.Base}))', 'q.window(id)'),
            *[(f'"github.com/kazzmir/master-of-magic/game/magic/{name}"', "") for name in ("cinema", "units", "spellbook")]
        ])
        # The baseline has no seekable HD inscription to time.
        adapt_probe("study", "spreads := spellbook.StudyPages", "advance(func(y coroutine.YieldFunc)", "}\n\t\t")
        adapt_probe("forces", "for _, scene := range []struct", "run, draw := q.masteryEnd(rival)", """
    previous := human.Defeated
    for i, loser := range []*player.Player{rival, human, human} {
        human.Defeated = i == 2
        victor := rival
        if i == 0 { victor = human }
        run, draw := banish.ShowBanishAnimation(q.Cache, victor, loser)
        q.movie(fmt.Sprintf("E0%d", i+1), true, run, draw, 49, 116, 188)
    }
    human.Defeated = previous
    """)
        adapt_probe("selection", 'names := []string{"Smithy"', "end.ReportCompany(",
                    "end := combat.MakeCombatEndScreen(q.Cache, outcome, len(company), n+1, 3000, 4)\n")
        # Preserve the baseline's units for earthquake and meteor losses.
        inject(game/"game/probe_events.go", [
            ("MakeEarthquakeEvent(1, c.Name, 0, 1, 3)", "MakeEarthquakeEvent(1, c.Name, 2000, 4, 3)"),
            ("MakeGreatMeteorEvent(1, c.Name, 0, 2, 1)", "MakeGreatMeteorEvent(1, c.Name, 3, 4, 2)"),
            ('e.Message = "News from Arlen\\n" + e.Message', "")
        ])
        # The baseline had no acknowledgement flag or spell-specific unit selector.
        inject(game/"game/probe_forces.go", [
            ("mastery.ShowSpellOfMasteryScreen(q.Cache, p.Wizard.Name, false)",
             "mastery.ShowSpellOfMasteryScreen(q.Cache, p.Wizard.Name)")])
        inject(game/"game/probe_market.go", [
            ('q.doSelectUnit(f, spells.FindByName("Stone Skin"), group.Units())',
             "q.doSelectUnit(f, p, group)")])
        # Before partitioning the landmarks both hollow sites used ZoneLair.
        sites=build/"sites.go"
        sites.write_text((here/"probe_encounters.go.txt").read_text().replace("combat.ZoneCave", "combat.ZoneLair").replace(", encounter, plane)", ", encounter)"))
        replace[str(game/"game/probe_encounters.go")]=str(sites)
        # The earlier effect used only an animation number.
        world=build/"world.go"
        world.write_text((here/"probe_world.go.txt").read_text().replace("index, 29, example.name, func", "index, 29, func"))
        replace[str(game/"game/probe_world.go")]=str(world)
        # The old build reported all three causes as Tranquility.
        shim = build/"fizzle.go"
        shim.write_text("""package game
import(
    "context"
    "github.com/kazzmir/master-of-magic/game/magic/ui"
    "github.com/kazzmir/master-of-magic/game/magic/player"
    "github.com/kazzmir/master-of-magic/game/magic/spellbook"
)
func(g *Game) hdFizzle(r FizzleReason,p *player.Player,sp spellbook.Spell)(*ui.UIElementGroup,context.Context){
    return g.makeTranquilityFizzleUI(r.Owner,p,sp)
}
""")
        replace[str(game/"game/coverage_fizzle.go")]=str(shim)
        shim = build/"help.go"
        shim.write_text("""package ui
import (
 "github.com/hajimehoshi/ebiten/v2"
 "github.com/kazzmir/master-of-magic/game/magic/skin"
 "github.com/kazzmir/master-of-magic/game/magic/help"
)
func HelpPicture(h help.HelpEntry)*ebiten.Image{
 if h.Lbx=="" {return nil}
 if pic:=skin.PortraitFor(h.Lbx,h.LbxIndex);pic!=nil {return pic}
 return skin.Symbol(h.Headline)
}
""")
        replace[str(game/"ui/coverage_help.go")]=str(shim)
    key="    err = ebiten.RunGameWithOptions(game, options)"
    inject(game/"main.go",[(key,"""
    ebiten.SetWindowSize(384,216)
    ebiten.SetWindowTitle("Arcanus · graphics checks")
    ebiten.SetRunnableOnUnfocused(true)
    options.InitUnfocused=true
"""+key)])
    if replay:
        from journey import install
        install(game,build,inject,replace)
        if opt.journey:
            from journey import observe_route
            observe_route(game, inject)
    if opt.startup:
        from startup import inputs
        inputs(game,build,inject,replace)
    overlay=build/"overlay.json"

    def compile_at(path, replacements, flags):
        overlay.write_text(json.dumps({"Replace":replacements},indent=2))
        subprocess.run(["go","build",*flags,"-mod=readonly",f"-modfile={mod}","-overlay",overlay,"-ldflags","-X main.edition=HD","-o",binary,"./game/magic"],cwd=path,check=True)

    if opt.blocks:
        # go cover reads package files by path and will not see virtual
        # sources from -overlay. Materialise only a private copy. Keep the
        # outside engine instrumented with the normal build overlay.
        with tempfile.TemporaryDirectory(dir=build) as tmp:
            stage_src=Path(tmp)
            paths=[base/x for x in ("go.mod","go.sum","game","data","ebitenui","lib")]
            if os.uname().sysname=="Darwin":
                subprocess.run(["cp","-cR",*paths,stage_src],check=True)
            else:
                for path in paths:
                    (shutil.copytree if path.is_dir() else shutil.copyfile)(path,stage_src/path.name)
            offsets={}
            for src,modified in replace.items():
                if src==str(engine):
                    continue
                rel=Path(src).relative_to(base)
                dest=stage_src/rel
                if dest.is_file():
                    orig=dest.read_text().splitlines()
                    body=Path(modified).read_text().splitlines()
                    offsets[str(rel)]=source_offsets(orig,body)
                shutil.copyfile(modified,dest)
            (build/"offsets.json").write_text(json.dumps(offsets))
            compile_at(stage_src,{str(engine):replace[str(engine)]},["-cover","-covermode=set","-coverpkg=./game/magic/...,./lib/lbx,./lib/font,./lib/mouse"])
    else:
        compile_at(base,replace,[])

if replay:
    raise SystemExit(0)

data = root/"dist/Master of Magic HD.app/Contents/Resources/GameData"
cmd = [binary,"-music=false","-data",data]
origin = opt.load or root/".build/campaign/quest/T001.magic-save"
if not opt.load and not origin.is_file():
    origin=root/"dist/Playtest Saves/quest/T001.magic-save"
if opt.load or origin.is_file():
    cmd.extend(["-load",origin.resolve(strict=True)])
groups = ",".join(opt.groups)
assert re.fullmatch(r"[a-z0-9_,-]*",groups)
log=out/"logs"/((groups or "all")+".txt")
env={**os.environ,"HOME":str(out/"home"),"TMPDIR":str(out/"home"),"MOM_PROBES":groups,"MOM_COVERAGE_EDITION":edition}
if opt.blocks:
    counters = out/"blocks"/(groups.replace(",","+") or "all")
    shutil.copyfile(build/"offsets.json",out/"offsets.json")
    counters.mkdir(parents=True, exist_ok=True)
    for old in counters.glob("cov*.*"):
        if old.name.startswith(("covcounters.","covmeta.")): old.unlink()
    env["GOCOVERDIR"]=str(counters)
with log.open("w") as output:
    result=subprocess.run(cmd,cwd=out,stdout=output,stderr=subprocess.STDOUT,
        env=env,timeout=900)
lines=log.read_text().splitlines()
print(log)
if result.returncode or "COMPLETE" not in lines:
    raise SystemExit("\n".join(lines[-80:]))
print(sum(l.startswith("FRAME ") for l in lines),"captures,",sum(l.startswith("SOURCE ") for l in lines),"archive references")

if opt.blocks:
    subprocess.run(["go","tool","covdata","textfmt","-i="+str(counters),"-o="+str(counters/"blocks.txt")],cwd=base,check=True)
