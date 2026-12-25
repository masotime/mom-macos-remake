package game

import (
	"image"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

// Init_Outpost reserves the final slot in the 100-town table.
const maxSettlements = 99

func (m *GameModel) siteRestriction(pt image.Point, plane data.Plane, fog data.FogMap) string {
	world := m.GetMap(plane)
	if world == nil || !pt.In(image.Rect(0, 0, world.Width(), world.Height())) || fog != nil && fog.GetFog(pt.X, pt.Y) == data.FogTypeUnexplored {
		return "Unexplored"
	}
	x, y := pt.X, pt.Y
	tile := world.GetTile(x, y)
	encounter := world.GetEncounter(x, y)
	switch {
	case !tile.Tile.IsLand():
		return "Cannot build cities on water."
	case world.HasOpenTower(x, y) || encounter != nil && encounter.Type == maplib.EncounterTypePlaneTower:
		return "A tower occupies this site."
	case tile.Tile.IsMagic() || world.GetMagicNode(x, y) != nil:
		return "A node occupies this site."
	case tile.HasEncounter():
		return "Clear the encounter first."
	}
	count := 0
	for _, p := range m.Players {
		count += len(p.Cities)
		for _, c := range p.Cities {
			if c.Plane == plane && world.WrapDistance(pt, image.Pt(c.X, c.Y)) <= 3 && (fog == nil || fog.GetFog(c.X, c.Y) != data.FogTypeUnexplored) {
				return "Another city is within three squares."
			}
		}
	}
	if count >= maxSettlements {
		return "The world has reached its town limit."
	}
	return ""
}

func (m *GameModel) IsSettlableLocation(x, y int, plane data.Plane) bool {
	return m.siteRestriction(image.Pt(x, y), plane, nil) == ""
}

func (m *GameModel) FindSettlableLocations(x, y int, plane data.Plane, fog data.FogMap) []image.Point {
	var result []image.Point
	for _, tile := range m.GetMap(plane).GetContinentTiles(x, y) {
		if fog.GetFog(tile.X, tile.Y) != data.FogTypeUnexplored && m.IsSettlableLocation(tile.X, tile.Y, plane) {
			result = append(result, image.Pt(tile.X, tile.Y))
		}
	}
	return result
}

// Undeath disqualifies a founder. Other mutations, including Chaos
// Channels, do not change the race of the settlement.
func livingSettler(u units.StackUnit) bool {
	return u != nil && !u.IsUndead() && u.HasAbility(data.AbilityCreateOutpost)
}

func readySettler(u units.StackUnit) bool {
	return livingSettler(u) && u.GetBusy() == units.BusyStatusNone && u.GetMovesLeft(true).GreaterThan(fraction.Zero())
}

func (g *Game) settleStack(p *player.Player, s *player.UnitStack) {
	if s == nil {
		return
	}
	for _, u := range s.ActiveUnits() {
		if readySettler(u) && p.FindStackByUnit(u) == s {
			g.CreateOutpost(u, p)
			return
		}
	}
}
