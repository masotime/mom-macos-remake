package combat

import (
	"cmp"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

func (m *CombatModel) deadTargets(a *Army, animate bool) []*ArmyUnit {
	var out []*ArmyUnit
	for _, team := range []*Army{m.AttackingArmy, m.DefendingArmy} {
		if team != a && !animate {
			continue
		}
		for _, u := range team.KilledUnits {
			if u.Summoned || u.GetHealth() > 0 {
				continue
			}
			if animate {
				if u.Unit.IsHero() || u.GetRealm() == data.DeathMagic || (team != a && u.HasAbility(data.AbilityMagicImmunity)) {
					continue
				}
			} else if u.hasFantasticRace() {
				continue
			}
			out = append(out, u)
		}
	}
	return out
}

func (m *CombatModel) castingTarget(a *Army, s spellbook.Spell) (*ArmyUnit, bool) {
	if !s.Valid() || !m.environmentAllows(s) {
		return nil, false
	}
	team := m.GetTeamForArmy(a)
	side := oppositeTeam(team)
	switch s.Name {
	case "Summon Demons", "Summon Demon", "Earth Elemental", "Phantom Warriors", "Phantom Beast", "Air Elemental", "Fire Elemental":
		if m.Landscape == CombatLandscapeWater && (s.Name == "Earth Elemental" || s.Name == "Fire Elemental" || s.Name == "Phantom Warriors") {
			return nil, false
		}
		return nil, m.summonAllowed(a, s)
	case "Raise Dead", "Animate Dead":
		return nil, m.summonAllowed(a, s) && len(m.deadTargets(a, s.Name == "Animate Dead")) > 0
	case "Dispel Magic True", "Dispel Magic":
		side = TeamEither
	case "Healing", "Mass Healing":
		side = team
	case "Word of Recall", "Recall Hero":
		if a.Player.IsHuman() || m.recallWarning(a, s.Name) != "" {
			return nil, false
		}
		side = team
	case "Magic Vortex", "Earth to Mud":
		_, _, ok := m.spellSquare(a, s, nil)
		return nil, ok
	case "Wall of Fire", "Wall of Darkness", "Disrupt":
		if len(m.Tiles) == 0 {
			return nil, false
		}
		if s.Name == "Disrupt" {
			_, _, ok := m.spellSquare(a, s, nil)
			return nil, team == TeamAttacker && ok
		}
		return nil, team == TeamDefender && m.Zone.City != nil && !m.AnyTile(func(t *Tile) bool {
			if s.Name == "Wall of Darkness" {
				return t.Darkness != nil
			}
			return t.Fire != nil
		})
	case "Cracks Call":
		if m.Landscape == CombatLandscapeWater {
			return nil, false
		}
		_, _, ok := m.spellSquare(a, s, nil)
		return nil, ok
	default:
		switch s.SpellType {
		case 1, 15:
			side = team
		case 10, 21:
			if m.alreadyEnchanted(team, s) {
				return nil, false
			}
			// Charges use this eligibility check without scoring the spell.
			if s.Name == "True Light" || s.Name == "Darkness" {
				affected := func(u *ArmyUnit) bool {
					realm := u.GetRealm()
					return u.GetHealth() > 0 && (realm == data.LifeMagic || realm == data.DeathMagic)
				}
				return nil, slices.ContainsFunc(m.AttackingArmy.units, affected) || slices.ContainsFunc(m.DefendingArmy.units, affected)
			}
			return nil, true
		case 19:
			return nil, true
		}
	}
	target := m.magicTarget(a, s, side, nil)
	return target, target != nil
}

// Score the wizard's spells in index order, then each personal slot in
// hero order. A shared spell gets two scores even though the book only
// lists it once. Other unit casters use their realm's spells instead.
func (a *Army) scoringSpells(u *ArmyUnit) []spellbook.Spell {
	known := a.Player.GetKnownSpells()
	if u != nil && !u.Unit.IsHero() {
		known = u.Spells
	}
	list := slices.Clone(known.Spells)
	slices.SortStableFunc(list, func(x, y spellbook.Spell) int { return cmp.Compare(x.Index, y.Index) })
	if u != nil && u.Unit.IsHero() {
		for _, name := range u.Unit.GetKnownSpells() {
			if s := u.Spells.FindByName(name); s.Valid() {
				list = append(list, s)
			}
		}
	}
	return list
}

// The second result retains a scored innate target for the unit action.
func (m *CombatModel) planCast(a *Army, u *ArmyUnit, roll func(int) int) (spellbook.Spell, *ArmyUnit) {
	var best spellbook.Spell
	city := m.Zone.City != nil && a == m.DefendingArmy
	if u != nil {
		// Innate powers and item charges precede the mana-backed spell list.
		priority := []string{"Summon Demons", "Doom Bolt", "Fireball", "Healing", "Web"}
		var chargeTarget *ArmyUnit
		rank := len(priority) + 1
		for s, n := range u.SpellCharges {
			if n <= 0 {
				continue
			}
			target, ok := m.castingTarget(a, s)
			if !ok {
				continue
			}
			r := slices.Index(priority, s.Name)
			if r < 0 {
				r = len(priority)
			}
			if r < rank || r == rank && s.Index < best.Index {
				best, rank, chargeTarget = s, r, target
			}
		}
		if best.Valid() && u.Unit.IsHero() {
			return infuse(best, int(u.CastingSkill), roll), nil
		}
		if best.Valid() || u.CastingSkill < 3 || u.GetRangedAttackPower()-5 > roll(15)+1 {
			return best, chargeTarget
		}
	}
	available := a.availableSkill()
	if u != nil {
		available = int(u.CastingSkill)
	}
	if available <= 0 {
		return best, nil
	}
	list := a.scoringSpells(u)
	if len(list) == 0 {
		return best, nil
	}
	b := m.assess(a)
	if b.enemies == 0 {
		return best, nil
	}
	high := 0
	for _, s := range list {
		if !s.Eligibility.CanCastInCombat(city) {
			continue
		}
		cost := s.BaseCost(false)
		if u == nil {
			cost = a.Player.ComputeEffectiveSpellCost(s, false)
		}
		if cost > available {
			continue
		}
		target, ok := m.castingTarget(a, s)
		if !ok {
			continue
		}
		score := b.weight(s.Name, target, m.CurrentTurn) + spellbook.SpellBonus(a.Player.GetWizard(), s)/2 + roll(20) + 1
		if score > high {
			best, high = s, score
		}
	}
	if !best.Valid() {
		return best, nil
	}
	return infuse(best, available, roll), nil
}

func (m *CombatModel) doAiCast(system SpellSystem, a *Army) bool {
	if a.Casted || a.considered || !a.IsAI() {
		return false
	}
	// In 1.31 Auto controls only the human's units. Wizard casting is opt-in.
	if a.Player.IsHuman() && !m.WizardCastsOnAuto {
		return false
	}
	a.considered = true
	s, _ := m.planCast(a, nil, dice.IntN)
	if !s.Valid() {
		return false
	}
	m.InvokeSpell(system, a, nil, s, func(ok bool) {
		if ok {
			system.PlaySound(s)
		}
	})
	return a.Casted
}

// If a normal attack beats the charge, let the caller execute that exact order.
func (m *CombatModel) tryUnitSpell(system SpellSystem, u *ArmyUnit) (bool, *ArmyUnit) {
	if !u.CanCast() || !m.GetArmyForTeam(u.controller()).IsAI() {
		return false, nil
	}
	a := m.GetArmyForTeam(u.controller())
	s, target := m.planCast(a, u, dice.IntN)
	if !s.Valid() {
		return false, nil
	}
	// 1.31 removes the innate Healing charge when choosing the target.
	// Its AI action has no executor. Continue with the troop's normal
	// action. The multiplayer protocol only describes completed casts.
	if m.Remote == nil && s.Name == "Healing" && u.SpellCharges[s] > 0 && u.Unit.HasAbility(data.AbilityHealingSpell) {
		u.SpellCharges[s]--
		return false, nil
	}
	var aimed *ArmyUnit
	if target != nil && (s.Name == "Fireball" && u.Unit.HasAbility(data.AbilityFireballSpell) ||
		s.Name == "Doom Bolt" && u.Unit.HasAbility(data.AbilityDoomBoltSpell)) {
		score := 30
		if s.Name == "Fireball" {
			hit := directSpells[s.Name]
			score = 16 - defenseDice(target, hit.kind, DamageSourceSpell, hit.modifiers())
		}
		other := m.GetOppositeArmyForTeam(u.controller())
		pick := m.bestAttack(u, other, u.CanRangeAttack(), m.cautious(u), attackChoice{target: target, score: score, charge: true})
		if !pick.charge {
			return false, pick.target
		}
		aimed = target
	}
	m.invokeSpellAt(system, a, u, s, aimed, func(ok bool) {
		// Innate orders already have a target (or a summon square).
		// An item or skill cast records the caster itself for next round's
		// odds and breaks an idle streak, even when countered.
		base := s
		base.OverrideCost = 0
		u.chargeTarget = !u.Unit.IsHero() && u.SpellCharges[base] > 0
		if u.chargeTarget {
			u.previousTarget = target
		} else {
			u.previousTarget = u
			m.acted(u)
		}
		m.RemoteUnitCastSpell(u, s)
		m.doUnitCast(u, s)
		if ok {
			system.PlaySound(s)
		}
	})
	return u.Casted, nil
}

func (a *Army) automaticPlacement(s spellbook.Spell) bool {
	switch s.Name {
	case "Raise Dead":
		// Player Auto uses the existing safe tile picker for the human side.
		return !a.Player.IsHuman() && a.IsAI()
	case "Animate Dead", "Summon Demon":
		return true
	}
	return a.IsAI()
}

func (m *CombatModel) summonAllowed(a *Army, s spellbook.Spell) bool {
	switch s.Name {
	case "Raise Dead", "Animate Dead":
		if !m.summonRoom(a, true) {
			return false
		}
	case "Summon Demons", "Summon Demon", "Earth Elemental", "Phantom Warriors", "Phantom Beast", "Air Elemental", "Fire Elemental":
		if !m.summonRoom(a, false) {
			return false
		}
	default:
		return true
	}
	if a.automaticPlacement(s) {
		_, ok := m.summonSquare(m.GetTeamForArmy(a), nil)
		return ok
	}
	return true
}

func (m *CombatModel) chooseRevival(a *Army, animate bool, selectTarget func(*ArmyUnit)) {
	targets := m.deadTargets(a, animate)
	switch {
	case len(targets) == 0:
		if !a.IsAI() {
			m.Events <- &CombatEventMessage{Message: "There are no eligible units to revive."}
		}
	case len(targets) == 1:
		selectTarget(targets[0])
	case a.IsAI():
		if !a.Player.IsHuman() && !animate {
			for _, unit := range m.battleSlots() {
				if slices.Contains(targets, unit) {
					selectTarget(unit)
					return
				}
			}
		}
		selectTarget(slices.MaxFunc(targets, func(x, y *ArmyUnit) int {
			return cmp.Compare(x.GetMaxHealth()+x.GetMeleeAttackPower()+x.GetRangedAttackPower(), y.GetMaxHealth()+y.GetMeleeAttackPower()+y.GetRangedAttackPower())
		}))
	default:
		action := "Revive"
		if animate {
			action = "Animate"
		}
		m.Events <- &CombatSelectTargets{Title: "Select a unit to " + action, Targets: targets, Select: selectTarget, Army: a}
	}
}

// The human spell list checks flight and non-corporeality for water
// battles. The separate AI scoring routine also excludes Phantom Warriors.
func (m *CombatModel) environmentAllows(s spellbook.Spell) bool {
	switch s.Name {
	case "Magic Vortex":
		return len(m.MagicVortexes) < 10
	case "Earth Elemental", "Fire Elemental":
		return m.Landscape != CombatLandscapeWater
	}
	return true
}

// Call Chaos checks the base unit and undead bit, unlike the single-target
// overland spell. A repeat mutation can add a different ability.
func channelableInBattle(u *ArmyUnit) bool {
	return u.Unit.GetRawUnit().Race != data.RaceFantastic && !u.IsUndead()
}

// Check this before Counter Magic spends charges or a caster pays. A
// standalone arena has no overland destination to recall troops to.
func (m *CombatModel) recallWarning(a *Army, name string) string {
	if name != "Recall Hero" && name != "Word of Recall" {
		return ""
	}
	ruler, ok := a.Player.(interface{ FindSummoningCity() *city.City })
	var circle *city.City
	if ok {
		circle = ruler.FindSummoningCity()
	}
	if circle == nil {
		return "You need a Summoning Circle to recall troops."
	}
	if name == "Recall Hero" {
		// Battlefield enchantments live on a copy of the campaign city.
		if here := m.Zone.City; here != nil && here.GetPlanePoint() == circle.GetPlanePoint() {
			return "This battle is already at your Summoning Circle."
		}
		if !slices.ContainsFunc(a.units, func(u *ArmyUnit) bool { return u.Unit.IsHero() }) {
			return "There are no heroes left to recall."
		}
	}
	return ""
}
