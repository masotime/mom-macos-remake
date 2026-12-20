package game

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/camera"
	"github.com/kazzmir/master-of-magic/game/magic/cityview"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/game/magic/unitview"
)

func (v *hdView) center() int { return (scale.HDWidth + hdMapWidth) / 2 }
func (v *hdView) tab(i int) image.Rectangle {
	return image.Rect(i*hdMapWidth/7, 0, (i+1)*hdMapWidth/7, hdMapTop)
}
func (v *hdView) miniRect() image.Rectangle   { return bounds(v.center()-192, 115, 384, 230) }
func (v *hdView) minus() image.Rectangle      { return bounds(v.center()-192, 352, 60, 55) }
func (v *hdView) plus() image.Rectangle       { return bounds(v.center()+132, 352, 60, 55) }
func (v *hdView) zoom() image.Rectangle       { return bounds(v.center()-128, 352, 256, 55) }
func (v *hdView) centerUnit() image.Rectangle { return bounds(v.center()-192, 1053, 384, 68) }
func (v *hdView) capital() image.Rectangle    { return bounds(v.center()-192, 1136, 384, 78) }
func (v *hdView) slot(i int) image.Rectangle {
	return bounds(v.center()-190+130*(i%3), 571+123*(i/3), 120, 114)
}
func (v *hdView) action(i int) image.Rectangle {
	return bounds(v.center()-192+198*(i%2), 1242+(i/2)*77, 186, 68)
}
func (v *hdView) next() image.Rectangle { return bounds(v.center()-192, 1242, 384, 145) }

// The narrow strip is available with or without a selected army. The
// larger income rows shift up to leave room for overland spell progress.
func (v *hdView) resourceCell(r cityview.EmpireResource) image.Rectangle {
	return bounds(v.center()-192+int(r)*128, 432, 128, 70)
}

func (v *hdView) incomeRow(r cityview.EmpireResource, casting bool) image.Rectangle {
	start, step := 709, 119
	if casting {
		start, step = 667, 91
	}
	row := [...]int{0, 2, 1}[r]
	return bounds(v.center()-186, start+row*step-42, 372, 84)
}

func highlightIncome(dst *ebiten.Image, r image.Rectangle) {
	fill(dst, r.Inset(2), color.RGBA{35, 84, 80, 215})
	frame(dst, r.Inset(1), brass, 2)
}

var tabLabels = []string{"Game", "Spells", "Armies", "Cities", "Magic", "Info", "Plane"}
var tabX = []int{12, 53, 94, 145, 189, 231, 275}

