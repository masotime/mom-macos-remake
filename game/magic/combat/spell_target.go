package combat

import (
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func starFiresTarget(u *ArmyUnit) bool {
	realm := u.GetRealm()
	return u.hasFantasticRace() && (realm == data.DeathMagic || realm == data.ChaosMagic)
}

func (m *CombatModel) alreadyEnchanted(team Team, spell spellbook.Spell) bool {
	for e := data.CombatEnchantmentHighPrayer; e <= data.CombatEnchantmentWrack; e++ {
		if e.Name() == spell.Name {
			return m.IsEnchantmentActive(e, team)
		}
	}
	return false
}

// The manual spellbook rejects impossible choices before either side
// spends mana or Counter Magic. AI proposals have their own eligibility test.
func (m *CombatModel) manualSpellWarning(a *Army, spell spellbook.Spell) string {
	if a.IsAI() {
		return ""
	}
	target := m.GetTeamForArmy(a)
	switch spell.Name {
	case "Raise Dead", "Animate Dead":
		if len(m.deadTargets(a, spell.Name == "Animate Dead")) == 0 {
			return "There are no eligible units to revive."
		}
		return ""
	}
	if m.alreadyEnchanted(target, spell) {
		return "That combat enchantment is already in effect."
	}

	// DOS also counts inactive slots here. The picker still only offers
	// live units. Check control rather than the original army for Confusion.
	matches := func(u *ArmyUnit) bool { return !u.hasFantasticRace() }
	var message string
	switch {
	case spell.Name == "Star Fires":
		target = oppositeTeam(target)
		matches = starFiresTarget
		message = "Star Fires needs an enemy Chaos or Death creature."
	case spell.SpellType == 15:
		message = "No friendly normal units for " + spell.DisplayName() + "."
	case spell.SpellType == 16:
		target = oppositeTeam(target)
		message = "No enemy normal units for " + spell.DisplayName() + "."
	default:
		return ""
	}
	eligible := func(u *ArmyUnit) bool { return u.controller() == target && matches(u) }
	for _, side := range []*Army{m.AttackingArmy, m.DefendingArmy} {
		if side != nil && (slices.ContainsFunc(side.deployed, eligible) || slices.ContainsFunc(side.units, eligible)) {
			return ""
		}
	}
	return message
}

func (u *ArmyUnit) battleValue() int {
	n := effectiveHits(u.GetHealth(), u.GetDefense()) + u.strategicStrength(false)
	if u.CanRangeAttack() {
		n += u.strategicStrength(true)
	}
	return n
}

// The spell planner estimates direct effects at strength 25, even when
// the spell's eventual cost or fixed power is different.
func estimateHit(s spellbook.Spell, u *ArmyUnit) int {
	if s.Name == "Life Drain" {
		return max(0, 13-GetResistanceFor(u, data.DeathMagic))
	}
	i, ok := directSpells[s.Name]
	if !ok {
		i = impact{realm: s.Magic, kind: units.DamageRangedMagical}
	}
	i.strength = 25
	return i.damage(u, ComputeRoll)
}

// Area spells count affected troops once. Single-target dispels also
// weigh the troop's combat value and the particular effects on it.
func (u *ArmyUnit) canDispel(friendly bool) bool {
	if friendly {
		return slices.ContainsFunc(u.GetCurses(), func(c data.UnitEnchantment) bool {
			return c != data.UnitCurseCreatureBinding && c != data.UnitCursePossession
		})
	}
	return len(u.Enchantments) > 0 || len(u.Unit.GetUpkeepEnchantments()) > 0 ||
		u.HasCurse(data.UnitCursePossession) || u.HasCurse(data.UnitCurseCreatureBinding) ||
		u.ConfusionAction == ConfusionActionEnemyControl
}

func (u *ArmyUnit) dispelValue(friendly bool) int {
	if !u.canDispel(friendly) {
		return -1
	}
	v := u.battleValue()
	if u.HasCurse(data.UnitCurseConfusion) && u.ConfusionAction != ConfusionActionEnemyControl {
		v += 30
	}
	if friendly {
		for _, c := range u.GetCurses() {
			switch c {
			case data.UnitCurseBlackSleep, data.UnitCurseMindStorm:
				v += 40
			case data.UnitCurseVertigo:
				v += 20
			case data.UnitCurseWarpCreatureMelee:
				v += 15
			case data.UnitCurseShatter, data.UnitCurseWeakness,
				data.UnitCurseWarpCreatureDefense, data.UnitCurseWarpCreatureResistance:
				v += 10
			}
		}
	} else {
		// Exclude item powers and count an enchantment only once.
		permanent := u.Unit.GetUpkeepEnchantments()
		for e, points := range dispelBonuses {
			if slices.Contains(u.Enchantments, e) || slices.Contains(permanent, e) {
				v += points
			}
		}
		for _, c := range []data.UnitEnchantment{data.UnitCursePossession, data.UnitCurseCreatureBinding} {
			if u.HasCurse(c) {
				v += 70
			}
		}
	}
	if v <= 0 {
		return -1
	}
	return v
}

var dispelBonuses = map[data.UnitEnchantment]int{
	data.UnitEnchantmentInvulnerability: 40,
	data.UnitEnchantmentLionHeart:       30,
	data.UnitEnchantmentMagicImmunity:   25,
	data.UnitEnchantmentImmolation:      20,
	data.UnitEnchantmentIronSkin:        20,
	data.UnitEnchantmentGuardianWind:    10,
	data.UnitEnchantmentCloakOfFear:     10,
	data.UnitEnchantmentWraithForm:      10,
	data.UnitEnchantmentStoneSkin:       10,
	data.UnitEnchantmentInvisibility:    10,
	data.UnitEnchantmentSpellLock:       -10,
}

// Return a negative rating for an unsuitable target. The live spell's
// predicate also applies, including restrictions unique to particular spells.
func (u *ArmyUnit) targetRating(s spellbook.Spell, friendly bool) int {
	if u.GetHealth() <= 0 || !shouldAITargetUnit(u, s) {
		return -1
	}
	fantastic := u.hasFantasticRace()
	if s.Name == "Dispel Magic" || s.Name == "Dispel Magic True" {
		return u.dispelValue(friendly)
	}
	if friendly {
		switch s.Name {
		case "Healing", "Mass Healing":
			if u.GetRealm() == data.DeathMagic || u.GetDamage() <= 2 {
				return -1
			}
			return u.GetDamage() * (u.GetMeleeAttackPower() + u.rangedThreat())
		case "Word of Recall", "Recall Hero":
			if u.Summoned || s.Name == "Recall Hero" && !u.Unit.IsHero() || s.Name == "Word of Recall" && u.Unit.GetRawUnit().StrategicCost() < 200 {
				return -1
			}
			return u.battleValue() * u.GetMaxHealth() / max(1, u.GetHealth())
		case "Berserk":
			// The spell planner compares tile distance directly with half-moves.
			d := u.previousTarget
			if u.Unit.IsHero() || d == nil || d == u || distanceTo(u.X, u.Y, d) > u.MovesLeft.Add(u.MovesLeft).ToInt() {
				return -1
			}
		case "Heroism":
			// Elite and Ultra Elite can still benefit if promotions
			// brought the unit there before it earned 120 XP.
			if u.GetExperience() >= units.HeroismExperience {
				return -1
			}
		case "Stone Skin":
			if u.HasEnchantment(data.UnitEnchantmentIronSkin) {
				return -1
			}
		case "Resist Elements":
			if u.HasEnchantment(data.UnitEnchantmentElementalArmor) {
				return -1
			}
		case "Resist Magic":
			if u.HasEnchantment(data.UnitEnchantmentWraithForm) {
				return -1
			}
		}
		if !u.canReceive(s) {
			return -1
		}
		return 10*u.Figures() + u.GetMeleeAttackPower()
	}
	if s.Name == "Cracks Call" {
		if u.IsFlying() || u.HasAbility(data.AbilityNonCorporeal) || u.HasAbility(data.AbilityMerging) {
			return -1
		}
		if u.Model.ContainsWall(u.X, u.Y) {
			return u.battleValue() + 30
		}
		return u.battleValue()
	}
	if s.Name == "Web" {
		if u.HasAbility(data.AbilityNonCorporeal) || u.IsWebbed() {
			return -1
		}
		v := u.battleValue()
		if u.IsFlying() {
			v += 2000
		}
		return v
	}
	if u.IsMagicImmune(s.Magic) {
		return -1
	}
	switch s.Name {
	case "Star Fires", "Dispel Evil":
		if u.GetRealm() != data.DeathMagic && u.GetRealm() != data.ChaosMagic {
			return -1
		}
	case "Petrify":
		if u.HasAbility(data.AbilityStoningImmunity) {
			return -1
		}
	case "Weakness", "Black Sleep":
		if u.HasAbility(data.AbilityCharmed) {
			return -1
		}
	case "Shatter":
		if fantastic || u.HasCurse(data.UnitCurseShatter) {
			return -1
		}
	case "Banish":
		if !fantastic {
			return -1
		}
	case "Possession":
		if fantastic {
			return -1
		}
	case "Warp Wood":
		if u.GetRangedAttackDamageType() != units.DamageRangedPhysical || u.GetRangedAttacks() <= 0 {
			return -1
		}
		return u.GetRangedAttackPower() * u.GetRangedAttacks() * u.Figures()
	case "Warp Creature":
		if fantastic || u.HasCurse(data.UnitCurseWarpCreatureMelee) || u.HasCurse(data.UnitCurseWarpCreatureResistance) || u.HasCurse(data.UnitCurseWarpCreatureDefense) {
			return -1
		}
	case "Creature Binding":
		if !fantastic {
			return -1
		}
	case "Life Drain":
		if u.GetRealm() == data.DeathMagic {
			return -1
		}
	}
	if u.HasAbility(data.AbilityIllusionsImmunity) {
		switch s.Name {
		case "Psionic Blast", "Confusion", "Vertigo", "Mind Storm", "Creature Binding":
			return -1
		}
	}
	if s.SpellType == 4 || s.SpellType == 22 {
		damage := estimateHit(s, u)
		if damage > 0 {
			damage += 100 - u.GetHealth()
		}
		return damage
	}
	if s.Name == "Mind Storm" {
		return u.battleValue()
	}
	if s.SpellType == 12 || s.SpellType == 13 || s.SpellType == 16 || s.SpellType == 23 || s.Name == "Warp Creature" {
		penalty := 0
		switch s.Name {
		case "Confusion", "Dispel Evil":
			penalty = 4
		case "Banish":
			penalty = 3
		case "Word of Death":
			penalty = 5
		case "Black Sleep", "Weakness", "Creature Binding":
			penalty = 2
		}
		chance := 10 - GetResistanceFor(u, s.Magic) + penalty
		if chance <= 0 {
			return -1
		}
		if s.Name == "Disintegrate" {
			return u.battleValue()
		}
		v := u.battleValue()
		if s.Name == "Warp Creature" {
			v = (u.GetMeleeAttackPower() + u.rangedThreat()) * u.Figures()
		}
		return (v*chance + 9) / 10
	}
	return u.battleValue()
}

func (m *CombatModel) magicTarget(army *Army, s spellbook.Spell, team Team, eligible func(*ArmyUnit) bool) *ArmyUnit {
	best := -1
	var chosen *ArmyUnit
	for _, a := range []*Army{m.AttackingArmy, m.DefendingArmy} {
		if team != TeamEither && m.GetTeamForArmy(a) != team {
			continue
		}
		for _, u := range m.controlledUnits(a) {
			if eligible != nil && !eligible(u) {
				continue
			}
			if a != army && !army.sees(u) {
				continue
			}
			if v := u.targetRating(s, a == army); v > best {
				best, chosen = v, u
			}
		}
	}
	return chosen
}

func (m *CombatModel) DoAITargetUnitSpell(p ArmyPlayer, s spellbook.Spell, _ Team, team Team, eligible func(*ArmyUnit) bool, apply func(*ArmyUnit)) {
	if target := m.magicTarget(m.GetArmyForPlayer(p), s, team, eligible); target != nil {
		apply(target)
	}
}

// Use the same area check when considering a spell and when choosing
// its destination. Disrupt must reach the actual fortifications even
// when the attacking formation is far outside the walls.
func (m *CombatModel) spellSquare(a *Army, s spellbook.Spell, eligible func(int, int) bool) (int, int, bool) {
	mud := s.Name == "Earth to Mud"
	if len(m.Tiles) == 0 || (mud && m.Landscape == CombatLandscapeWater) {
		return 0, 0, false
	}
	if s.Name == "Cracks Call" {
		if u := m.magicTarget(a, s, oppositeTeam(m.GetTeamForArmy(a)), nil); u != nil {
			return u.X, u.Y, true
		}
		if a == m.DefendingArmy {
			return 0, 0, false
		}
		s.Name = "Disrupt"
	}
	type influence struct{ x, y, sign int }
	var field []influence
	if s.Name == "Magic Vortex" || mud {
		for _, team := range []*Army{m.AttackingArmy, m.DefendingArmy} {
			sign := -1
			if team != a {
				sign = 1
			}
			for _, u := range m.controlledUnits(team) {
				// Mud scores terrain under every susceptible unit, including
				// invisible troops. It does not target the occupant directly.
				if !mud && team != a && !a.sees(u) {
					continue
				}
				if mud && (u.IsFlying() || u.CanTeleport() || u.HasAbility(data.AbilityNonCorporeal)) {
					continue
				}
				field = append(field, influence{u.X, u.Y, sign})
			}
		}
		if len(field) == 0 {
			return 0, 0, false
		}
	}
	cx, cy := StartingLocation(m.GetTeamForArmy(a))
	best, bx, by := 0, 0, 0
	for x := range m.Tiles[0] {
		for y := range m.Tiles {
			if !m.IsInsideMap(x, y) || eligible != nil && !eligible(x, y) {
				continue
			}
			v := 0
			switch s.Name {
			case "Disrupt":
				if !m.ContainsWall(x, y) {
					continue
				}
				// Prefer the approach on the attacking side of the town.
				v = 100 - max(abs(cx-x), abs(cy-y))
			case "Magic Vortex", "Earth to Mud":
				if s.Name == "Magic Vortex" && !m.canOccupy(x, y) {
					continue
				}
				for _, u := range field {
					v += u.sign * max(0, 3-max(abs(x-u.x), abs(y-u.y)))
				}
			default:
				v = 100 - max(abs(cx-x), abs(cy-y))
			}
			// Retail scans x then y. boardPoint rotates those axes to
			// increasing HD y, then decreasing HD x.
			earlier := y < by || (y == by && x > bx)
			if v > best || (mud && v == best && v > 0 && earlier) {
				best, bx, by = v, x, y
			}
		}
	}
	return bx, by, best > 0
}

func (a *Army) sees(u *ArmyUnit) bool {
	if !u.IsInvisible() {
		return true
	}
	viewers := a.units
	if u.Model != nil {
		viewers = u.Model.controlledUnits(a)
	}
	return slices.ContainsFunc(viewers, func(v *ArmyUnit) bool { return v.CanSee(u) })
}

func (m *CombatModel) DoAITargetTileSpell(p ArmyPlayer, s spellbook.Spell, _ Team, eligible func(int, int) bool, apply func(int, int)) {
	if x, y, ok := m.spellSquare(m.GetArmyForPlayer(p), s, eligible); ok {
		apply(x, y)
	}
}

// Use the battle race (including mutations) and active abilities when
// checking a friendly enchantment, irrespective of who controls the army.
func (u *ArmyUnit) canReceive(s spellbook.Spell) bool {
	if u == nil || u.GetHealth() <= 0 {
		return false
	}
	if e := s.GetUnitEnchantment(); e != data.UnitEnchantmentNone && u.HasEnchantment(e) {
		return false
	}
	switch s.Name {
	case "Eldritch Weapon", "Flame Blade", "Holy Weapon", "Holy Armor", "Heroism":
		return !u.hasFantasticRace()
	case "Immolation":
		return !u.HasAbility(data.AbilityImmolation)
	case "Cloak of Fear":
		return !u.HasAbility(data.AbilityCauseFear)
	case "True Sight":
		return !u.HasAbility(data.AbilityIllusionsImmunity)
	case "Magic Immunity":
		return !u.HasAbility(data.AbilityMagicImmunity)
	case "Invisiblity", "Invisibility":
		return !u.HasAbility(data.AbilityInvisibility)
	case "Wraith Form":
		return !u.HasAbility(data.AbilityNonCorporeal)
	case "Regeneration":
		return !u.HasAbility(data.AbilityRegeneration)
	}
	return s.SpellType != 15 || !u.hasFantasticRace()
}
