package game

import (
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/game/magic/unitview"
)

func previewCancellation(u units.StackUnit, e data.UnitEnchantment) units.StackUnit {
	var after units.StackUnit
	switch v := u.(type) {
	case *hero.Hero:
		copy, base := *v, *v.OverworldUnit
		base.Enchantments = slices.Clone(base.Enchantments)
		copy.OverworldUnit = &base
		copy.SetParent(&copy)
		after = &copy
	case *units.OverworldUnit:
		copy := *v
		copy.Enchantments = slices.Clone(copy.Enchantments)
		copy.SetParent(&copy)
		after = &copy
	default:
		return u
	}
	after.RemoveEnchantment(e)
	return after
}

func (g *Game) passengerSafety(u units.StackUnit, refresh func()) unitview.CardSafety {
	p := g.GetPlayerByBanner(u.GetBanner())
	x, y, z := u.GetX(), u.GetY(), u.GetPlane()
	w := g.GetMap(z)
	if p == nil || w == nil || w.Data == nil || !w.IsWater(x, y) {
		return unitview.CardSafety{}
	}
	return unitview.CardSafety{
		Risk: func(e data.UnitEnchantment) int {
			roster := p.GetUnits(x, y, z)
			i := slices.Index(roster, u)
			if i < 0 {
				return 0
			}
			if e == data.UnitEnchantmentNone {
				roster = slices.Delete(roster, i, i+1)
			} else {
				roster[i] = previewCancellation(u, e)
			}
			return len(player.MakeUnitStackFromUnits(roster).Stranded())
		},
		Resolve: func() bool {
			lost := 0
			if s := p.ArmyAt(x, y, z); s != nil {
				for _, passenger := range s.Stranded() {
					p.DismissUnit(passenger)
					lost++
				}
			}
			p.UpdateFogVisibility()
			if refresh != nil {
				refresh()
			}
			return lost > 0
		},
	}
}