// Route each new control back to the original callback and help menu. The
// world itself has no legacy HUD target, even beneath the old sidebar.
func (game *Game) hudPointer(x, y int) (int, int) {
	if !scale.Wide || game.WatchMode {
		return -1, -1
	}
	v := &game.hd
	q := image.Pt(inputmanager.MousePosition())
	for i := range tabLabels {
		if q.In(v.tab(i)) {
			return tabX[i], 8
		}
	}
	if game.Model.GetHumanPlayer().SelectedStack != nil {
		for i := 0; i < 9; i++ {
			if q.In(v.slot(i)) {
				return 248 + 22*(i%3), 81 + 28*(i/3)
			}
		}
		for i := 0; i < 4; i++ {
			if q.In(v.action(i)) {
				return 250 + 34*(i%2), 179 + 10*(i/2)
			}
		}
	} else {
		if q.In(v.next()) {
			return 265, 189
		}
		// Preserve the food-shortage action on the large income row.
		p := game.Model.GetHumanPlayer()
		if q.In(v.incomeRow(cityview.EmpireFood, p.CastingSpell.Valid())) && p.FoodPerTurn() < 0 {
			return 270, 120
		}
	}
	return -1, -1
}
func hdButton(dst *ebiten.Image, r image.Rectangle, name string, primary, enabled bool) {
	lit := scale.Wide && image.Pt(inputmanager.MousePosition()).In(r) && enabled
	bg := color.RGBA{19, 47, 51, 255}
	border := brass
	c := cream
	if primary {
		bg = color.RGBA{31, 78, 76, 255}
		border = gold
	}
	if lit {
		bg = color.RGBA{44, 102, 95, 255}
		border = cream
	}
	if !enabled {
		c = color.RGBA{115, 129, 125, 255}
		border = color.RGBA{83, 86, 69, 255}
		bg = ink
	}
	fill(dst, r, bg)
	frame(dst, r, border, 2)
	frame(dst, r.Inset(6), color.RGBA{0, 0, 0, 100}, 2)
	cx, cy := r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2
	if name == "−" || name == "+" {
		fill(dst, bounds(cx-11, cy-2, 22, 4), c)
		if name == "+" {
			fill(dst, bounds(cx-2, cy-11, 4, 22), c)
		}
		return
	}
	label(dst, name, cx, cy, 29, r.Dx()-18, true, c)
}
func hdRule(dst *ebiten.Image, x, y, w int) {
	fill(dst, bounds(x-w/2, y, w, 2), brass)
	for i := -7; i <= 7; i++ {
		d := 7 - absHD(i)
		fill(dst, bounds(x-d, y+i, 2*d+1, 1), gold)
	}
}
func (game *Game) drawHD(screen *ebiten.Image, world *Overworld, task *hdMapTask) {
	ensureArt()
	v := &game.hd
	rect := v.mapRect()
	world.Camera = v.project(game.Camera, world.Map.Height())
	world.mist = &v.fog
	world.fitViewport = true
	if v.world == nil {
		v.world = ebiten.NewImage(rect.Dx(), rect.Dy())
	}
	world.drawRoute = nil
	if task == nil && !game.WatchMode && world.SelectedStack != nil && world.SelectedStack.Plane() == game.Model.Plane {
		world.drawRoute = v.drawRoute
	}
	world.DrawOverworld(v.world, ebiten.GeoM{})
	paint(screen, v.world, rect)
	frame(screen, rect, brass, 3)
	if game.WatchMode && task == nil {
		game.drawWatch(screen, world)
		return
	}
	point := image.Pt(-1, -1)
	if scale.Wide {
		point = image.Pt(inputmanager.MousePosition())
	}
	p := game.Model.GetHumanPlayer()
	bar := bounds(0, 0, rect.Max.X, rect.Min.Y)
	paint(screen, art.leather.SubImage(image.Rect(25, 630, 995, 735)).(*ebiten.Image), bar)
	frame(screen, bar, brass, 3)
	frame(screen, bar.Inset(7), brass, 1)
	for i, name := range tabLabels {
		r := v.tab(i)
		x, y := r.Min.X+r.Dx()/2, r.Dy()/2
		enabled := v.pending == nil && (task == nil || (i == 6 && task.plane))
		if point.In(r) && enabled {
			fill(screen, r.Inset(8), color.RGBA{101, 74, 31, 115})
		}
		if i != 0 {
			fill(screen, bounds(r.Min.X, 16, 2, r.Dy()-32), brass)
			for j := -5; j <= 5; j++ {
				d := 5 - absHD(j)
				fill(screen, bounds(r.Min.X-d, y+j, 2*d+1, 1), gold)
			}
		}
		// Keep the icon and caption together regardless of word length.
		width := headingWidth(name, 31)
		start := x - (width+72)/2
		paint(screen, art.ui[i], bounds(start, y-28, 56, 56))
		label(screen, name, start+72+width/2, y, 31, r.Dx()-86, true, cream)
		if !enabled {
			fill(screen, r.Inset(8), color.RGBA{1, 10, 13, 128})
		}
	}
	panel := image.Rect(rect.Max.X, 0, scale.HDWidth, scale.HDHeight)
	paint(screen, art.leather, panel)
	cx := v.center()
	label(screen, game.Model.Plane.String(), cx, 50, 42, 280, true, gold)
	title := p.Wizard.Name
	if game.Counter < v.savedUntil {
		title = "Autosaved"
	}
	label(screen, fmt.Sprintf("%s   ·   Turn %d", title, game.Model.TurnNumber+1), cx, 91, 29, 340, false, cream)
	v.drawInset(screen, world)
	if v.pending != nil {
		hdRule(screen, cx, 386, 378)
		v.drawOrder(screen, int(game.Model.TurnNumber)+v.pending.turns)
		return
	}
	hdButton(screen, v.minus(), "−", false, v.zoomLevel() > hdMinZoom)
	hdButton(screen, v.plus(), "+", false, v.zoomLevel() < camera.ZoomMax)
	tint := celadon
	if point.In(v.zoom()) {
		tint = cream
	}
	label(screen, v.sizeLabel()+"    ·    V", cx, 377, 31, 238, false, tint)
	hdRule(screen, cx, 425, 378)
	for i, res := range []int{p.Gold, p.Mana, p.FoodPerTurn()} {
		n := fmt.Sprint(res)
		if i == 2 {
			n = fmt.Sprintf("%+d", res)
		}
		r := v.resourceCell(cityview.EmpireResource(i))
		if task == nil && point.In(r) {
			highlightIncome(screen, r)
		}
		x := r.Min.X + r.Dx()/2
		paint(screen, art.ui[7+i], bounds(x-58, 443, 49, 49))
		label(screen, n, x+27, 468, 33, 73, false, cream)
	}
	hdRule(screen, cx, 508, 378)
	if point.In(rect) && game.State == GameStateRunning && (task == nil || task.areaSpell == "") {
		v.highlight(screen, game, world, point)
	}
	if task != nil {
		task.draw(screen, v, world, point)
		return
	}
	stack := p.SelectedStack
	if stack != nil {
		stacks := p.FindAllStacks(stack.X(), stack.Y(), stack.Plane())
		selected := "Field Army"
		city, _ := game.Model.FindCity(stack.X(), stack.Y(), stack.Plane())
		if city != nil {
			selected = city.Name
		} else if stack.HasSailingUnits(false) {
			free := player.CombinedArmy(stacks).Travel().FreeBerths()
			selected = fmt.Sprintf("Fleet  ·  %d berths free", free)
			if free == 1 {
				selected = "Fleet  ·  1 berth free"
			}
		}
		label(screen, selected, cx, 540, 30, 372, true, gold)
		i := 0
		hovered := ""
		active := len(stack.ActiveUnits())
		sailing := stack.HasSailingUnits(true)
		passengers := 0
		for _, s := range stacks {
			for _, u := range s.Units() {
				if i >= 9 {
					break
				}
				r := v.slot(i)
				badge(screen, r, unitPortrait(u), u.GetBanner().Color(), s == stack && s.IsActive(u))
				fullName := units.DisplayName(u)
				raceLine := fullName != u.GetName()
				top, medal := r.Max.Y-32, 19
				if raceLine {
					top, medal = r.Max.Y-48, 15
				}
				skin.DrawRank(screen, r.Min.X+7, top-medal-3, medal, u.GetExperienceData().ToInt(), 1)
				if hp, total := u.GetHealth(), u.GetMaxHealth(); hp < total {
					track := bounds(r.Min.X+5, r.Min.Y+5, r.Dx()-10, 11)
					fill(screen, track.Inset(-2), color.RGBA{3, 11, 15, 255})
					fill(screen, track, color.RGBA{51, 40, 34, 255})
					track.Max.X = track.Min.X + skin.HealthWidth(track.Dx(), hp, total)
					fill(screen, track, skin.HealthColor(hp, total))
				}
				aboard := s == stack && city == nil && sailing && u.IsLandWalker()
				if aboard {
					passengers++
				}
				if point.In(r) {
					frame(screen, r.Inset(-3), cream, 3)
					hovered = fmt.Sprintf("%s  ·  %s", u.GetRace(), u.GetName())
					if raceLine {
						hovered = fullName
					}
					if aboard {
						hovered = fullName + "  ·  Aboard"
					} else if action := orderLabel(u.GetBusy()); action != "" {
						hovered = fullName + "  ·  " + action
					}
				}
				fill(screen, bounds(r.Min.X+4, top, r.Dx()-8, r.Max.Y-4-top), color.RGBA{3, 12, 15, 218})
				if raceLine {
					label(screen, u.GetRawUnit().Race.String(), r.Min.X+r.Dx()/2, top+10, 17, r.Dx()-12, false, gold)
				}
				label(screen, u.GetName(), r.Min.X+r.Dx()/2, r.Max.Y-18, 22, r.Dx()-12, false, cream)
				i++
			}
		}
		focus := v.focusControls(stack, city != nil)
		if point.In(focus.toggle) {
			hovered = focus.hint
		} else if point.In(focus.center) {
			hovered = "Double-click a portrait"
			if _, bound := game.Settings.Keybindings.ConflictingActionForKey(ebiten.KeySpace); !bound {
				hovered += " or press Space"
			}
		}
		if hovered == "" {
			hovered = fmt.Sprintf("%d of %d units selected", active, i)
			if city != nil && sailing {
				hovered = "Sail first, then board from shore"
			} else if passengers > 0 {
				hovered = fmt.Sprintf("%d selected  ·  %d aboard", active, passengers)
			}
			if path := stack.CurrentPath; len(path) > 0 {
				end := path[len(path)-1]
				hovered = fmt.Sprintf("%s left   ·   (%d, %d)", tileCount(len(path)), end.X, end.Y)
			}
		}
		party, now := movingParty(stack, city != nil)
		mode := party.Travel()
		if !now {
			mode = player.TravelMode{}
		}
		movement, icon := unitview.Movement(mode.Flying, mode.Sailing, mode.Swimming)
		if title, symbol, hint := travelBadge(mode); title != "" {
			if point.In(bounds(cx-191, 980, 382, 62)) {
				hovered = hint
			}
			paint(screen, icon, bounds(cx-183, 988, 42, 42))
			label(screen, fmt.Sprintf("%.1f", stack.GetRemainingMoves().ToFloat()), cx-104, 1009, 33, 64, true, celadon)
			paint(screen, skin.Symbol(symbol), bounds(cx-47, 983, 52, 52))
			label(screen, title, cx+101, 1009, 29, 178, true, gold)
		} else {
			paint(screen, icon, bounds(cx-134, 985, 46, 46))
			label(screen, fmt.Sprintf("%s   %.1f", movement, stack.GetRemainingMoves().ToFloat()), cx+34, 1009, 33, 244, true, celadon)
		}
		label(screen, hovered, cx, 959, 30, 376, false, cream)
		if focus.toggle.Empty() {
			hdButton(screen, focus.center, "Center on unit", false, true)
		} else {
			hdButton(screen, focus.center, "Center", false, true)
			hdButton(screen, focus.toggle, focus.title, false, len(focus.members) > 0)
		}
		powers, allowed := game.buildAction(p)
		build := "Build"
		if powers.Meld {
			build = "Meld"
		} else if powers.Purify {
			build = "Purify"
		} else if powers.BuildRoad {
			build = "Road"
		}
		for j, title := range []string{"Done", "Patrol", "Wait", build} {
			enabled := j != 3 || allowed
			hdButton(screen, v.action(j), title, j == 0, enabled)
		}
	} else {
		incomeY := 631
		power := game.Model.ComputePower(p)
		mana := p.ManaPerTurn(power, game.Model)
		if p.HasEnchantment(data.EnchantmentTimeStop) {
			// The turn engine charges this fee separately during Time Stop.
			mana = -data.EnchantmentTimeStop.UpkeepMana()
		}
		if sp := p.CastingSpell; sp.Valid() {
			// Retain the event line, even when a conjunction starts mid-cast.
			incomeY = 589
			drawCastingProgress(screen, cx, sp.DisplayName(), p.ForecastCasting(power, mana))
		}
		label(screen, "Realm income", cx, incomeY, 38, 372, true, gold)
		for i, gain := range []int{p.GoldPerTurn(), mana, p.FoodPerTurn()} {
			kind := cityview.EmpireResource(i)
			r := v.incomeRow(kind, p.CastingSpell.Valid())
			if point.In(r) {
				highlightIncome(screen, r)
			}
			y := r.Min.Y + r.Dy()/2
			paint(screen, art.ui[7+i], bounds(cx-157, y-35, 70, 70))
			label(screen, fmt.Sprintf("%+d   %s", gain, kind), cx+42, y, 36, 252, true, cream)
		}
		game.drawActiveEvent(screen, cx, 1050)
		hdButton(screen, v.next(), "Next Turn", true, true)
		paint(screen, art.ui[11], bounds(v.next().Min.X+20, v.next().Min.Y+44, 56, 56))
		hdRule(screen, cx, 1116, 378)
	}
	capital, stop := v.travelControls(stack)
	if !stop.Empty() {
		hdButton(screen, stop, "Stop route", false, true)
	}
	hdButton(screen, capital, "Capital", false, p.FindFortressCity() != nil)
}

