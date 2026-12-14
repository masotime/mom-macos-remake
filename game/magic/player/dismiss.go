package player

import (
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// Voluntary dismissal and eviction are distinct from battle death or a
// change of owner. Classic saves a nonnegative rank, discards the hero's
// possessions and creates a fresh troop record at the next hiring.
func (p *Player) DismissUnit(u units.StackUnit) {
	h, ok := u.(*hero.Hero)
	if !ok || h.Status != hero.StatusEmployed || p.FindStackByUnit(u) == nil {
		p.RemoveUnit(u)
		return
	}
	rank := min(units.ExperienceGrandLord, units.GetHeroExperienceLevel(h.GetExperience(), false, false))
	p.RemoveUnit(h)
	clear(h.Equipment[:])
	h.OverworldUnit = units.MakeOverworldUnit(h.GetRawUnit(), h.GetX(), h.GetY(), h.GetPlane())
	h.SetParent(h)
	h.AddExperience(rank.ExperienceRequired(false, false))
}
