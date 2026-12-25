package game

import (
	"fmt"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// Death Wish and Great Unsummoning inspect the fantastic flag on a
// freshly loaded combat record. The later in-battle Chaos Channels
// conversion has not happened at this point.
func globalVictim(u units.StackUnit, wish bool, roll func(int) int) bool {
	fantastic := u.GetRawUnit().Race == data.RaceFantastic || u.IsUndead() || u.HasEnchantment(data.UnitEnchantmentBlackChannels)
	if wish {
		return !fantastic && combat.FailsResistance(u, data.DeathMagic, 0, roll)
	}
	return fantastic && !u.HasEnchantment(data.UnitEnchantmentSpellLock) &&
		combat.FailsResistance(u, data.SorceryMagic, -3, roll)
}

func (g *Game) globalAttack(caster *player.Player, s spellbook.Spell, blocked func(*city.City) bool, roll func(int) int) {
	wish := s.Name == "Death Wish"
	info := g.Model.ComputeCityStackInfo()
	protected := map[*city.City]bool{}
	// A town makes one Nightshade check for its entire garrison.
	for _, c := range g.Model.AllCities() {
		protected[c] = blocked(c)
	}
	var lost []string
	for _, p := range g.Model.Players {
		if p.Defeated || (wish && p == caster) {
			continue
		}
		for _, stack := range slices.Clone(p.Stacks) {
			if stack.IsEmpty() || protected[info.FindCity(stack.X(), stack.Y(), stack.Plane())] {
				continue
			}
			x, y, z := stack.X(), stack.Y(), stack.Plane()
			for _, u := range slices.Clone(stack.Units()) {
				if globalVictim(u, wish, roll) {
					if p.IsHuman() {
						lost = append(lost, units.DisplayName(u)+" was lost.")
					}
					g.Model.spellCasualty(p, u)
				}
			}
			for _, u := range g.Model.drown(p, x, y, z) {
				if p.IsHuman() {
					lost = append(lost, units.DisplayName(u)+" was stranded at sea.")
				}
			}
		}
	}
	g.reportSpellEvents(s.DisplayName(), lost)
	g.completedMagic(caster, s)
	g.RefreshUI()
}

func (m *GameModel) shakeGarrison(p *player.Player, c *city.City, faces, hits int, roll func(int) int) []string {
	var lost []string
	var recovery spellRecovery
	for _, u := range p.GetUnits(c.X, c.Y, c.Plane) {
		if u.IsFlying() || u.HasAbility(data.AbilityNonCorporeal) || roll(faces) >= hits {
			continue
		}
		lost = append(lost, fmt.Sprintf("%s fell at %s.", units.DisplayName(u), c.Name))
		recovery.kill(p, u)
	}
	recovery.returnItems(m, p)
	return lost
}

// The spell dispatcher may return while a player is still choosing a
// target. Only trigger retribution once the spell has taken effect.
func (g *Game) completedMagic(p *player.Player, s spellbook.Spell) {
	if (s.Magic == data.ChaosMagic || s.Magic == data.DeathMagic) && g.Model.HasRivalEnchantment(p, data.EnchantmentNaturesWrath) {
		g.naturesWrath(p, dice.IntN)
	}
}

func (g *Game) naturesWrath(p *player.Player, roll func(int) int) {
	var lost []string
	for _, c := range p.GetCities() {
		names := g.Model.shakeGarrison(p, c, 100, 15, roll)
		if p.IsHuman() {
			lost = append(lost, names...)
		}
		g.stormBuildings(c, 5, roll, p.IsHuman(), &lost)
		if c.Outpost {
			if p.IsHuman() {
				lost = append(lost, "The outpost of "+c.Name+" was destroyed.")
			}
			g.Model.afterTownAttack(p, c)
		}
	}
	if p.IsHuman() {
		if len(lost) == 0 {
			lost = append(lost, "Your towns escaped harm.")
		}
		g.reportSpellEvents("Nature's Wrath", lost)
	}
}