func drawCastingProgress(dst *ebiten.Image, cx int, name string, f player.CastingForecast) {
	byEnd := f.Paid + f.ThisTurn
	label(dst, name, cx, 905, 32, 362, true, gold)
	label(dst, fmt.Sprintf("%d / %d MP   ·   %d left", byEnd, f.Cost, f.Cost-byEnd), cx, 941, 29, 362, false, cream)
	gauge := bounds(cx-153, 963, 306, 10)
	fill(dst, gauge, color.RGBA{20, 51, 57, 255})
	// A different color keeps the forecast distinct from banked mana.
	paid := gauge.Dx() * f.Paid / max(1, f.Cost)
	end := gauge.Dx() * byEnd / max(1, f.Cost)
	if paid > 0 {
		fill(dst, bounds(gauge.Min.X, gauge.Min.Y, paid, gauge.Dy()), gold)
	}
	if end > paid {
		fill(dst, bounds(gauge.Min.X+paid, gauge.Min.Y, end-paid, gauge.Dy()), celadon)
	}
	frame(dst, gauge, brass, 1)
	note := fmt.Sprintf("+%d this turn", f.ThisTurn)
	switch {
	case f.Paid == f.Cost:
		note = "Fully paid"
	case f.NextTurn > 0:
		note += fmt.Sprintf("  ·  +%d next turn", f.NextTurn)
	case f.OutOfMana:
		note = "Waiting for mana"
	case f.ThisTurn == 0:
		note = "No skill left this turn"
	}
	label(dst, note, cx, 994, 26, 362, false, celadon)
}

