package player

import (
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"slices"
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
	if s == nil || s.IsEmpty() || !p.IsVisible(s.X(), s.Y(), s.Plane()) {
		return nil
	}
	return s.EnemyView()
}
