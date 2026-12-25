package player

import (
	"iter"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// RememberTown keeps the rival's exploration filter in sync with the
// town report. This grants no live sight, garrison inspection or contact.
// The human has separate terrain reveals for movement and Awareness.
func (p *Player) RememberTown(c *city.City) {
	c.ReportTo(p.GetBanner())
	if p.IsAI() {
		p.ExploreFogSquare(c.X, c.Y, 0, c.Plane)
	}
}

func (p *Player) KnowsTown(c *city.City) bool {
	return p.IsTileExplored(c.X, c.Y, c.Plane) && (p.IsHuman() || c.KnownTo(p.GetBanner()))
}

// EnemyView is for observations, never for resolving collisions, battle,
// or area effects. Those still use the entire stack on the actual square.
func (s *UnitStack) EnemyView() *UnitStack {
	if s == nil || len(s.units) == 0 {
		return nil
	}
	if !slices.ContainsFunc(s.units, units.StackUnit.IsInvisible) {
		return s
	}
	visible := slices.DeleteFunc(slices.Clone(s.units), units.StackUnit.IsInvisible)
	if len(visible) == 0 {
		return nil
	}
	out := MakeUnitStackFromUnits(visible)
	out.SetOffset(s.offsetX, s.offsetY)
	return out
}

// ObserveEnemy also checks current vision. Remembering a location is
// sufficient to see its terrain, but never its current garrison.
func (p *Player) ObserveEnemy(s *UnitStack) *UnitStack {
	if s == nil || s.IsEmpty() {
		return nil
	}
	if seen := p.ObserveEnemyOn(s, s.Plane()); seen != nil {
		return seen
	}
	return p.ObserveEnemyOn(s, s.Plane().Opposite())
}

// Only sight on the displayed plane reveals a guard on that map.
func (p *Player) ObserveEnemyOn(s *UnitStack, z data.Plane) *UnitStack {
	if !p.PresentOn(s, z) || !p.IsVisible(s.X(), s.Y(), z) {
		return nil
	}
	return s.EnemyView()
}

// ObservedPositions reports threats by map square. A tower garrison
// can block both roads. Use Units instead for costs and casualties.
func (p *Player) ObservedPositions(other *Player) iter.Seq2[*UnitStack, data.Plane] {
	return func(yield func(*UnitStack, data.Plane) bool) {
		for _, s := range other.Stacks {
			if s == nil || s.IsEmpty() {
				continue
			}
			for _, z := range [...]data.Plane{s.Plane(), s.Plane().Opposite()} {
				if seen := p.ObserveEnemyOn(s, z); seen != nil && !yield(seen, z) {
					return
				}
			}
		}
	}
}

// MakesContact reports whether this observer can introduce the pair. The
// human map uses live sight. Rival scouts introduce computer players to
// each other, but cannot announce themselves by seeing the human's city.
func (p *Player) MakesContact(other *Player) bool {
	if p == nil || other == nil || p == other {
		return false
	}
	nature := p.GlobalEnchantments != nil && p.HasEnchantment(data.EnchantmentNatureAwareness)
	if p.IsHuman() {
		return nature || p.CanSeePlayer(other)
	}
	if nature {
		for _, s := range other.Stacks {
			if s.EnemyView() != nil {
				return true
			}
		}
	}
	if other.IsHuman() {
		return false
	}
	for _, scout := range p.Stacks {
		if scout.IsEmpty() {
			continue
		}
		r := scout.GetSightRange()
		w := len(p.GetFog(scout.Plane()))
		if r <= 0 || w == 0 {
			continue
		}
		sx, sy := scout.X(), scout.Y()
		near := func(x, y, radius int) bool {
			dx := max(x, sx) - min(x, sx)
			return min(dx, w-dx) <= radius && max(y, sy)-min(y, sy) <= radius
		}
		for _, c := range other.Cities {
			if near(c.X, c.Y, max(3, r)) && p.PresentOn(scout, c.Plane) {
				return true
			}
		}
		for _, target := range other.Stacks {
			if !target.IsEmpty() && near(target.X(), target.Y(), r) &&
				(other.PresentOn(target, scout.Plane()) || p.PresentOn(scout, target.Plane())) && target.EnemyView() != nil {
				return true
			}
		}
	}
	return false
}
