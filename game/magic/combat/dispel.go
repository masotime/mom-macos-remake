package combat

import (
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/lib/log"
)

// Disenchant changes the battlefield copy of a town. A warped node and
// enchantments on overworld units, in contrast, can be cured permanently.
func (zone ZoneType) forBattle() ZoneType {
	if zone.City != nil {
		town := *zone.City
		if town.Enchantments != nil {
			town.Enchantments = town.Enchantments.Clone()
		}
		zone.City = &town
	}
	if zone.Node != nil {
		switch zone.Node.Kind.MagicType() {
		case data.ChaosMagic:
			zone.Encounter = ZoneChaosNode
		case data.NatureMagic:
			zone.Encounter = ZoneNatureNode
		case data.SorceryMagic:
			zone.Encounter = ZoneSorceryNode
		}
	}
	return zone
}

func (m *CombatModel) townLight(e data.CombatEnchantment) bool {
	town := m.Zone.City
	if town == nil || town.Enchantments == nil {
		return false
	}
	switch e {
	case data.CombatEnchantmentTrueLight:
		return town.HasEnchantment(data.CityEnchantmentHeavenlyLight)
	case data.CombatEnchantmentDarkness:
		return town.HasEnchantment(data.CityEnchantmentCloudOfShadow)
	}
	return false
}

// Life and Death creatures see both sides' light spells. Recasting and
// dispelling, however, use just one side's slot. A city supplies a slot
// to its defenders. A third wizard's Eternal Night supplies both sides.
type battleLighting struct {
	eternalNight      [2]bool
	nightBlocked      bool
	dispelledLight    bool
	dispelledDarkness [2]bool
}

// AddEternalNight registers an overland caster at battle setup.
func (m *CombatModel) AddEternalNight(owner ArmyPlayer) {
	switch {
	case owner != nil && m.AttackingArmy.Player == owner:
		m.lighting.eternalNight[TeamAttacker] = true
	case owner != nil && m.DefendingArmy.Player == owner:
		m.lighting.eternalNight[TeamDefender] = true
	default:
		m.lighting.eternalNight = [2]bool{true, true}
	}
	m.refreshLighting()
}

func (m *CombatModel) refreshLighting() {
	m.lighting = battleLighting{eternalNight: m.lighting.eternalNight, nightBlocked: m.townLight(data.CombatEnchantmentTrueLight)}
}

func (m *CombatModel) inheritedLight(e data.CombatEnchantment, team Team) bool {
	switch e {
	case data.CombatEnchantmentTrueLight:
		return team != TeamAttacker && !m.lighting.dispelledLight && m.townLight(e)
	case data.CombatEnchantmentDarkness:
		if team == TeamEither {
			return m.inheritedLight(e, TeamAttacker) || m.inheritedLight(e, TeamDefender)
		}
		return !m.lighting.dispelledDarkness[team] &&
			((team == TeamDefender && m.townLight(e)) || (m.lighting.eternalNight[team] && !m.lighting.nightBlocked))
	}
	return false
}

func (m *CombatModel) removeBattleEnchantment(army *Army, e data.CombatEnchantment) {
	army.RemoveEnchantment(e)
	side := m.GetTeamForArmy(army)
	switch e {
	case data.CombatEnchantmentDarkness:
		m.lighting.dispelledDarkness[side] = true
	case data.CombatEnchantmentTrueLight:
		if side == TeamDefender {
			m.lighting.dispelledLight = true
		}
	}
}

// Each contest consumes a roll in spell slot order, independent of cast order.
var battleDispelOrder = [...]data.CombatEnchantment{
	data.CombatEnchantmentTrueLight, data.CombatEnchantmentDarkness, data.CombatEnchantmentWarpReality,
	data.CombatEnchantmentBlackPrayer, data.CombatEnchantmentWrack, data.CombatEnchantmentMetalFires,
	data.CombatEnchantmentPrayer, data.CombatEnchantmentHighPrayer, data.CombatEnchantmentTerror,
	data.CombatEnchantmentCallLightning, data.CombatEnchantmentCounterMagic, data.CombatEnchantmentMassInvisibility,
	data.CombatEnchantmentEntangle, data.CombatEnchantmentManaLeak, data.CombatEnchantmentBlur,
}

type battleDispel struct {
	spells spellbook.Spells
	power  int
	roll   func(int) int
}

func (d battleDispel) check(name string, multiplier int, owner spellbook.RetortOwner) bool {
	s := d.spells.FindByName(name)
	if !s.Valid() {
		return false
	}
	return d.roll(250) < spellbook.ComputeDispelChance(d.power, s.CastCost*multiplier, s.Magic, owner)
}

func (m *CombatModel) DoDisenchantArea(spells spellbook.Spells, caster ArmyPlayer, strength int) {
	m.disenchantArea(caster, battleDispel{spells, strength, dice.IntN})
}

