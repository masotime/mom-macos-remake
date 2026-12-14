"""Make a separate HD binary. Never install QA input hooks in the app."""
import argparse
from pathlib import Path
import json
import subprocess

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--campaign", action="store_true", help="Keep the opening and omit the debug panel injector")
campaign = parser.parse_args().campaign

here = Path(__file__).resolve().parent
root = here.parents[1]
work = root / ".build/campaign"
work.mkdir(parents=True, exist_ok=True)
generated = work/"normal" if campaign else work
generated.mkdir(exist_ok=True)
base = root / "game/magic"
changes = {str(base/"playtest.go"): str(here/"driver.go.txt")}

def overlay(path, pairs, extra=""):
    source = (base/path).read_text()
    for old, new in pairs:
        assert old in source, (path, old)
        source = source.replace(old, new)
    target = generated / path.replace("/", "_")
    target.write_text(source+extra)
    changes[str(base/path)] = str(target)

intro = []
if not campaign:
    changes[str(base/"game/playtest_review.go")] = str(here/"review.go.txt")
    hook = "func (game *Game) Update(yield coroutine.YieldFunc) GameState {"
    overlay("game/game.go", [(hook, hook+"\n    game.review(yield)")])
    intro.append(('if config.LoadSave == "" {\n        game.Music.PlaySong(musiclib.SongIntro)', 'if !testTitle && config.LoadSave == "" {\n        game.Music.PlaySong(musiclib.SongIntro)'))

overlay("main.go", intro + [
    ('menu := mainview.MakeMainScreen(', 'test.stage = "main.runMainMenu"\n    menu := mainview.MakeMainScreen('),
    ('        game.Drawer = newGame.Draw', '        test.stage = "main.runNewGame"\n        game.Drawer = newGame.Draw'),
    ('        game.Drawer = newWizard.Draw', '''        game.Drawer = func(screen *ebiten.Image) {
            test.stage = "main.runNewWizard • " + newWizard.State.String()
            newWizard.Draw(screen)
        }'''),
    ("func (game *MagicGame) Update() error {", "func (game *MagicGame) tick() error {"),
    ("    inputmanager.Update()", ""),
    ("func (game *MagicGame) Draw(screen", "func (game *MagicGame) render(screen"),
    ("    err = ebiten.RunGameWithOptions(game, options)", """
    ebiten.SetWindowSize(384,216)
    ebiten.SetWindowTitle("Arcanus • isolated playtest")
    ebiten.SetRunnableOnUnfocused(true)
    ebiten.SetScreenClearedEveryFrame(false)
    ebiten.SetTPS(ebiten.SyncWithFPS)
    options.InitUnfocused=true
    err = ebiten.RunGameWithOptions(game, options)"""),
])
overlay("inputmanager/input.go", [("x, y := ebiten.Wheel()", "x, y := 0.0, testWheel")], """
var testWheel float64
func TestPointer(x,y int, button string) {
    updated=true
    v:=theInputManager
    v.Counter++
    v.mouseX=x
    v.mouseY=y
    v.leftClick=button=="left"
    v.rightClick=button=="right"
    v.leftClickReleased=button=="up"
    testWheel=0
    if button=="in"{testWheel=1}
    if button=="out"{testWheel=-1}
}
""")
click = ("inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)", "inputmanager.LeftClick()")
# The recorder's left presses always have a one-tick hold, then mouse-up.
overlay("ui/ui.go", [click,
    ("ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)", "inputmanager.LeftClick()"),
    ("inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft)", "inputmanager.LeftClickReleased()"),
    ("inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight)", "inputmanager.RightClick()")])
# The HD vault already reads inputmanager and still needs inpututil for Escape.
overlay("game/learn-spell.go", [click, ('"github.com/hajimehoshi/ebiten/v2/inpututil"', '"github.com/kazzmir/master-of-magic/game/magic/inputmanager"')])
manifest = work/("campaign-overlay.json" if campaign else "overlay.json")
binary = work/("campaign-player" if campaign else "play")
manifest.write_text(json.dumps({"Replace":changes},indent=2))
subprocess.run(["go","build","-mod=readonly","-overlay",manifest,"-ldflags","-X main.edition=HD","-o",binary,"./game/magic"],cwd=root,check=True)
