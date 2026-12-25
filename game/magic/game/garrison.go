package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"image"
	"slices"
)

// Keep the 1.31 eviction score, including the old individual Conjurer
// weight. Actual upkeep discounts the army as a whole.
func garrisonValue(p *player.Player, u units.StackUnit) int {
	mana := u.GetUpkeepMana()
	if p.Wizard.RetortEnabled(data.RetortConjurer) {
		mana -= mana / 4
	}
	cost := u.GetUpkeepGold()*p.Economy().Wages/100 + mana
	for _, e := range u.GetUpkeepEnchantments() {
		cost += e.UpkeepMana()
	}
	if u.IsHero() {
		return cost + int(u.GetHeroExperienceLevel())
	}
	return cost + int(u.GetExperienceLevel())
}

// The last entry in the original unit table wins a tie for eviction.
// Use recruitment order because a march can rearrange the stack list.
func weakestGuard(p *player.Player, roster []units.StackUnit) units.StackUnit {
	var lowest units.StackUnit
	best := 0
	for _, u := range roster {
		score := garrisonValue(p, u)
		if lowest == nil || score < best || score == best && u.RecruitmentOrder() >= lowest.RecruitmentOrder() {
			lowest, best = u, score
		}
	}
	return lowest
}

// A recruit, summon, mercenary or recalled unit can arrive in a full town.
// Count the entire square even if some troops are marching through.
func (g *Game) ResolveStackAt(x, y int, plane data.Plane) {
	for _, p := range g.Model.Players {
		for {
			roster := p.GetUnits(x, y, plane)
			if len(roster) <= data.MaxUnitsInStack {
				break
			}
			u := weakestGuard(p, roster)
			if !p.IsNeutral() {
				if exits := g.Model.FindEscapePosition(p, u); len(exits) > 0 {
					pt := exits[0]
					moveGuard(p, u, pt.X, pt.Y, plane)
					p.LiftFogSquare(pt.X, pt.Y, u.GetSightRange(), plane)
					continue
				}
			}
			p.DismissUnit(u)
			if p.IsHuman() && g.Events != nil {
				g.Events <- &GameEventNotice{Message: units.DisplayName(u) + " was dismissed. The garrison was full and no nearby square was available."}
			}
		}
	}
}

// Recall and overflow change location without waking a guard. Road and
// purification work belong to the old square. Leave other units' selection alone.
func moveGuard(p *player.Player, u units.StackUnit, x, y int, plane data.Plane) {
	p.UpdateUnitLocation(u, x, y, plane)
	u.SetBuildRoadPath(nil)
	switch u.GetBusy() {
	case units.BusyStatusPatrol, units.BusyStatusStasis:
		p.FindStackByUnit(u).SetActive(u, false)
	default:
		u.SetBusy(units.BusyStatusNone)
	}
}

// Scan from the northwest in row order. The classic north-edge clamp
// shifts the scan down a row. No transport loading during an eviction.
func (m *GameModel) FindEscapePosition(p *player.Player, u units.StackUnit) []image.Point {
	x, y, plane := u.GetX(), u.GetY(), u.GetPlane()
	world := m.GetMap(plane)
	if world == nil || world.Data == nil {
		return nil
	}
	var exits []image.Point
	for row := max(0, y-1); row < min(world.Height(), max(0, y-1)+3); row++ {
		for dx := -1; dx <= 1; dx++ {
			cx := world.WrapX(x + dx)
			if cx == x && row == y || world.GetEncounter(cx, row) != nil || world.HasOpenTower(cx, row) {
				continue
			}
			if town, _ := m.FindCity(cx, row, plane); town != nil {
				continue
			}
			if slices.ContainsFunc(m.Players, func(other *player.Player) bool { return p != other && other.FindStack(cx, row, plane) != nil }) {
				continue
			}
			group := p.GetUnits(cx, row, plane)
			if len(group) >= data.MaxUnitsInStack {
				continue
			}
			if world.GetTile(cx, row).Tile.IsWater() {
				wind := func(unit units.StackUnit) bool { return unit.HasAbility(data.AbilityWindWalking) }
				if u.IsLandWalker() && !wind(u) && !slices.ContainsFunc(group, wind) {
					continue
				}
			} else if u.IsSailing() && !u.IsFlying() {
				continue
			}
			exits = append(exits, image.Pt(cx, row))
		}
	}
	return exits
}
