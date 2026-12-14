package player

import (
	"iter"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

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