func (v *hdView) highlight(screen *ebiten.Image, game *Game, world *Overworld, point image.Point) {
	hover := v.pick(world.Camera, float64(point.X), float64(point.Y))
	tx, ty := world.Map.WrapX(hover.X), hover.Y
	if world.Fog.GetFog(tx, ty) != 0 {
		r := v.tileRect(world.Camera, hover.X, hover.Y).Intersect(v.mapRect())
		if !r.Empty() {
			frame(screen, r, color.RGBA{238, 213, 144, 195}, 3)
		}
		if scale.Wide && !v.draggingInset {
			game.drawTileSummary(screen, world, image.Pt(tx, ty), r)
		}
	}
}

// The active ruler may still be undiscovered. Avoid identifying them
// and give the progress text the same contrast over land, fog and water.
func turnNotice(tick uint64) (string, float32) {
	// Most decisions take only a couple of ticks. Avoid flashing the panel
	// for those and retain the original counter for longer waits.
	const delay, fade = 6, 14
	if tick <= delay {
		return "", 0
	}
	alpha := min(1, float32(tick-delay)/fade)
	if tick < ebiten.DefaultTPS {
		return "Resolving turn…", alpha
	}
	return fmt.Sprintf("Resolving turn  ·  %d s", tick/ebiten.DefaultTPS), alpha
}

