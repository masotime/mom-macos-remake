package game

import (
	"image"
	"log"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/cityview"
	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	musiclib "github.com/kazzmir/master-of-magic/game/magic/music"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
	"github.com/kazzmir/master-of-magic/lib/optional"
)

// PrepareValley gives the art sample a reliable opening composition inside
// a normal generated game. Leave towers and magical sites in place.
func (game *Game) PrepareValley(area CityValidArea) (int, int) {
	world := game.GetMap(data.PlaneArcanus)
	// Each letter denotes a terrain type. The game computes adjacency variants.
	rows := []string{
		"www..f.mmmhh.ff.",
		"www..ff.hmmh...f",
		"ww...ff..mh..ff.",
		"www...fh..rrr.f.",
		"ww.......rr.r..f",
		"w..ff.f..r..rr..",
		"ww..ff...r...rr.",
		"ww..rrrrrr.f..rr",
		"wwrrr..ff..ff...",
		"ww...h...ff..h..",
		"ww..hmh..f..hhm.",
		"w..f.mh....fhmm.",
	}
	best, bestSeam := math.MaxInt, math.MaxInt
	center := image.Pt(world.Width()/2, world.Height()/2)
	for p, ok := range area {
		if !ok || p.Y < 11 || p.Y+11 >= world.Height() {
			continue
		}
		cost := 0
		for j, row := range rows {
			for i, c := range row {
				x, y := world.WrapX(p.X+i-8), p.Y+j-6
				if world.GetMagicNode(x, y) != nil || world.GetEncounter(x, y) != nil {
					cost++
					// Preserve generated landmarks without breaking the river,
					// blocking the two starting stacks or losing a resource.
					if c == 'r' || c == 'w' || (i == 9 && j == 2) || (i == 6 && j == 5) {
						cost += 1000
					}
					if j == 6 && (i == 8 || i == 6) {
						cost += 100000
					}
				}
			}
		}
		if cost > best {
			continue
		}
		// The wider view now includes the generated land beyond the sample.
		// Break ties by matching its shoreline along the valley boundary.
		seam := 0
		for j, row := range rows {
			for i, c := range row {
				if i != 0 && i != len(row)-1 && j != 0 && j != len(rows)-1 {
					continue
				}
				tile := world.GetTile(p.X+i-8, p.Y+j-6).Tile
				if tile.IsWater() != (c == 'w') {
					seam++
				}
			}
		}
		if cost < best || seam < bestSeam {
			center, best, bestSeam = p, cost, seam
		}
	}
	types := map[rune]terrain.TerrainType{'w': terrain.Ocean, '.': terrain.Grass, 'f': terrain.Forest, 'h': terrain.Hill, 'm': terrain.Mountain, 'r': terrain.River}
	for j, row := range rows {
		for i, c := range row {
			x, y := world.WrapX(center.X+i-8), center.Y+j-6
			if world.GetMagicNode(x, y) != nil || world.GetEncounter(x, y) != nil {
				continue
			}
			world.RemoveBonus(x, y)
			world.Map.SetTerrainAt(x, y, types[c], world.Data, data.PlaneArcanus)
			if i == 9 && j == 2 {
				world.SetBonus(x, y, data.BonusSilverOre)
			}
			if i == 6 && j == 5 {
				world.SetBonus(x, y, data.BonusWildGame)
			}
		}
	}
	for point := range area {
		if world.TileDistance(center.X, center.Y, point.X, point.Y) <= 10 {
			area[point] = false
		}
	}
	return center.X, center.Y
}
func absHD(n int) int { return max(n, -n) }

func (game *Game) PrepareCompany(p *player.Player) {
	c := p.FindFortressCity()
	if c == nil {
		return
	}
	c.Population = 10000
	for _, b := range []building.Building{building.BuildingLibrary, building.BuildingBarracks, building.BuildingSmithy} {
		c.Buildings.Insert(b)
	}
	c.ResetCitizens()
	p.Gold, p.Mana = 280, 125
	x, y := game.Model.CurrentMap().WrapX(c.X-2), c.Y
	for _, u := range []units.Unit{units.HighMenSpearmen, units.Longbowmen, units.Hammerhands, units.HighMenSwordsmen, units.OrcSwordsmen, units.LizardSpearmen} {
		p.AddUnit(units.MakeOverworldUnitFromUnit(u, x, y, c.Plane, p.GetBanner(), p.MakeExperienceInfo(), p.MakeUnitEnchantmentProvider()))
	}
	p.RebalanceFood()
	log.Printf("Initial economy: food %+d, farmers %d, workers %d", p.FoodPerTurn(), c.Farmers, c.Workers)
	p.SetSelectedStack(p.FindStack(x, y, c.Plane))
	// The sample opens with the full 28-column valley in view.
	p.LiftFogSquare(c.X, c.Y, 15, c.Plane)
	game.Camera.Center(c.X, c.Y)
	game.RefreshUI()
	log.Printf("Alderkeep (%d,%d) with six-unit field army at (%d,%d)", c.X, c.Y, x, y)
}

