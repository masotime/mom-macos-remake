package combat

import (
	"math/rand/v2"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// Strength and effective hits use different scales. Keep them separate until
// the final surviving fraction is converted back to real damage.
func effectiveHits(hp, defense int) int {
	if defense < 4 {
		return 3 * hp * (5 + max(0, defense)) / 10
	}
	d := defense - 2
	return 3 * hp * (d * d / 2)
}

func threat(power, figures, scale int) int {
	switch power {
	case 1:
		return scale * figures * 2 / 7
	case 2:
		return scale * figures * 2 / 3
	case 3:
		return scale * figures * 4 / 3
	}
	return scale * figures * max(0, power-2)
}

// The active item slot matters. A bow's special attacks do not transfer
// to the wielder's melee attack. Jewellery applies to both.
func (u *ArmyUnit) attackItem(ability data.ItemAbility, ranged bool) bool {
	for _, it := range u.GetArtifacts() {
		if it == nil || !it.HasItemAbility(ability) {
			continue
		}
		switch it.Type {
		case artifact.ArtifactTypeMisc:
			return true
		case artifact.ArtifactTypeSword, artifact.ArtifactTypeAxe, artifact.ArtifactTypeMace:
			if !ranged {
				return true
			}
		case artifact.ArtifactTypeBow:
			if ranged && u.GetRangedAttackDamageType() == units.DamageRangedPhysical {
				return true
			}
		case artifact.ArtifactTypeStaff, artifact.ArtifactTypeWand:
			if ranged && u.GetRangedAttackDamageType() == units.DamageRangedMagical {
				return true
			}
		}
	}
	return false
}

func (u *ArmyUnit) strategicStrength(ranged bool) int {
	n := u.Figures()
	power := u.GetMeleeAttackPower()
	if ranged {
		power = u.GetRangedAttackPower()
	}
	if power <= 0 || n == 0 {
		return 0
	}
	total := threat(power, n, 20)
	gazes := 0
	if !ranged {
		extra := 0
		for _, a := range []data.AbilityType{data.AbilityThrown, data.AbilityFireBreath, data.AbilityLightningBreath, data.AbilityStoningGaze, data.AbilityDeathGaze, data.AbilityDoomGaze} {
			if u.HasAbility(a) {
				extra = max(extra, int(u.GetAbilityValue(a)))
				if a == data.AbilityStoningGaze || a == data.AbilityDeathGaze || a == data.AbilityDoomGaze {
					gazes++
				}
			}
		}
		total += threat(extra, n, 30)
	}
	item := func(a data.ItemAbility) bool { return u.attackItem(a, ranged) }
	has := func(a data.AbilityType, from data.ItemAbility) bool {
		if item(from) {
			return true
		}
		if !u.Unit.HasItemAbility(from) {
			return u.HasAbility(a)
		}
		raw := u.Unit.GetRawUnit()
		return raw.HasAbility(a)
	}
	if item(data.ItemAbilityChaos) {
		total *= 2
	} else if has(data.AbilityArmorPiercing, data.ItemAbilityLightning) {
		total = total * 5 / 4
	}
	for _, active := range []bool{u.HasAbility(data.AbilityPoisonTouch), u.HasAbility(data.AbilityLifeSteal) || item(data.ItemAbilityVampiric), item(data.ItemAbilityDestruction), has(data.AbilityStoningTouch, data.ItemAbilityStoning), u.HasAbility(data.AbilityDeathTouch) || item(data.ItemAbilityDeath)} {
		if active {
			total += n * 60
		}
	}
	if has(data.AbilityIllusion, data.ItemAbilityPhantasmal) {
		total *= 5
	}
	if !ranged && u.HasAbility(data.AbilityFirstStrike) {
		total = total * 5 / 4
	}
	if u.HasEnchantment(data.UnitEnchantmentEldritchWeapon) {
		total = total * 5 / 4
	}
	if gazes > 0 {
		total += 300
	}
	if gazes > 1 {
		total += 900
	}
	return total
}

type strategicSide struct {
	army                              *Army
	raw, initial, hits, melee, ranged int
	skill, cast, attack, boost, heal  int
	defending                         bool
}

func strategicArmy(army *Army, node data.MagicType, defending, computerBattle bool) *strategicSide {
	s := &strategicSide{army: army, defending: defending}
	for _, u := range army.units {
		s.raw += u.GetHealth()
		s.hits += effectiveHits(u.GetHealth(), u.GetDefense())
		s.melee += u.strategicStrength(false)
		s.ranged += u.strategicStrength(true)
	}
	w := army.Player.GetWizard()
	if w != nil && w.Banner != data.BannerBrown {
		s.skill = army.availableSkill()
		s.cast = min(army.ManaPool/3, s.skill)
		if s.skill >= 10 {
			// Later realms overwrite just the components they supply.
			books := func(realm data.MagicType) int {
				if !defending && node != data.MagicNone && node != realm {
					return 0
				}
				return w.MagicLevel(realm)
			}
			if n := books(data.NatureMagic); n > 0 {
				s.attack, s.boost, s.heal = n*50, n*10, n*25
			}
			if n := books(data.SorceryMagic); n > 0 {
				s.attack, s.heal = n*75, n*25
			}
			if n := books(data.ChaosMagic); n > 0 {
				s.attack, s.boost = n*100, n*30
			}
			if n := books(data.LifeMagic); n > 0 {
				s.boost, s.heal = n*15, n*40
			}
			if n := books(data.DeathMagic); n > 0 {
				s.attack, s.heal = n*75, n*15
			}
			s.attack /= 10
			s.boost /= 10
			s.heal /= 20
		}
		if computerBattle {
			for _, v := range []*int{&s.hits, &s.melee, &s.ranged, &s.attack, &s.boost, &s.heal} {
				*v += *v / 2
			}
		}
	}
	s.initial = s.hits
	return s
}

func (s *strategicSide) strike(ranged bool, roll func(int) int) int {
	strength := s.melee
	if ranged {
		strength = s.ranged
	}
	if s.skill > 10 && s.cast > 0 {
		// In 1.31 the defender overwrites the direct attack component,
		// and the melee phase uses the ranged boost as its healing rate.
		if !s.defending {
			strength += s.attack * s.cast / 5
		}
		boost := s.boost * s.cast / 5
		strength += s.ranged * boost / 100
		cost := s.cast * s.army.Range.Numerator / s.army.Range.Denominator
		s.army.Player.UseMana(cost)
		if ranged {
			s.hits += s.heal * s.cast / 5
			s.heal /= 2
			s.skill -= s.cast
			s.cast = min(s.cast, s.skill)
		} else {
			s.hits += boost
			s.skill -= s.cast / 2
			s.cast = min(s.cast, s.skill/2)
		}
	}
	return strength * (1 + roll(10)) / 100
}

func (s *strategicSide) take(damage int, ranged bool) {
	if damage >= s.hits {
		s.melee, s.ranged, s.hits = 0, 0, 0
		return
	}
	if ranged {
		s.ranged -= s.ranged * damage / s.hits
	}
	s.melee -= s.melee * damage / s.hits
	s.hits -= damage
}

func (s *strategicSide) losses(m *CombatModel, won bool, roll func(int) int) {
	if !won {
		for _, u := range slices.Clone(s.army.units) {
			u.TakeDamage(u.GetHealth(), DamageNormal)
			m.doKillUnit(u)
		}
		return
	}
	if s.initial <= 0 {
		return
	}
	remaining := s.raw - s.raw*(100*s.hits/s.initial)/100
	// Keep hitting the chosen unit until it dies. Excess damage in
	// the last three-hit packet never spills into the next unit.
	for remaining > 0 && len(s.army.units) > 0 {
		weight := 0
		for _, u := range s.army.units {
			weight += max(1, 30-u.GetDefense())
		}
		pick := roll(weight)
		for _, u := range s.army.units {
			pick -= max(1, 30-u.GetDefense())
			if pick >= 0 {
				continue
			}
			for remaining > 0 && u.GetHealth() > 0 {
				u.TakeDamage(3, DamageNormal)
				remaining -= 3
			}
			if u.GetHealth() <= 0 {
				m.doKillUnit(u)
			}
			break
		}
	}
}

// ResolveStrategic uses the deployed armies and existing battlefield bonuses.
// FinishCombat handles regeneration and removal just as in a tactical battle.
func (m *CombatModel) ResolveStrategic() CombatState {
	return m.resolveStrategic(rand.IntN)
}

func (m *CombatModel) resolveStrategic(roll func(int) int) CombatState {
	computers := !m.AttackingArmy.Player.IsHuman() && !m.DefendingArmy.Player.IsHuman()
	a := strategicArmy(m.AttackingArmy, m.Zone.GetMagic(), false, computers)
	d := strategicArmy(m.DefendingArmy, m.Zone.GetMagic(), true, computers)
	exchange := func(ranged bool) {
		hitD, hitA := a.strike(ranged, roll), d.strike(ranged, roll)
		a.take(hitA, ranged)
		d.take(hitD, ranged)
	}
	for i := 0; i < 3 && (a.ranged > 10 || d.ranged > 10) && a.hits > 0 && d.hits > 0; i++ {
		exchange(true)
	}
	for a.melee > 10 && d.melee > 10 {
		exchange(false)
	}
	// DOS reads an uninitialised winner if neither force survives.
	// Leave the tile uncaptured and record both losses explicitly.
	state := CombatStateMutualLoss
	switch {
	case a.melee > 10:
		state = CombatStateAttackerWin
	case d.melee > 10:
		state = CombatStateDefenderWin
	}
	a.losses(m, state == CombatStateAttackerWin, roll)
	d.losses(m, state == CombatStateDefenderWin, roll)
	m.FinishCombat(state)
	return state
}
