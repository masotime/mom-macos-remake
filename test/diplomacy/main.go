// Command diplomacy opens real audience pages without creating a campaign.
// Use Left/Right to visit another wizard, R to restart, N to switch between
// stock and custom names and M to compare the voice with and without music.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/kazzmir/master-of-magic/game/magic/audio"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy"
	"github.com/kazzmir/master-of-magic/game/magic/game"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/music"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
	"github.com/kazzmir/master-of-magic/lib/font"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

type engine struct {
	cache           *lbx.LbxCache
	spells          spellbook.Spells
	score           *music.Music
	cast            []setup.WizardSlot
	index           int
	name, alternate string
	run             *coroutine.Coroutine
	restart, quit   bool
	draw            func(*ebiten.Image)
	panel           *ebiten.Image
}

func (e *engine) lookup(name string) int {
	for i, s := range e.cast {
		if strings.EqualFold(strings.ReplaceAll(name, "’", "'"), s.Name) {
			return i
		}
	}
	return -1
}

func newEngine(cache *lbx.LbxCache, wizard, name string) (*engine, error) {
	if cache == nil {
		return nil, fmt.Errorf("set MOM_DATA to the Classic directory or the app's GameData folder")
	}
	e := &engine{cache: cache, name: strings.TrimSpace(name), alternate: "Traveller"}
	for _, s := range setup.DefaultWizardSlots() {
		if s.Name != "Custom" {
			e.cast = append(e.cast, s)
		}
	}
	e.index = e.lookup(strings.TrimSpace(wizard))
	if e.index < 0 || e.name == "" {
		return nil, fmt.Errorf("use a stock -wizard and a nonempty -name")
	}
	if e.lookup(e.name) < 0 {
		e.alternate = "Tlaloc"
	}
	spells, err := spellbook.ReadSpellsFromCache(cache)
	if err != nil {
		return nil, err
	}
	e.spells = spells
	e.score = music.MakeMusic(cache)
	return e, nil
}

// Each visit starts with fresh relationships. The game chooses the greeting,
// answers and music just as it would during a normal campaign.
func (e *engine) audience() (func(coroutine.YieldFunc), music.Song) {
	visitor := player.MakePlayer(setup.WizardCustom{Name: e.name, Banner: data.BannerBlue},
		true, 1, 1, make(map[hero.HeroType]string), &player.NoGlobalEnchantments{})
	visitor.Gold, visitor.Mana, visitor.CastingSkillPower = 234, 981, 28
	visitor.KnownSpells.AddAllSpells(e.spells.GetSpellsByMagic(data.LifeMagic))
	visitor.Wizard.ToggleRetort(data.RetortAlchemy, 2)

	s := e.cast[e.index]
	rival := player.MakePlayer(setup.WizardCustom{Name: s.Name, Base: s.Base, Portrait: s.Portrait, Books: s.Books, Banner: data.BannerPurple},
		false, 1, 1, make(map[hero.HeroType]string), &player.NoGlobalEnchantments{})
	rival.KnownSpells.AddAllSpells(e.spells.GetSpellsByMagic(data.NatureMagic))
	visitor.AwarePlayer(rival)
	rival.AwarePlayer(visitor)
	logic, draw := diplomacy.ShowAudienceWithMusic(e.cache, visitor, rival, 1458, nil, nil, e.score)
	e.draw = draw
	return logic, diplomacy.GetSong(visitor, rival)
}

func (e *engine) title() {
	state := "off"
	if e.score.IsMusicEnabled() {
		state = "on"
	}
	ebiten.SetWindowTitle(fmt.Sprintf("%s  ·  ← → Wizard     R Restart     N Name (%s)     M Music (%s)     Esc Exit", e.cast[e.index].Name, e.name, state))
}

func (e *engine) visit(yield coroutine.YieldFunc) error {
	for !e.quit {
		logic, song := e.audience()
		if logic == nil {
			return fmt.Errorf("unable to start an audience with %s", e.cast[e.index].Name)
		}
		e.title()
		e.score.PushSong(song)
		e.restart = false
		logic(func() error {
			if err := yield(); err != nil {
				e.quit = true
				return err
			}
			// Let the outgoing audience close its player and bank before
			// bringing up the next one, even mid-sentence.
			if e.restart || e.quit {
				return coroutine.CoroutineCancelled
			}
			return nil
		})
		e.score.PopSong()
		if !e.restart {
			e.index = (e.index + 1) % len(e.cast)
		}
	}
	return ebiten.Termination
}

func (e *engine) Update() error {
	inputmanager.Update()
	e.score.Update()
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		e.quit = true
	case inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft):
		e.index = (e.index + len(e.cast) - 1) % len(e.cast)
		e.restart = true
	case inpututil.IsKeyJustPressed(ebiten.KeyArrowRight):
		e.index = (e.index + 1) % len(e.cast)
		e.restart = true
	case inpututil.IsKeyJustPressed(ebiten.KeyR):
		e.restart = true
	case inpututil.IsKeyJustPressed(ebiten.KeyN):
		e.name, e.alternate = e.alternate, e.name
		e.restart = true
	case inpututil.IsKeyJustPressed(ebiten.KeyM):
		e.score.SetMusicEnabled(!e.score.IsMusicEnabled())
		e.title()
	}
	return e.run.Run()
}

func (e *engine) Draw(screen *ebiten.Image) {
	if e.draw == nil {
		return
	}
	if !scale.HD {
		e.draw(screen)
		return
	}
	if e.panel == nil {
		e.panel = ebiten.NewImage(scale.Scale2(data.ScreenWidth, data.ScreenHeight))
	}
	e.panel.Clear()
	e.draw(e.panel)
	game.FramePanel(screen, e.panel)
}

func (e *engine) Layout(int, int) (int, int) {
	if scale.HD {
		return scale.HDWidth, scale.HDHeight
	}
	return scale.Scale2(data.ScreenWidth, data.ScreenHeight)
}

func gameData() string {
	if path := os.Getenv("MOM_DATA"); path != "" {
		return path
	}
	if exe, err := os.Executable(); err == nil {
		path := filepath.Join(filepath.Dir(exe), "..", "Resources", "GameData")
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			return path
		}
	}
	return ""
}

func main() {
	wizard := flag.String("wizard", "Merlin", "first wizard to visit")
	name := flag.String("name", "Tlaloc", "player name, stock or custom")
	background := flag.Bool("music", true, "play the wizard's music")
	hd := flag.Bool("hd", true, "use the remastered audience")
	path := flag.String("data", gameData(), "Classic directory or bundled GameData")
	flag.Parse()

	scale.HD = *hd
	if scale.HD {
		scale.UpdateScale(7)
		font.EnableHD()
		ebiten.SetWindowSize(1280, 720)
	} else {
		ebiten.SetWindowSize(data.ScreenWidth*4, data.ScreenHeight*4)
	}
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	var cache *lbx.LbxCache
	if *path != "" {
		cache = lbx.CacheFromPath(*path)
	} else {
		cache = lbx.AutoCache()
	}
	audio.Initialize()
	e, err := newEngine(cache, *wizard, *name)
	if err != nil {
		log.Fatal(err)
	}
	e.score.SetMusicEnabled(*background)
	e.run = coroutine.MakeCoroutine(e.visit)
	err = ebiten.RunGame(e)
	// Closing the window also needs to unwind a suspended audience.
	e.quit = true
	for e.run.Run() == nil {
	}
	e.score.Stop()
	if err != nil {
		log.Print(err)
	}
}