func (v *hdView) drawThinking(dst *ebiten.Image, tick uint64) {
	msg, alpha := turnNotice(tick)
	if alpha == 0 {
		return
	}
	if v.turn == nil {
		v.turn = ebiten.NewImage(408, 80)
	}
	s := v.turn
	s.Fill(color.RGBA{7, 32, 34, 244})
	frame(s, s.Bounds(), brass, 2)
	frame(s, s.Bounds().Inset(5), color.RGBA{77, 79, 43, 255}, 1)
	paint(s, skin.Advisor(3), bounds(7, 9, 62, 62))
	label(s, msg, 231, 40, 37, 326, false, cream)
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(20, hdMapTop+16)
	op.ColorScale.ScaleAlpha(alpha)
	dst.DrawImage(s, &op)
}

// The same precedence as stepCost. A flying party cannot claim a walking
// discount, and a ship in port doesn't borrow skills from its garrison.
func travelBadge(m player.TravelMode) (label, symbol, hint string) {
	switch {
	case m.Flying, m.Sailing:
		return "", "", ""
	case m.Pathfinding:
		hint = "½ move · enchanted roads free"
		if m.Swimming {
			hint = "½ move even on enchanted roads"
		} else if m.Forester && m.Mountaineer {
			hint = "Forester + Mountaineer  ·  ½ move"
		}
		return "Pathfinding", "Path Finding", hint
	case m.Forester:
		return "Forester", "Forester", "The party travels faster in forests"
	case m.Mountaineer:
		return "Mountaineer", "Mountaineer", "Faster in mountains, slower on plains"
	}
	return "", "", ""
}
