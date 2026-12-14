package game

import (
	"image"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// The last army to enter controls the passage for mercenary and AI
// decisions. It takes a garrison to actually deny passage to a rival.
func (m *GameModel) visitTower(p *player.Player, s *player.UnitStack) {
	if s == nil || s.IsEmpty() || !m.SharedTower(s.X(), s.Y()) {
		return
	}
	owner := p.GetBanner()
	for _, z := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		if w := m.GetMap(z); w != nil {
			if tower := w.OpenTower(s.X(), s.Y()); tower != nil {
				tower.Owner = &owner
				p.LiftFogSquare(s.X(), s.Y(), s.GetSightRange(), z)
			}
		}
	}
}

func (m *GameModel) openPassage(x, y int) bool {
	return m.ArcanusMap != nil && m.ArcanusMap.HasOpenTower(x, y) && m.MyrrorMap != nil && m.MyrrorMap.HasOpenTower(x, y) && !m.HasEnchantment(data.EnchantmentPlanarSeal)
}

// A seal can leave unrelated armies on the two sides of a tower. When
// it ends, wait for room before sharing. Never mix banners or overflow
// the nine places just because the spell expired.
func (m *GameModel) SharedTower(x, y int) bool {
	if !m.openPassage(x, y) {
		return false
	}
	var holder *player.Player
	size := 0
	for _, p := range m.Players {
		for _, s := range p.Stacks {
			if s.IsEmpty() || s.X() != x || s.Y() != y {
				continue
			}
			size += s.Size()
			if (holder != nil && holder != p) || size > data.MaxUnitsInStack {
				return false
			}
			holder = p
		}
	}
	return true
}

func (m *GameModel) RefreshTowerSight() {
	for _, p := range m.Players {
		for _, s := range p.Stacks {
			if !s.IsEmpty() && m.GetMap(s.Plane()) != nil && m.GetMap(s.Plane()).HasOpenTower(s.X(), s.Y()) {
				p.UpdateFogVisibility()
				break
			}
		}
	}
}

// AI_Shift_Off_Home_Plane runs once, before assigning field duties.
// It tests the whole source square, including specialists. It never
// spends a movement point or shuttles the stack back on a second pass.
func (g *Game) shiftRivalArmies(p *player.Player) {
	home := p.FindFortressCity()
	if home == nil || g.Model.HasEnchantment(data.EnchantmentPlanarSeal) {
		return
	}
	src, dst := home.Plane, home.Plane.Opposite()
	world := g.GetMap(dst)
	if world == nil {
		return
	}
	var places []image.Point
	for _, s := range p.Stacks {
		if s.IsEmpty() || s.Plane() != src {
			continue
		}
		x, y := s.X(), s.Y()
		c := p.FindCity(x, y, src)
		if g.GetMap(src).HasOpenTower(x, y) || c != nil && c.HasEnchantment(data.CityEnchantmentAstralGate) {
			places = append(places, image.Pt(x, y))
		}
	}
	for _, pt := range places {
		x, y := pt.X, pt.Y
		groups := p.RegisteredAt(x, y, src)
		if len(groups) == 0 {
			continue
		}
		party := player.CombinedArmy(groups)
		// The DOS source test is strict. A full group cannot shift in
		// this pass, though a group of eight can join one across the way.
		if party.Size() >= data.MaxUnitsInStack || !g.rivalLanding(p, party, dst) {
			continue
		}
		for _, other := range groups[1:] {
			p.MergeStacks(groups[0], other)
		}
		g.crossPlanes(groups[0], p)
	}
}

func (g *Game) rivalLanding(p *player.Player, s *player.UnitStack, dst data.Plane) bool {
	x, y := s.X(), s.Y()
	world := g.GetMap(dst)
	if city, _ := g.Model.FindCity(x, y, dst); city != nil || world.GetEncounter(x, y) != nil {
		return false
	}
	for _, other := range g.Model.GetEnemies(p) {
		if other.FindStack(x, y, dst) != nil {
			return false
		}
	}
	there := p.RegisteredAt(x, y, dst)
	count := s.Size()
	wind := false
	for _, group := range there {
		count += group.Size()
		for _, u := range group.Units() {
			wind = wind || u.HasAbility(data.AbilityWindWalking)
		}
	}
	if count > data.MaxUnitsInStack {
		return false
	}
	tile := world.GetTile(x, y)
	if !tile.Valid() {
		return false
	}
	swimmers := true
	for _, u := range s.Units() {
		if u.GetBusy() == units.BusyStatusStasis {
			return false
		}
		if tile.Tile.IsLand() && u.IsSailing() && !u.IsFlying() {
			return false
		}
		wind = wind || u.HasAbility(data.AbilityWindWalking)
		// The AI's water check does not include incorporeality or cargo capacity.
		swimmers = swimmers && (u.IsFlying() || u.IsSwimmer() && !u.IsSailing() || u.HasEnchantment(data.UnitEnchantmentWaterWalking))
	}
	return !tile.Tile.IsWater() || wind || swimmers
}
