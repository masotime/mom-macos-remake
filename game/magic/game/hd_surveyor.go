package game

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/cityview"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
)

// Keep the tile yields and city estimates in fixed positions so the player
// can compare sites by moving the pointer, even across a resource or node.
func drawHDSurvey(screen *ebiten.Image, game *Game, world *Overworld, selected image.Point, cityText string, resources surveyResources) {
	const width = 368
	cx := game.hd.center()
	x, y := selected.X, selected.Y
	m := game.Model.CurrentMap()
	if !selected.In(image.Rect(0, 0, m.Width(), m.Height())) {
		label(screen, "Point to a map square", cx, 830, 35, width, false, cream)
		label(screen, "to survey the land.", cx, 874, 35, width, false, cream)
		return
	}
	fog := world.Fog.GetFog(x, y)
	if fog == data.FogTypeUnexplored {
		label(screen, "Unexplored", cx, 831, 35, width, true, gold)
		label(screen, "Send a unit to scout here.", cx, 887, 30, width, false, cream)
		return
	}

	report := game.describeTile(world, selected)
	name, yields, details := report.name, report.yields, report.details
	if report.city != "" {
		details = append(details, surveyLine{report.city, true})
	}
	label(screen, name, cx, 626, 36, width, true, gold)
	state := "Visible"
	if fog == data.FogTypeExplored {
		state = "Explored"
	}
	label(screen, fmt.Sprintf("%s   ·   %d, %d", state, x, y), cx, 670, 27, width, false, celadon)

	for i, title := range []string{"Food", "Production", "Gold"} {
		col := cx + (i-1)*128
		label(screen, title, col, 722, 26, 120, false, cream)
		label(screen, yields[i], col, 763, 34, 120, false, celadon)
	}

	if len(details) == 0 {
		details = append(details, surveyLine{"No special resources", false})
	}
	step := min(45, 184/len(details))
	for i, detail := range details {
		c := cream
		if detail.heading {
			c = gold
		}
		dy := (2*i + 1 - len(details)) * step / 2
		label(screen, detail.text, cx, 884+dy, min(31, step-4), width, detail.heading, c)
	}

	hdRule(screen, cx, 992, width)
	if !resources.Enabled {
		label(screen, "City site", cx, 1040, 32, width, true, gold)
		// Balance up to three lines of the supplied settlement restriction.
		lineY := 1102
		for lines := min(3, (len(cityText)+24)/25); lines > 1 && len(cityText) > 0; lines-- {
			mid := len(cityText) / lines
			cut := strings.LastIndexByte(cityText[:mid+1], ' ')
			next := strings.IndexByte(cityText[mid:], ' ')
			if next >= 0 && (cut < 0 || next < mid-cut) {
				cut = mid + next
			}
			if cut < 0 {
				break
			}
			label(screen, cityText[:cut], cx, lineY, 30, width, false, cream)
			lineY += 40
			cityText = cityText[cut+1:]
		}
		label(screen, cityText, cx, lineY, 30, width, false, cream)
		return
	}
	label(screen, cityText, cx, 1040, 32, width, true, gold)
	values := [3]string{fmt.Sprint(resources.MaximumPopulation), surveyPercent(resources.ProductionBonus), surveyPercent(resources.GoldBonus)}
	for i, title := range []string{"Maximum population", "Production bonus", "Gold bonus"} {
		row := 1100 + i*54
		label(screen, title, cx-54, row, 29, 244, false, cream)
		label(screen, values[i], cx+127, row, 32, 105, false, celadon)
	}
}

type surveyResources struct {
	Enabled, Partial                              bool
	MaximumPopulation, ProductionBonus, GoldBonus int
}

