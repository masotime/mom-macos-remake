package game

import (
	"fmt"
	"image"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
)

// Keep the tile yields and city estimates in fixed positions so the player
// can compare sites by moving the pointer, even across a resource or node.
func drawHDSurvey(screen *ebiten.Image, game *Game, world *Overworld, selected image.Point, cityText string, buildable bool, population, production, goldBonus int) {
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

	tile := m.GetTile(x, y)
	name := tile.Name(m)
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
	label(screen, name, cx, 626, 36, width, true, gold)
	state := "Visible"
	if fog == data.FogTypeExplored {
		state = "Explored"
	}
	label(screen, fmt.Sprintf("%s   ·   %d, %d", state, x, y), cx, 670, 27, width, false, celadon)

	percent := func(value int) string {
		if value == 0 {
			return "0%"
		}
		return fmt.Sprintf("%+d%%", value)
	}
	yields := [3]string{tile.FoodBonus().NormalString(), percent(tile.ProductionBonus(false)), percent(tile.GoldBonus(m))}
	for i, title := range []string{"Food", "Production", "Gold"} {
		col := cx + (i-1)*128
		label(screen, title, col, 722, 26, 120, false, cream)
		label(screen, yields[i], col, 763, 34, 120, false, celadon)
	}

	// The site can be known before the player has scouted its defenders.
	type line struct {
		text    string
		heading bool
	}
	var details []line
	feature := func(s string) { details = append(details, line{s, true}) }
	note := func(s string) { details = append(details, line{s, false}) }
	if tile.Corrupted() {
		feature("Corruption")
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
		switch {
		case !encounter.ExploredBy.Contains(game.Model.GetHumanPlayer()):
			note("Unexplored")
		case len(encounter.Units) == 0:
			note("Empty")
		default:
			note(encounter.Units[0].Name)
		}
	}
	for _, city := range world.Cities {
		if city.X == x && city.Y == y {
			feature(city.String())
			break
		}
	}
	if len(details) == 0 {
		note("No special resources")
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
	if !buildable {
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
	values := [3]string{fmt.Sprint(population), percent(production), percent(goldBonus)}
	for i, title := range []string{"Maximum population", "Production bonus", "Gold bonus"} {
		row := 1100 + i*54
		label(screen, title, cx-54, row, 29, 244, false, cream)
		label(screen, values[i], cx+127, row, 32, 105, false, celadon)
	}
}