func (m *CombatModel) disenchantArea(caster ArmyPlayer, d battleDispel) {
	defer m.refreshBattleStats()
	foe := m.GetOppositeArmyForPlayer(caster)
	if foe.Player.GetWizard().Banner != data.BannerBrown {
		side := m.GetTeamForArmy(foe)
		for _, e := range battleDispelOrder {
			if !foe.HasEnchantment(e) && !m.inheritedLight(e, side) {
				continue
			}
			if d.check(e.SpellName(), 1, foe.Player.GetWizard()) {
				m.removeBattleEnchantment(foe, e)
				m.RemoteRemoveEnchantmentArmy(foe, e)
			}
		}
	}
	node := m.Zone.Node
	if node != nil && node.Warped && node.MeldingWizard != nil && node.MeldingWizard.GetBanner() == caster.GetWizard().Banner && d.check("Warp Node", 1, nil) {
		node.Warped = false
		node.WarpedOwner = nil
	}
	m.dispelVortices(d, func(v *MagicVortex) bool { return m.GetArmyForTeam(v.Team) == foe })
	if town := m.Zone.City; town != nil && town.Enchantments != nil {
		for _, e := range town.EnchantmentsInSlotOrder() {
			if e.Owner == caster.GetWizard().Banner {
				continue
			}
			var owner spellbook.RetortOwner
			if m.DispelOwner != nil {
				owner = m.DispelOwner(e.Owner)
			} else if foe.Player.GetWizard().Banner == e.Owner {
				owner = foe.Player.GetWizard()
			}
			if d.check(e.Enchantment.SpellName(), 1, owner) {
				m.clearBattleEffect(&RemoteDispelEvent{Town: true, Owner: e.Owner, Enchantment: e.Enchantment})
			}
		}
	}
	// Capture both lists before any binding changes team.
	friends := slices.Clone(m.controlledUnits(m.GetArmyForPlayer(caster)))
	for _, u := range slices.Clone(m.controlledUnits(foe)) {
		if u.GetHealth() > 0 {
			m.dispelSquare(u, d)
			m.dispelBenefits(u, foe.Player, d)
		}
	}
	for _, u := range friends {
		if u.GetHealth() > 0 {
			m.dispelSquare(u, d)
			m.clearCurses(u)
		}
	}
}

func (m *CombatModel) dispelSquare(u *ArmyUnit, d battleDispel) {
	// The square test includes friendly vortices. An enemy vortex that
	// survived the area-wide pass gets a second check on an occupied tile.
	m.dispelVortices(d, func(v *MagicVortex) bool { return v.X == u.X && v.Y == u.Y })
}

func (m *CombatModel) dispelVortices(d battleDispel, matches func(*MagicVortex) bool) {
	for _, v := range slices.Clone(m.MagicVortexes) {
		if matches(v) && d.check("Magic Vortex", 1, m.GetArmyForTeam(v.Team).Player.GetWizard()) {
			m.clearBattleEffect(&RemoteDispelEvent{VortexId: v.Id})
		}
	}
}

func (m *CombatModel) clearBattleEffect(e *RemoteDispelEvent) {
	e.Type = RemoteDispelType
	m.applyBattleDispel(e)
	if m.Remote != nil {
		if err := m.Remote.SendEvent(e); err != nil {
			log.Error("Failed to send battlefield dispel: %v", err)
		}
	}
}

func (m *CombatModel) applyBattleDispel(e *RemoteDispelEvent) {
	if !e.Town {
		m.MagicVortexes = slices.DeleteFunc(m.MagicVortexes, func(v *MagicVortex) bool { return v.Id == e.VortexId })
		m.clearPaths()
		return
	}
	if m.Zone.City == nil {
		return
	}
	m.Zone.City.CancelEnchantment(e.Enchantment, e.Owner)
	m.clearPaths()
	for _, row := range m.Tiles {
		for i := range row {
			tile := &row[i]
			switch e.Enchantment {
			case data.CityEnchantmentWallOfFire:
				tile.Fire, tile.InsideFire = nil, false
			case data.CityEnchantmentWallOfDarkness:
				tile.Darkness, tile.InsideDarkness = nil, false
			case data.CityEnchantmentFlyingFortress:
				tile.Flying = false
			}
		}
	}
}

func (m *CombatModel) DoDisenchantUnit(spells spellbook.Spells, u *ArmyUnit, owner ArmyPlayer, strength int) {
	d := battleDispel{spells, strength, dice.IntN}
	m.dispelSquare(u, d)
	m.dispelBenefits(u, owner, d)
	u.refreshBattleStats()
}