// Use a separate model and two temporary players. No combat result or spent
// resources can leak back into the campaign, even on an early exit.
func (game *Game) trainingBattle(yield coroutine.YieldFunc) {
	army := func(name string, banner data.BannerType, human bool) *combat.Army {
		wizard := setup.WizardCustom{Name: name, Base: data.WizardMerlin, Race: data.RaceHighMen, Banner: banner}
		p := player.MakePlayer(wizard, human, 1, 1, nil, game.Model)
		a := &combat.Army{Player: p}
		for range 2 {
			a.AddUnit(units.MakeOverworldUnitFromUnit(units.HighMenSpearmen, 0, 0, data.PlaneArcanus, banner, p.MakeExperienceInfo(), p.MakeUnitEnchantmentProvider()))
		}
		return a
	}
	home, away := army("Merlin", data.BannerBlue, true), army("Raiders", data.BannerRed, false)
	model := combat.MakeCombatModel(game.AllSpells(), home, away, combat.CombatLandscapeGrass, data.PlaneArcanus, combat.ZoneType{}, data.MagicNone, 0, 0, make(chan combat.CombatEvent, 1000), nil)
	fight := combat.MakeCombatScreen(game.Cache, home, away, optional.Of[combat.ArmyPlayer](home.Player), combat.CombatLandscapeGrass, data.PlaneArcanus, combat.ZoneType{}, model)
	game.PushDrawer(func(screen *ebiten.Image) {
		fight.Draw(screen)
		hdBattleLabel(screen)
	})
	defer game.PopDrawer()
	game.Music.PushSong(musiclib.SongCombat1)
	defer game.Music.PopSong()
	log.Print("Training battle opened")
	defer log.Print("Training battle closed")
	for yield() == nil {
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) && fight.UI.GetHighestLayerValue() == 0 && !fight.IsSelectingSpell() {
			break
		}
		if fight.Update(yield) != combat.CombatStateRunning {
			break
		}
	}
}

func (game *Game) handleHD(yield coroutine.YieldFunc, p *player.Player) bool {
	q := image.Pt(inputmanager.MousePosition())
	selected := func(r image.Rectangle) bool { return inputmanager.LeftClick() && q.In(r) }
	if game.Sample && game.hdShortcut(ebiten.KeyT) {
		game.trainingBattle(yield)
		return true
	}
	for kind := cityview.EmpireGold; kind <= cityview.EmpireFood; kind++ {
		large := p.SelectedStack == nil && selected(game.hd.incomeRow(kind, p.CastingSpell.Valid()))
		if selected(game.hd.resourceCell(kind)) || (large && (kind != cityview.EmpireFood || p.FoodPerTurn() >= 0)) {
			cityview.ShowEmpireReport(game.HudUI, p, game.Model, kind)
			return true
		}
	}
	if s := p.SelectedStack; s != nil && selected(game.hd.centerUnit()) {
		port, _ := game.Model.FindCity(s.X(), s.Y(), s.Plane())
		focus := game.hd.focusControls(s, port != nil)
		if q.In(focus.center) {
			game.centerOnUnit(s)
		} else if q.In(focus.toggle) && focus.apply(s) {
			game.hd.portrait = nil
			game.RefreshUI()
		}
		return true
	}
	capital, stop := game.hd.travelControls(p.SelectedStack)
	if selected(stop) {
		stopMarch(p, p.SelectedStack)
		game.RefreshUI()
		return true
	}
	if selected(capital) || game.hdShortcut(ebiten.KeyC) {
		if city := p.FindFortressCity(); city != nil {
			game.Model.Plane = city.Plane
			game.Camera.Center(city.X, city.Y)
			log.Printf("Opening %s", city.Name)
			game.doCityScreen(yield, city, p, building.BuildingNone)
			game.RefreshUI()
		}
		return true
	}
	return game.zoomControls(yield) || game.panInset(yield)
}

// FullWidth determines whether the active controls take map coordinates.
// A dialog can take centered coordinates without replacing the map beneath it.
func (game *Game) FullWidth() bool {
	if !scale.HD || len(game.Drawers) == 0 {
		return false
	}
	ui := game.HudUI
	if len(game.Drawers) > 1 {
		layers := game.hd.layers
		if len(layers) == 0 || layers[len(layers)-1].depth != len(game.Drawers) {
			return false
		}
		if layers[len(layers)-1].film {
			return true
		}
		ui = layers[len(layers)-1].ui
	}
	return ui != nil && ui.GetHighestLayerValue() == 0
}

// Cinematic layers consume a click anywhere in the viewport. No legacy
// coordinate targets or HUD widgets should shrink their painted area.
func (game *Game) pushFilm(draw func(*ebiten.Image)) {
	game.PushDrawer(draw)
	if scale.HD {
		game.hd.layers = append(game.hd.layers, hdMapLayer{depth: len(game.Drawers), film: true})
	}
}

// Map effects and targeting run on the same surface as the map. Other drawers
// (city, battle, etc.) keep their own centered coordinate system.
func (game *Game) pushMapDrawer(draw func(*ebiten.Image)) {
	game.pushMapLayer(game.HudUI, draw)
}

func (game *Game) pushMapLayer(ui *uilib.UI, draw func(*ebiten.Image)) {
	game.PushDrawer(draw)
	game.hd.layers = append(game.hd.layers, hdMapLayer{depth: len(game.Drawers), ui: ui})
}

func (game *Game) drawMapLayer(screen *ebiten.Image, world *Overworld, task *hdMapTask, ui *uilib.UI) {
	if game.hd.backdrop != nil {
		game.drawHD(game.hd.backdrop, world, task)
		game.hd.drewMap = true
		ui.DrawFromLayer(screen, 1)
		return
	}
	game.drawHD(screen, world, task)
}

// DrawPanel gives nested drawers a transparent, centered layer. A drawer
// calling back into DrawGame gets the live widescreen world below this layer.
func (game *Game) DrawPanel(screen, panel *ebiten.Image) {
	game.hd.backdrop = screen
	game.hd.drewMap = false
	game.Draw(panel)
	game.hd.backdrop = nil
	if game.hd.drewMap {
		paint(screen, panel, bounds(scale.PanelX, scale.PanelY, panel.Bounds().Dx(), panel.Bounds().Dy()))
	} else {
		FramePanel(screen, panel)
	}
}