func (game *Game) surveySite(point image.Point, occupied bool, fog data.FogMap) (string, surveyResources) {
	x, y := point.X, point.Y
	plane := game.Model.Plane
	if fog.GetFog(x, y) == data.FogTypeUnexplored {
		return "Unexplored", surveyResources{}
	}
	if !occupied {
		if message := game.Model.siteRestriction(point, plane, fog); message != "" {
			return message, surveyResources{}
		}
	}
	site := game.Model.CurrentMap().Survey(x, y, fog)
	if site.Partial {
		return "Scouted area only", surveyResources{Enabled: true, Partial: true, MaximumPopulation: site.Population, ProductionBonus: site.Production, GoldBonus: site.Trade}
	}
	if occupied {
		if town, _ := game.Model.FindCity(x, y, plane); town != nil {
			site.Population = town.MaximumCitySize()
			site.Production = town.ProductionPercent()
			site.Trade = town.GoldPercent()
		}
	}
	return "City Resources", surveyResources{Enabled: true, MaximumPopulation: site.Population, ProductionBonus: site.Production, GoldBonus: site.Trade}
}

type hoverSite struct {
	world       *maplib.Map
	pos         image.Point
	turn        uint64
	occupied    bool
	restriction string
	resources   surveyResources
}

func (game *Game) hoverSite(pos image.Point, occupied bool, fog data.FogMap) (string, surveyResources) {
	v := &game.hd.site
	m := game.Model.CurrentMap()
	if v.world != m || v.pos != pos || v.turn != game.Model.TurnNumber || v.occupied != occupied {
		v.world, v.pos, v.turn, v.occupied = m, pos, game.Model.TurnNumber, occupied
		v.restriction, v.resources = game.surveySite(pos, occupied, fog)
	}
	return v.restriction, v.resources
}

type surveyLine struct {
	text    string
	heading bool
}
type tileDescription struct {
	name, city string
	yields     [3]string
	details    []surveyLine
}

func surveyPercent(value int) string {
	if value == 0 {
		return "0%"
	}
	return fmt.Sprintf("%+d%%", value)
}

// The inspector and Surveyor share yields, node disguises and scouting rules.
// An unseen encounter never gives away the identity of its defenders.
func (game *Game) describeTile(world *Overworld, pos image.Point) tileDescription {
	x, y := pos.X, pos.Y
	if world.Fog.GetFog(x, y) == data.FogTypeUnexplored {
		return tileDescription{}
	}
	m, ok := world.Map.(*maplib.Map)
	if !ok {
		return tileDescription{}
	}
	tile := m.GetTile(x, y)
	name := tile.Tile.Name()
	trade := tile.TradeBonus(m, world.Fog)
	if trade == 30 && tile.IsRiverMouth(m) {
		name = "River Mouth"
	}
	node := m.GetMagicNode(x, y)
	if node != nil {
		switch node.Kind {
		case maplib.MagicNodeNature:
			name = "Forest"
		case maplib.MagicNodeSorcery:
			name = "Grasslands"
		case maplib.MagicNodeChaos:
			name = "Mountain"
		}
	}
	// The site can be known before the player has scouted its defenders.
	var details []surveyLine
	var cityName string
	feature := func(s string) { details = append(details, surveyLine{s, true}) }
	note := func(s string) { details = append(details, surveyLine{s, false}) }
	if tile.Corrupted() {
		feature("Corruption")
		if deposit := tile.RawBonus(); deposit != data.BonusNone {
			note(deposit.String() + " · inactive")
		}
	}
	if bonus := tile.GetBonus(); bonus != data.BonusNone {
		feature(bonus.String())
		if n := bonus.FoodBonus(); n != 0 {
			note(fmt.Sprintf("+%d food", n))
		}
		if n := bonus.GoldBonus(); n != 0 {
			note(fmt.Sprintf("+%d gold", n))
		}
		if n := bonus.PowerBonus(); n != 0 {
			note(fmt.Sprintf("+%d power", n))
		}
		if n := bonus.UnitReductionBonus(); n != 0 {
			note(fmt.Sprintf("Normal units cost %d%% less", n))
		}
	}
	if node != nil {
		feature(node.Kind.Name())
		switch {
		case node.Warped:
			note("Warped")
		case node.MeldingWizard != nil && node.GuardianSpiritMeld:
			note("Guardian Spirit")
		case node.MeldingWizard != nil:
			note("Magic Spirit")
		}
	}
	if encounter := m.GetEncounter(x, y); encounter != nil {
		switch encounter.Type {
		case maplib.EncounterTypeChaosNode, maplib.EncounterTypeNatureNode, maplib.EncounterTypeSorceryNode:
			// The matching node already identifies this site.
		default:
			feature(encounter.Type.Name())
		}
		for _, line := range encounter.GuardReport(game.Model.GetHumanPlayer()) {
			note(line)
		}
	}
	for _, city := range world.Cities {
		if city.X == x && city.Y == y && city.Plane == m.Plane {
			cityName = city.String()
			if city.ReignProvider != nil {
				owner := game.GetPlayerByBanner(city.GetBanner())
				visible := world.Fog.GetFog(x, y) == data.FogTypeVisible
				if name := cityview.ScoutOwner(game.Model.GetHumanPlayer(), owner, visible); name != "" {
					feature("Owner  ·  " + name)
				}
			}
			break
		}
	}
	yields := [3]string{tile.FoodBonus().NormalString(), surveyPercent(tile.ProductionBonus(false)), surveyPercent(trade)}

	return tileDescription{name, cityName, yields, details}
}

