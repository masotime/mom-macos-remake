package combat

import (
	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// Threats shared by spells considered in a single casting decision.
type battleSituation struct {
	mode, allies, enemies, normal, ground, flying, fantastic, otherworldFigures                                int
	vulnerableFigures, deathSpellFigures, vulnerable, largest, missiles, shots, exposed, enchantments, dispels int
	light, dark, chaos, wounded, ownRanged, theirRanged                                                        int
	enemyMagic, leakable, walled, powerfulDefense                                                              bool
	threats                                                                                                    map[data.MagicType]int
}

func battleMode(own, enemy int) int {
	switch {
	case own == 0:
		return 0
	case enemy == 0:
		return 5
	case enemy >= 4*own:
		return 0
	case enemy >= 3*own:
		return 1
	case 2*enemy >= 3*own:
		return 2
	case own >= 4*enemy:
		return 5
	case own >= 3*enemy:
		return 4
	default:
		return 3
	}
}

// In round one every active unit counts. From round two, a computer
// unit must have a target from its most recent order. Evaluate that order
// even if the target is no longer visible. Never roll for a new target here.
func (m *CombatModel) engagedStrength(a *Army, active []*ArmyUnit) int {
	needsTarget := m.CurrentTurn >= 2 && !a.Player.IsHuman()
	value, armed := 0, false
	for _, u := range active {
		if needsTarget && u.previousTarget == nil && !u.chargeTarget {
			continue
		}
		value += u.battleValue()
		// The original also checks the raw attack columns. Its ranged
		// column includes breath, thrown attacks and gazes.
		if !armed {
			_, special := u.shortRange()
			armed = u.GetMeleeAttackPower() > 0 || special > 0 || (u.CanRangeAttack() && u.GetRangedAttackPower() > 0)
		}
	}
	if !armed {
		return 0
	}
	return value
}

func (m *CombatModel) assess(army *Army) battleSituation {
	enemy := m.GetOppositeArmyForPlayer(army.Player)
	friends, foes := m.controlledUnits(army), m.controlledUnits(enemy)
	b := battleSituation{allies: len(friends), enemies: len(foes), enchantments: len(enemy.Enchantments), threats: make(map[data.MagicType]int)}
	total := 0
	for _, u := range friends {
		if !u.hasFantasticRace() {
			b.normal++
		}
		if u.GetDamage() > 0 && u.GetRealm() != data.DeathMagic {
			b.wounded++
		}
		if u.canDispel(true) {
			b.dispels++
		}
		if u.CanRangeAttack() {
			b.ownRanged += u.GetRangedAttackPower() * u.Figures()
		}
		switch u.GetRealm() {
		case data.DeathMagic:
			b.dark++
		case data.LifeMagic:
			b.light++
		case data.ChaosMagic:
			b.chaos++
		}
	}
	for _, u := range foes {
		n, r := u.Figures(), 0
		if u.CanRangeAttack() {
			r = u.GetRangedAttackPower()
			b.shots += r
			b.theirRanged += r * n
		}
		if u.CastingSkill > 0 || (r > 0 && u.GetRangedAttackDamageType() == units.DamageRangedMagical) {
			b.leakable = true
		}
		b.largest = max(b.largest, n)
		special, power := u.shortRange()
		total += (u.GetMeleeAttackPower() + max(r, power)) * n
		if u.IsFlying() {
			b.flying++
		} else if !u.CanTeleport() {
			b.ground++
		}
		if u.hasFantasticRace() {
			b.fantastic++
			if effectiveResistance(u, data.LifeMagic) < 12 {
				b.otherworldFigures += n
			}
		}
		if u.GetRangedAttackDamageType() == units.DamageRangedPhysical {
			b.missiles += r
		}
		if !u.HasAbility(data.AbilityDeathImmunity) {
			resistance := effectiveResistance(u, data.DeathMagic)
			if resistance < 9 {
				b.vulnerableFigures += n
				b.vulnerable++
			}
			if resistance < 12 {
				b.deathSpellFigures += n
			}
		}
		if !u.HasAbility(data.AbilityIllusionsImmunity) {
			b.exposed += 1 + r
		}
		if u.HasEnchantment(data.UnitEnchantmentInvulnerability) {
			b.powerfulDefense = true
		}
		if u.canDispel(false) {
			b.dispels++
		}
		switch u.GetRealm() {
		case data.DeathMagic:
			b.light++
		case data.LifeMagic:
			b.dark++
		case data.ChaosMagic:
			b.chaos--
		}
		add := func(magic data.MagicType, value int) { total += value; b.threats[magic] += value }
		switch special {
		case data.AbilityFireBreath, data.AbilityLightningBreath:
			b.threats[data.ChaosMagic] += n * power
		case data.AbilityStoningGaze:
			b.threats[data.NatureMagic] += n * power
		}
		if u.HasAbility(data.AbilityDoomBoltSpell) || u.HasAbility(data.AbilityFireballSpell) {
			add(data.ChaosMagic, 10)
		}
		if u.HasAbility(data.AbilityImmolation) {
			add(data.ChaosMagic, 20)
		}
		if u.itemPower(artifact.Melee, data.ItemAbilityDestruction) {
			add(data.ChaosMagic, 5*n)
		}
		if u.HasAbility(data.AbilityLifeSteal) {
			add(data.DeathMagic, (int(u.Unit.GetAbilityValue(data.AbilityLifeSteal))+3)*n)
		}
		if u.HasAbility(data.AbilityDeathTouch) {
			add(data.DeathMagic, 5*n)
		}
		if u.HasAbility(data.AbilityCauseFear) {
			add(data.DeathMagic, n)
		}
		if u.HasAbility(data.AbilityDispelEvil) {
			add(data.LifeMagic, 5*n)
		}
		if u.HasAbility(data.AbilityStoningTouch) {
			add(data.NatureMagic, 5*n)
		}
	}
	if total > 0 {
		for realm, v := range b.threats {
			b.threats[realm] = 100 * v / total
		}
	}
	b.mode = battleMode(m.engagedStrength(army, friends), m.engagedStrength(enemy, foes))
	if army == m.AttackingArmy && m.Zone.City != nil && len(m.Tiles) > 0 {
		b.walled = m.AnyTile(func(t *Tile) bool { return t.Wall != nil && !t.WallDestroyed })
	}
	for _, s := range enemy.Player.GetKnownSpells().Spells {
		switch s.SpellType {
		case 4, 12, 13, 16, 22:
			if s.Eligibility.CanCastInCombat(false) && enemy.Player.ComputeEffectiveSpellCost(s, false) <= enemy.availableSkill() {
				b.enemyMagic = true
			}
		}
	}
	return b
}

// The five groups have very different priorities in a desperate fight.
// Zero is still a candidate because discounts and the d20 roll come last.
func (b battleSituation) weight(name string, target *ArmyUnit, turn int) int {
	summons := [...]int{0, 10, 20, 25, 10, -10}[b.mode]
	curses := [...]int{-900, 30, 35, 15, 0, 0}[b.mode]
	attack := [...]int{-900, 10, 20, 20, 20, 10}[b.mode]
	protect := [...]int{-900, 30, 20, 15, 10, 0}[b.mode]
	damage := [...]int{500, 0, 10, 20, 30, 40}[b.mode]
	need := func(n, v int) int {
		if n > 0 {
			return v
		}
		return -100
	}
	all := 0
	for _, v := range b.threats {
		all += v
	}
	elemental := b.threats[data.NatureMagic] + b.threats[data.ChaosMagic]
	evil := b.threats[data.DeathMagic] + b.threats[data.ChaosMagic]
	switch name {
	case "Ice Bolt", "Fire Bolt", "Lightning Bolt", "Psionic Blast", "Warp Lightning", "Doom Bolt", "Petrify", "Banish", "Star Fires", "Dispel Evil", "Word of Death", "Magic Vortex":
		return damage
	case "Cracks Call":
		if b.walled {
			return damage + 20
		}
		return damage
	case "Fireball":
		return damage + max(0, b.largest-3)*5
	case "Disintegrate":
		return damage + 25
	case "Flame Strike":
		return damage + 2*b.enemies
	case "Call Lightning":
		if b.mode > 1 {
			return damage + 4*b.enemies
		}
		return damage
	case "Life Drain":
		return damage + 10
	case "Earth Elemental", "Fire Elemental", "Air Elemental", "Phantom Warriors", "Phantom Beast", "Raise Dead":
		return summons
	case "Web":
		return curses + min(1, b.flying)*10
	case "Weakness", "Vertigo", "Warp Creature", "Warp Wood", "Confusion", "Mind Storm":
		return curses
	case "Creature Binding":
		if b.fantastic == 1 {
			return damage
		}
		return summons + damage + 20
	case "Possession":
		return damage + summons
	case "Black Sleep":
		return damage + curses
	case "Dispel Magic":
		return need(b.dispels, 25)
	case "Dispel Magic True":
		return need(b.dispels, 35)
	case "Disenchant Area", "Disenchant True":
		return need(b.dispels+b.enchantments, 6*b.dispels+30*b.enchantments)
	case "Recall Hero", "Word of Recall":
		if target != nil && (b.mode < 2 || target.GetDamage()%target.GetFullHitPoints()+3 >= target.GetFullHitPoints()) {
			return 100
		}
		return -100
	case "Healing":
		if target != nil {
			return target.battleValue() / 4
		}
		return -100
	case "Mass Healing":
		return need(b.wounded, 10*b.wounded-5)
	case "Earth to Mud":
		return need(2*b.ownRanged-3*b.theirRanged, 15)
	case "Disrupt":
		return 20
	case "Wall of Fire":
		return attack * (1 + b.ground) / 2
	case "Wall of Darkness":
		return protect + 2*b.shots
	case "Stone Skin":
		return protect + 15
	case "Iron Skin":
		return protect + 35
	case "Invulnerability":
		return protect + 30
	case "Holy Armor", "Shatter", "Regeneration", "Cloak of Fear", "Wraith Form":
		return protect
	case "Flight":
		if b.flying == 0 {
			return protect + 20
		}
		return protect + 2*b.flying
	case "Resist Elements":
		return need(elemental/4, protect+elemental/4)
	case "Elemental Armor":
		return need(elemental/2, protect+elemental/2)
	case "Resist Magic":
		return need(all/4, protect+all/4)
	case "Magic Immunity":
		return need(all/2, protect+all/2)
	case "Bless":
		return need(evil/4, protect+evil/4)
	case "Righteousness":
		if evil > 0 {
			return protect + evil
		}
	case "Counter Magic":
		if b.enemyMagic {
			return protect + 30
		}
		return -100
	case "Guardian Wind":
		if b.missiles > 0 {
			return protect + b.missiles
		}
	case "Invisiblity", "Invisibility":
		return need(b.exposed, protect+b.exposed+5)
	case "Mass Invisibility":
		return need(b.exposed, protect+b.exposed)
	case "Prayer":
		return attack + b.allies*2
	case "High Prayer":
		return attack + b.allies*4
	case "Black Prayer":
		return protect + b.enemies*4
	case "Metal Fires":
		return need(b.normal, attack+b.normal*5)
	case "Warp Reality":
		return need(b.chaos, damage+b.chaos*5)
	case "Flame Blade", "Eldritch Weapon", "Holy Weapon":
		if b.powerfulDefense {
			return attack + 25
		}
		return attack
	case "Heroism", "Haste":
		return attack
	case "Immolation", "Berserk":
		return attack + 10
	case "True Light":
		return need(b.light, 3*b.light)
	case "Darkness":
		return need(b.dark, 3*b.dark)
	case "True Sight":
		return -100
	case "Holy Word":
		return need(b.otherworldFigures, damage+3*b.otherworldFigures)
	case "Wrack":
		return need(b.vulnerableFigures, damage+5*b.vulnerableFigures)
	case "Death Spell":
		return need(b.deathSpellFigures, damage+3*b.deathSpellFigures)
	case "Terror":
		return need(b.vulnerable, curses+3*b.vulnerable)
	case "Mana Leak":
		if b.leakable {
			return 10 - turn*2
		}
		return -100
	}
	return 0
}
