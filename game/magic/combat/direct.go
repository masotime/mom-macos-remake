package combat

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// For damage spells the same byte as the summon index holds base attack
// strength. Extra power uses the undiscounted amount chosen by the caster.
func boltPower(s spellbook.Spell) int {
	base := s.Summoned
	if base == 0 {
		base = 5
	} // Synthetic and older spell lists omit the union.
	step := 1
	switch s.Name {
	case "Psionic Blast":
		step = 2
	case "Fireball":
		step = 3
	}
	return base + s.SpentAdditionalCost(false)/step
}

type impact struct {
	strength                             int
	realm                                data.MagicType
	kind                                 units.Damage
	piercing, illusion, doom, area, warp bool
}

func lightning(strength int, realm data.MagicType) impact {
	return impact{strength: strength, realm: realm, kind: units.DamageRangedMagical, piercing: true}
}
func fire(strength int, area bool) impact {
	return impact{strength: strength, realm: data.ChaosMagic, kind: units.DamageFire, area: area}
}

// Use the same attack type for projectiles, AI estimates and target hints.
// Infused spells supply their strength at cast time.
var directSpells = map[string]impact{
	"Ice Bolt":       {realm: data.NatureMagic, kind: units.DamageCold},
	"Fire Bolt":      fire(0, false),
	"Fireball":       fire(0, true),
	"Star Fires":     {strength: 15, realm: data.LifeMagic, kind: units.DamageRangedMagical},
	"Psionic Blast":  {realm: data.SorceryMagic, kind: units.DamageRangedMagical, illusion: true},
	"Doom Bolt":      {strength: 10, realm: data.ChaosMagic, kind: units.DamageRangedMagical, doom: true},
	"Lightning Bolt": lightning(0, data.ChaosMagic),
	"Warp Lightning": {strength: 10, realm: data.ChaosMagic, kind: units.DamageRangedMagical, piercing: true, warp: true},
	"Flame Strike":   fire(15, true),
}

func (i impact) withPower(n int) impact {
	i.strength = n
	return i
}

func (i impact) modifiers() DamageModifiers {
	return DamageModifiers{Magic: i.realm, ArmorPiercing: i.piercing, Illusion: i.illusion}
}

// Return the full roll for AI scoring and cause of death. Only HP loss
// and indicators are capped at current health. Overflow gets a fresh
// defense roll, while an area pulse ends at its first figure.
func (i impact) damage(u UnitDamage, roll func(int, int) int) int {
	if u.IsMagicImmune(i.realm) || u.GetHealth() <= 0 {
		return 0
	}
	p := i.modifiers()
	dice := defenseDice(u, i.kind, DamageSourceSpell, p)
	chance := u.ToDefend(p)
	block := func() int {
		b := roll(dice, chance)
		if u.HasEnchantment(data.UnitEnchantmentInvulnerability) {
			b += 2
		}
		return b
	}
	count := 1
	if i.area {
		count = u.Figures()
	}
	if i.warp {
		count = i.strength
	}
	doom := i.doom || u.IsAsleep()
	hits := u.GetMaxHealth() / u.GetCount()
	front := hits - u.GetLeadUnitHealth()
	total := -front
	for k := range count {
		strength := i.strength
		if i.warp {
			strength -= k
		}
		n := strength
		if !doom {
			n = max(0, roll(strength, 30)-block())
		}
		if k == 0 {
			n += front
		}
		for n > hits {
			total += hits
			if i.area {
				n = 0
				break
			}
			n -= hits
			if !doom {
				n = max(0, n-block())
			}
		}
		total += n
	}
	return max(0, total)
}

// StormDamage applies the same figure and armor rules as a tactical
// projectile. Overland storms do not leave wounds on regenerating units.
func StormDamage(u UnitDamage, spell string, roll func(int) int) int {
	if u.HasAbility(data.AbilityRegeneration) {
		return 0
	}
	var shot impact
	switch spell {
	case "Fire Storm":
		shot = fire(8, true)
	case "Ice Storm":
		shot = impact{strength: 6, kind: units.DamageCold, realm: data.NatureMagic, area: true}
	case "Meteor Storm":
		shot = fire(4, true)
	case "Chaos Rift":
		shot = lightning(8, data.ChaosMagic)
	default:
		return 0
	}
	damage := shot.damage(u, func(strength, chance int) int {
		return combatRoll(strength, chance, roll)
	})
	return min(damage, u.GetHealth())
}

func (m *CombatModel) outcomeVisible(u *ArmyUnit) bool {
	return m.cues == nil || m.cues.visible(u)
}

func (m *CombatModel) reportSave(u *ArmyUnit) {
	m.reportOutcome(u, "Resisted", u.action("resists", "resist")+" the spell")
}

func (m *CombatModel) reportOutcome(u *ArmyUnit, caption, message string) {
	if !m.outcomeVisible(u) {
		return
	}
	m.AddLogEvent(message)
	if q := m.cues; q != nil && q.caption != nil {
		q.caption(u, caption)
	}
}

// The spell targets the ground. This only describes the occupant, even
// if the same cast can also breach a wall at the unit's feet.
func (u *ArmyUnit) cracksCallImmunity() string {
	if u.IsFlying() {
		return "Flying"
	}
	if u.HasAbility(data.AbilityNonCorporeal) {
		return "Non-corporeal"
	}
	return ""
}

// Per-figure saves produce one outcome per company. An injured figure
// still costs a full hit die internally, but report only the HP lost.
func (m *CombatModel) saveDamage(u *ArmyUnit, kind DamageType, damage int, display AddDamageIndicators) {
	if damage == 0 {
		m.reportSave(u)
		return
	}
	var hit wounds
	hit[kind] = damage
	hurt := hit.commit(m, u)
	display.AddDamageIndicator(u, hurt)
	m.RemoteDamageIndicator(u, hurt)
	m.defeated(u)
}

func (m *CombatModel) direct(i impact, display AddDamageIndicators) func(*ArmyUnit) {
	return m.createRemoteProjectileEffect(func(u *ArmyUnit) {
		hurt := wounds{DamageNormal: i.damage(u, ComputeRoll)}.commit(m, u)
		display.AddDamageIndicator(u, hurt)
		m.RemoteDamageIndicator(u, hurt)
		m.defeated(u)
	})
}

// Campaign wizards train for the next turn. A stand-alone arena has no
// persistent skill points. Neither caster recovers spent tactical skill.
func (a *Army) train(points int) {
	if p, ok := a.Player.(interface{ TrainFromLifeDrain(int) }); ok {
		p.TrainFromLifeDrain(points)
	}
}

func (m *CombatModel) lifeDrain(u *ArmyUnit, p ArmyPlayer, caster *ArmyUnit, penalty, die int, display AddDamageIndicators) {
	// The wizard targeting a unit manually can drain a Death creature.
	// The computer's target choice separately excludes those units.
	damage := die - effectiveResistance(u, data.DeathMagic) + penalty
	if damage <= 0 {
		m.reportSave(u)
		return
	}
	hurt := wounds{DamageUndead: damage}.commit(m, u)
	display.AddDamageIndicator(u, hurt)
	m.RemoteDamageIndicator(u, hurt)
	// Life Drain still grants the full roll, even for overkill.
	if caster != nil {
		m.drainHealing(caster, damage)
	} else {
		army := m.GetArmyForPlayer(p)
		army.train(3 * damage)
		m.remoteTraining(army, 3*damage)
	}
	m.defeated(u)
}
