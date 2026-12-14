package ai

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
)

// The world supplies opponents in player order. The first hostile opponent
// has an extra half chance, even if the human isn't in the list.
func hostileWizards(p *player.Player, others []*player.Player) []*player.Player {
	var foes []*player.Player
	for _, other := range others {
		if other == p || other.Defeated || other.IsNeutral() || other.ProtectedFrom(p) {
			continue
		}
		if r, ok := p.GetDiplomaticRelation(other); ok && (r.Hostility >= player.HostilityWarlike || r.Treaty == data.TreatyWar) && r.PeaceCounter == 0 {
			foes = append(foes, other)
		}
	}
	return foes
}

func WizardTarget(p *player.Player, others []*player.Player, roll func(int) int) *player.Player {
	foes := hostileWizards(p, others)
	if len(foes) == 0 {
		return nil
	}
	victim := foes[0]
	if roll(2) != 0 {
		victim = foes[roll(len(foes))]
	}
	// In 1.31 all four wizard attacks go through Spell Blast's eligibility check.
	if !victim.CastingSpell.Valid() || victim.SpellBlastPrice(true) > p.Mana-50 {
		return nil
	}
	return victim
}

// In the original secondary search Nature starts as the incumbent even
// when it is primary. This matters when another shelf has fewer books.
func spellRealms(p *player.Player) (data.MagicType, data.MagicType) {
	first := player.PrimaryRealm(p.Wizard)
	second := data.NatureMagic
	for _, r := range []data.MagicType{data.SorceryMagic, data.ChaosMagic, data.LifeMagic, data.DeathMagic} {
		if first != r && p.Wizard.MagicLevel(r) > p.Wizard.MagicLevel(second) {
			second = r
		}
	}
	if p.Wizard.MagicLevel(second) == 0 {
		second = first
	}
	return first, second
}

// Original slot order is the tie breaker. Only scores above zero win.
// The 1.31 signed byte comparison rejects weights 200 and 250 as negative.
var globalPriorities = []struct {
	effect data.Enchantment
	score  int
}{
	{data.EnchantmentEternalNight, 50}, {data.EnchantmentEvilOmens, 0}, {data.EnchantmentZombieMastery, 50},
	{data.EnchantmentAuraOfMajesty, 20}, {data.EnchantmentWindMastery, 15}, {data.EnchantmentSuppressMagic, 0},
	{data.EnchantmentTimeStop, 10}, {data.EnchantmentNatureAwareness, 10}, {data.EnchantmentNaturesWrath, 0},
	{data.EnchantmentHerbMastery, 50}, {data.EnchantmentChaosSurge, 100}, {data.EnchantmentDoomMastery, 50},
	{data.EnchantmentGreatWasting, 20}, {data.EnchantmentMeteorStorm, 30}, {data.EnchantmentArmageddon, 40},
	{data.EnchantmentTranquility, 0}, {data.EnchantmentLifeForce, 0}, {data.EnchantmentCrusade, 20},
	{data.EnchantmentJustCause, 15}, {data.EnchantmentHolyArms, 30}, {data.EnchantmentPlanarSeal, 10},
	{data.EnchantmentCharmOfLife, 60}, {data.EnchantmentDetectMagic, 1}, {data.EnchantmentAwareness, 1},
}

func GlobalTarget(p *player.Player, others []*player.Player, binding bool) (*player.Player, data.Enchantment) {
	first, second := spellRealms(p)
	has := func(r data.MagicType) bool { return r == first || r == second }
	var target *player.Player
	effect := data.EnchantmentNone
	best := 0
	for _, other := range others {
		if other == p || other.Defeated || other.IsNeutral() {
			continue
		}
		for _, choice := range globalPriorities {
			e, score := choice.effect, choice.score
			if !other.HasEnchantment(e) {
				continue
			}
			if binding {
				switch e {
				case data.EnchantmentEternalNight:
					score = 100
					if has(data.DeathMagic) {
						score = 30
					}
				case data.EnchantmentChaosSurge:
					if has(data.ChaosMagic) {
						score = 30
					}
				case data.EnchantmentEvilOmens:
					score = 10
				case data.EnchantmentSuppressMagic:
					score = 100
				case data.EnchantmentNaturesWrath, data.EnchantmentHerbMastery:
					score = 20
				case data.EnchantmentTranquility, data.EnchantmentLifeForce:
					score = 30
				}
			} else if e == data.EnchantmentEternalNight && has(data.LifeMagic) ||
				e == data.EnchantmentHerbMastery && first == data.DeathMagic ||
				e == data.EnchantmentChaosSurge && has(data.ChaosMagic) {
				score = 0
			}
			if score > best {
				target, effect, best = other, e, score
			}
		}
	}
	return target, effect
}