func (m *CombatModel) dispelBenefits(u *ArmyUnit, owner ArmyPlayer, d battleDispel) {
	permanent := u.Unit.GetUpkeepEnchantments()
	remove := func(e data.UnitEnchantment) {
		u.dispelEnchantment(e)
		m.RemoteRemoveEnchantment(u, e)
	}
	if slices.Contains(permanent, data.UnitEnchantmentSpellLock) {
		if d.roll(250) < spellbook.ComputeDispelChance(d.power, 150, data.SorceryMagic, owner.GetWizard()) {
			remove(data.UnitEnchantmentSpellLock)
		}
		return
	}
	data.SortUnitEnchantments(permanent)
	for _, e := range permanent {
		switch e {
		case data.UnitEnchantmentChaosChannelsDemonWings, data.UnitEnchantmentChaosChannelsDemonSkin, data.UnitEnchantmentChaosChannelsFireBreath,
			data.UnitEnchantmentInvulnerability:
			continue
		}
		if d.check(e.SpellName(), 5, owner.GetWizard()) {
			remove(e)
		}
	}
	temporary := slices.Clone(u.Enchantments)
	data.SortUnitEnchantments(temporary)
	for _, e := range temporary {
		switch e {
		case data.UnitEnchantmentInvulnerability:
			continue // DOS iterates only bits 0 through 30.
		case data.UnitEnchantmentInvisibility:
			if m.GetArmyForPlayer(owner).HasEnchantment(data.CombatEnchantmentMassInvisibility) {
				continue
			}
		case data.UnitEnchantmentHolyWeapon:
			if m.GetOppositeArmyForPlayer(owner).Player.HasEnchantment(data.EnchantmentHolyArms) {
				continue
			}
		}
		if d.check(e.SpellName(), 1, owner.GetWizard()) {
			remove(e)
		}
	}
	if u.HasCurse(data.UnitCurseConfusion) && u.ConfusionAction == ConfusionActionEnemyControl && d.check("Confusion", 1, owner.GetWizard()) {
		u.RemoveCurse(data.UnitCurseConfusion)
		m.RemoteRemoveCurse(u, data.UnitCurseConfusion)
	}
}

func (m *CombatModel) DoDisenchantUnitCurses(spells spellbook.Spells, u *ArmyUnit, _ ArmyPlayer, strength int) {
	m.dispelSquare(u, battleDispel{spells, strength, dice.IntN})
	m.clearCurses(u)
	u.refreshBattleStats()
}

func (m *CombatModel) clearCurses(u *ArmyUnit) {
	// 1.31 adds 500 to the threshold of a roll out of 250. Confusion on
	// the enemy-control turn is skipped before that roll.
	bound := false
	for _, e := range slices.Clone(u.Curses) {
		if e == data.UnitCurseConfusion && u.ConfusionAction == ConfusionActionEnemyControl {
			continue
		}
		if e == data.UnitCurseCreatureBinding || e == data.UnitCursePossession {
			bound = true
		}
		u.RemoveCurse(e)
		m.RemoteRemoveCurse(u, e)
	}
	if bound {
		m.SwitchTeams(u)
		m.RemoteSwitchTeams(u)
	}
}

// 1.31 recalculates numbers from scratch but ORs these flags onto the
// existing battle record. They survive dispel and revival for this fight.
// Keep them separate from both active enchantments and the campaign unit.
type retainedTraits struct {
	abilities                   []data.Ability
	swimming, magical, eldritch bool
	flying                      bool
	groundedBy                  data.UnitEnchantment
}

func hasTrait(list []data.Ability, kind data.AbilityType) bool {
	return slices.ContainsFunc(list, func(a data.Ability) bool { return a.Ability == kind })
}

func (u *ArmyUnit) retainTraits(e data.UnitEnchantment) {
	switch e {
	case data.UnitEnchantmentWaterWalking, data.UnitEnchantmentWraithForm:
		u.retained.swimming = true
	case data.UnitEnchantmentEldritchWeapon:
		u.retained.eldritch = true
		u.retained.magical = true
	case data.UnitEnchantmentFlameBlade:
		u.retained.magical = true
	case data.UnitEnchantmentHolyWeapon:
		if slices.Contains(u.Unit.GetEnchantments(), e) {
			u.retained.magical = true
		}
	case data.UnitEnchantmentBlackChannels, data.UnitEnchantmentTrueSight,
		data.UnitEnchantmentInvulnerability, data.UnitEnchantmentGuardianWind,
		data.UnitEnchantmentMagicImmunity, data.UnitEnchantmentImmolation:
		// Only the flags below survive, never the numeric bonuses.
	default:
		return
	}
	for _, a := range e.Abilities() {
		if !hasTrait(u.retained.abilities, a.Ability) {
			u.retained.abilities = append(u.retained.abilities, a)
		}
	}
}

func (u *ArmyUnit) dispelEnchantment(e data.UnitEnchantment) {
	if u.HasEnchantment(e) {
		if e == data.UnitEnchantmentFlight {
			u.ground(e)
		}
		u.retainTraits(e)
		u.RemoveEnchantment(e)
	}
}

// Innate flight is copied into the battle record only on deployment.
// Flight and Demon Wings set the bit again when stats are recalculated.
// Web clears it last, even at zero remaining strength.
func (u *ArmyUnit) flightFlag() bool {
	if u.HasCurse(data.UnitCurseWeb) {
		return false
	}
	if u.retained.groundedBy != data.UnitEnchantmentNone {
		return u.retained.flying || u.HasEnchantment(data.UnitEnchantmentFlight) || u.HasEnchantment(data.UnitEnchantmentChaosChannelsDemonWings)
	}
	return u.retained.flying || u.Unit.IsFlying()
}

func (u *ArmyUnit) ground(cause data.UnitEnchantment) {
	if u.retained.flying || u.Unit.GetRawUnit().Flying {
		u.retained.groundedBy = cause
	}
	u.retained.flying = false
}
