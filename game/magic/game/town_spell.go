package game

import (
	"fmt"
	"image"

	"github.com/kazzmir/master-of-magic/game/magic/audio"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/cityview"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/music"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
)

// A town cast is resolved before the animation reaches the event queue.
// Freeze both the visible town and the observer's knowledge at cast time.
type GameEventTownSpell struct {
	Scene    cityview.TownSpell
	Spell    spellbook.Spell
	Caption  string
	Detected bool
}

func (g *Game) observeTownSpell(caster *player.Player, town *city.City, spell spellbook.Spell) *GameEventTownSpell {
	h := g.spellObserver()
	if h == nil {
		return nil
	}
	detected := h != caster && h.GetBanner() != town.GetBanner()
	if detected && !g.canDetectTown(h, spell, town) {
		return nil
	}
	if !scale.HD && h != caster {
		return nil
	}
	caption := "You cast "
	if h != caster {
		caption = observedCaster(h, caster) + " casts "
	}
	return &GameEventTownSpell{
		Scene: cityview.TownSpell{
			Before: cityview.TownSnapshot(town), Name: spell.Name,
			HideResidents: town.Outpost && town.GetBanner() != h.GetBanner() && !h.IsVisible(town.X, town.Y, town.Plane),
		},
		Spell: spell, Caption: caption, Detected: detected,
	}
}

func (g *Game) queueTownSpell(event *GameEventTownSpell, town *city.City) {
	if event == nil {
		return
	}
	event.Scene.After = cityview.TownSnapshot(town)
	event.Caption += event.Scene.Name
	g.Events <- event
}

// Wards, curses, beneficial enchantments and magical construction share a
// single resolution path for the human and AI. Call only after all counters
// and target checks have succeeded.
func (g *Game) applyTownSpell(caster *player.Player, town *city.City, spell spellbook.Spell, enchantment data.CityEnchantment, plot building.Building, after CityCallback) {
	event := g.observeTownSpell(caster, town, spell)
	if enchantment != data.CityEnchantmentNone {
		town.AddEnchantment(enchantment, caster.GetBanner())
		if event != nil {
			event.Scene.Name = enchantment.Name() // includes the chosen ward
			event.Scene.Building = building.EnchantmentBuildings()[enchantment]
		}
	} else {
		town.AddBuilding(plot)
		if event != nil {
			event.Scene.Building = plot
		}
	}
	completed := after(town)
	town.UpdateUnrest()
	g.queueTownSpell(event, town)
	if completed && enchantment != data.CityEnchantmentNone {
		g.completedMagic(caster, spell)
	}

	h := g.spellObserver()
	if h == nil {
		return
	}
	if !scale.HD && h != caster {
		if town.GetBanner() == h.GetBanner() {
			g.Events <- &GameEventNotice{Message: fmt.Sprintf("%s cast %s on %s.", caster.Wizard.Name, spell.DisplayName(), town.Name)}
		} else {
			g.reportTownSpell(caster, spell, town)
		}
	}
	if h == caster || h.GetBanner() == town.GetBanner() {
		g.RefreshUI()
	}
}

// TownSong selects the classic track by realm and adds six for a city curse. An
// instantaneous attack such as Earthquake still uses the Nature fanfare.
func TownSong(s spellbook.Spell) music.Song {
	theme := music.SongSummoningCircle
	switch s.Magic {
	case data.ChaosMagic:
		theme = music.SongWallOfFire
	case data.DeathMagic:
		theme = music.SongDarkRituals
	case data.LifeMagic:
		theme = music.SongHeavenlyLight
	case data.NatureMagic:
		theme = music.SongWallOfStone
	case data.SorceryMagic:
		theme = music.SongSpellWard
	}
	if s.SpellType == 3 {
		theme += 6
	}
	return theme
}

func (g *Game) showTownSpell(yield coroutine.YieldFunc, event *GameEventTownSpell) {
	scene := event.Scene
	town := scene.After
	if event.Detected {
		text := fmt.Sprintf("%s on %s in %s.", event.Caption, town.Name, town.Plane)
		g.Model.ScrollEvents = append(g.Model.ScrollEvents, &GameEventScroll{Title: scene.Name, Text: text})
	}
	if scale.HD && town.Plane == g.Model.Plane {
		m := g.Model.CurrentMap()
		cam := g.hd.project(g.Camera, m.Height())
		x := cam.X + m.XDistance(cam.X, town.X)
		tile := g.hd.tileRect(cam, x, town.Y)
		if tile.In(g.hd.mapRect()) {
			scene.Origin = scale.UnscaleRect(tile.Sub(image.Pt(scale.PanelX, scale.PanelY)))
		}
	}
	view, quit, err := scene.MakeView(g.Cache, event.Caption)
	if err != nil {
		g.doNotice(yield, g.HudUI, event.Caption+" on "+town.Name+".")
		return
	}
	if g.Music != nil {
		g.Music.PushSong(TownSong(event.Spell))
		defer g.Music.PopSong()
	}
	if sound, err := audio.LoadSound(g.Cache, event.Spell.Sound); err == nil {
		// AddDelay runs after its last waiting tick.
		if scale.HD {
			view.AddDelay(cityview.TownSpellCue-1, sound.Play)
		} else {
			sound.Play()
		}
	}
	g.runBuildingView(yield, view, quit)
}
