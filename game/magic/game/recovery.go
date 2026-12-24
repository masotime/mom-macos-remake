package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

func applyStasis(s *player.UnitStack) {
	s.CurrentPath = nil
	s.SetBuildRoadPath(nil)
	for _, u := range s.Units() {
		u.SetBusy(units.BusyStatusStasis)
		u.SetWorkTurns(1)
		u.SetMovesLeft(true, fraction.Zero())
		s.SetActive(u, false)
	}
}

func advanceStasis(u units.StackUnit, roll func(int) int) {
	if u.GetBusy() != units.BusyStatusStasis {
		return
	}
	if u.WorkTurns() > 0 {
		u.SetWorkTurns(u.WorkTurns() - 1)
	} else if roll(10)+1 <= combat.GetResistanceFor(u, data.SorceryMagic)-5 {
		u.SetBusy(units.BusyStatusNone)
		return
	}
	u.SetMovesLeft(true, fraction.Zero())
}

func recoverHits(u units.StackUnit, divisor int, healer bool, roll func(int) int) {
	if u.IsUndead() || u.GetRealm() == data.DeathMagic || u.GetHealth() <= 0 || u.GetHealth() >= u.GetMaxHealth() {
		return
	}
	hits := u.GetMaxHealth()
	amount := hits / divisor
	if rem := hits % divisor; rem > 0 && roll(divisor) < rem {
		amount++
	}
	if healer {
		amount += hits / 5
	}
	u.AdjustHealth(amount)
}

// These unit effects precede the Time Stop test for experience and
// ordinary healing. Resolve Stasis against the pre-promotion resistance.
func unitMagic(u units.StackUnit, herbs bool, roll func(int) int) {
	if herbs {
		recoverHits(u, 1, false, roll)
	}
	advanceStasis(u, roll)
}

// The two passes matter. Heroes gain their monthly point before the army
// checks for the best Armsmaster. A temporary split on one tile does not
// isolate the other soldiers from that training or from the Healer.
func (game *Game) advanceTroops(p *player.Player, roll func(int) int) {
	roster := recruitmentList(p)
	position := func(u units.StackUnit) data.PlanePoint {
		return data.PlanePoint{X: u.GetX(), Y: u.GetY(), Plane: u.GetPlane()}
	}
	training := make(map[data.PlanePoint]int)
	firstHealer := make(map[data.PlanePoint]int)
	herbs := p.HasEnchantment(data.EnchantmentHerbMastery)
	for i, u := range roster {
		unitMagic(u, herbs, roll)
		if !u.IsUndead() && u.GetRawUnit().Race != data.RaceFantastic {
			game.AddExperience(p, u, 1)
		}
		pt := position(u)
		if h, ok := u.(*hero.Hero); ok {
			training[pt] = max(training[pt], h.GetAbilityExperienceBonus())
		}
		if _, seen := firstHealer[pt]; !seen && u.HasAbility(data.AbilityHealer) {
			firstHealer[pt] = i
		}
	}
	for i, u := range roster {
		pt := position(u)
		if bonus := training[pt]; bonus > 0 && !u.IsHero() && !u.IsUndead() && u.GetRawUnit().Race != data.RaceFantastic {
			game.AddExperience(p, u, bonus)
		}
		divisor := 20
		if c := p.FindCity(pt.X, pt.Y, pt.Plane); c != nil {
			divisor = 10
			if c.Buildings.Contains(building.BuildingAnimistsGuild) {
				divisor = 6
			}
		}
		healer, hasHealer := firstHealer[pt]
		// In 1.31, after a Healer processes a tile, its "already healed"
		// marker doubles as the natural recovery divisor of later units.
		if hasHealer && i > healer {
			divisor = 66
		}
		recoverHits(u, divisor, hasHealer, roll)
	}
	refreshMoves(p)
}

func refreshMoves(p *player.Player) {
	for u := range p.Units() {
		if u.GetBusy() != units.BusyStatusStasis {
			u.ResetMoves()
		}
	}
	for _, s := range p.Stacks {
		s.EnableMovers()
	}
}

// Some AI orders describe an entire army. A successful resistance roll
// by a single member must not release the rest of a mixed group.
func separateFrozenUnits(m *GameModel, p *player.Player, s *player.UnitStack) bool {
	var held []units.StackUnit
	for _, u := range s.Units() {
		if u.GetBusy() == units.BusyStatusStasis {
			held = append(held, u)
		}
	}
	if len(held) == s.Size() {
		return false
	}
	if len(held) > 0 {
		tile := m.GetMap(s.Plane()).GetTile(s.X(), s.Y())
		if tile.Tile.IsWater() && len(player.MakeUnitStackFromUnits(held).Stranded()) > 0 {
			return false
		}
		s.RemoveUnits(held)
		frozen := player.MakeUnitStackFromUnits(held)
		frozen.EnableMovers()
		p.AddStack(frozen)
	}
	return true
}

// The last AI pass in 1.31 abandons troops in either phase of Stasis
// based on the unmodified troop record. The human never runs this pass.
func (m *GameModel) releaseFrozenRivals() {
	if m.GetAggressiveAI() {
		return
	}
	for _, p := range m.Players {
		if p.IsHuman() || p.Defeated || p.Skip {
			continue
		}
		for _, u := range recruitmentList(p) {
			if u.GetBusy() != units.BusyStatusStasis || u.GetRawUnit().Resistance >= 7 {
				continue
			}
			if s := p.FindStackByUnit(u); s != nil {
				m.spellCasualty(p, u)
				m.drown(p, u.GetX(), u.GetY(), u.GetPlane())
			}
		}
	}
}