// Keep the highlighted square visible and clickable, even at the lower edge.
func tileSummaryRect(tile image.Rectangle, lines int) image.Rectangle {
	const margin, width = 22, 530
	h := 109 + lines*28
	box := bounds(margin, scale.HDHeight-margin-h, width, h)
	if box.Overlaps(tile) {
		box = box.Add(image.Pt(hdMapWidth-width-2*margin, 0))
	}
	return box
}

func (game *Game) drawTileSummary(screen *ebiten.Image, world *Overworld, pos image.Point, tile image.Rectangle) {
	info := game.describeTile(world, pos)
	if info.name == "" {
		return
	}
	restriction, site := game.hoverSite(pos, info.city != "", world.Fog)
	name := info.name
	if info.city != "" {
		name = info.city + "  ·  " + name
	}
	var notes []string
	for _, detail := range info.details {
		if detail.heading || len(notes) == 0 {
			notes = append(notes, detail.text)
		} else {
			notes[len(notes)-1] += "  ·  " + detail.text
		}
	}
	box := tileSummaryRect(tile, len(notes))
	fill(screen, box, color.RGBA{3, 24, 27, 239})
	frame(screen, box, brass, 2)
	x, y := box.Min.X, box.Min.Y
	label(screen, name, x+211, y+22, 25, 400, true, gold)
	label(screen, fmt.Sprintf("%d, %d", pos.X, pos.Y), x+464, y+22, 24, 103, false, celadon)
	fill(screen, bounds(x+12, y+39, 506, 1), brass)
	row := func(offset int, title, food, prod, gp string) {
		label(screen, title, x+51, y+offset, 23, 87, true, gold)
		label(screen, food, x+169, y+offset, 25, 146, false, cream)
		label(screen, "Prod. "+prod, x+322, y+offset, 25, 149, false, cream)
		label(screen, "Gold "+gp, x+457, y+offset, 25, 127, false, cream)
	}
	row(57, "Tile", "Food "+info.yields[0], info.yields[1], info.yields[2])
	if site.Enabled {
		title, population := "City", "Max pop."
		if site.Partial {
			title, population = "Partial", "Pop."
		}
		row(86, title, fmt.Sprintf("%s %d", population, site.MaximumPopulation), surveyPercent(site.ProductionBonus), surveyPercent(site.GoldBonus))
	} else {
		label(screen, "City", x+51, y+86, 23, 87, true, gold)
		label(screen, restriction, x+302, y+86, 24, 417, false, cream)
	}
	for i, note := range notes {
		label(screen, note, x+box.Dx()/2, y+115+i*28, 24, 502, false, celadon)
	}
}
