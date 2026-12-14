package ai

import (
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"image"
)

func CureTarget(p *player.Player) *player.UnitStack {
	damage := 0
	var target *player.UnitStack
	for _, stack := range p.Stacks {
		for _, u := range stack.Units() {
			if u.GetDamage() > damage && !u.IsUndead() && u.GetRealm() != data.DeathMagic {
				damage, target = u.GetDamage(), stack
			}
		}
	}
	return target
}

// The computer's attack routine has a shorter range than some sources
// of sight. Use a visible view for scoring, then hit the whole square.
func armyInRange(p *player.Player, world player.AIServices, s *player.UnitStack) bool {
	m := world.GetMap(s.Plane())
	if m == nil {
		return false
	}
	pos := image.Pt(s.X(), s.Y())
	for _, c := range p.Cities {
		if c.Plane != s.Plane() {
			continue
		}
		radius := 2
		if c.HasWall() {
			radius = 3
		}
		if c.Buildings.Contains(building.BuildingOracle) {
			radius = 5
		}
		if m.WrapDistance(pos, image.Pt(c.X, c.Y)) <= radius {
			return true
		}
	}
	for _, ours := range p.Stacks {
		if !ours.IsEmpty() && ours.Plane() == s.Plane() && m.WrapDistance(pos, image.Pt(ours.X(), ours.Y())) <= 2 {
			return true
		}
	}
	return false
}

func EnemyArmy(p *player.Player, world player.AIServices, stasis bool) *player.UnitStack {
	others := world.GetEnemies(p)
	foes := hostileWizards(p, others)
	for _, other := range others {
		if other.IsNeutral() {
			foes = append(foes, other)
		}
	}
	var target *player.UnitStack
	best := 0
	for _, other := range foes {
		for _, s := range other.Stacks {
			visible := p.ObserveEnemy(s)
			if visible == nil || !armyInRange(p, world, s) {
				continue
			}
			if stasis {
				active := false
				for _, u := range visible.Units() {
					active = active || u.GetBusy() != units.BusyStatusStasis
				}
				if !active {
					continue
				}
			}
			if score := stackCombatStrength(visible); score > best {
				best, target = score, s
			}
		}
	}
	return target
}
