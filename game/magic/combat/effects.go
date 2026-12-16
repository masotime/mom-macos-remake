package combat

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
)

// Effect describes presentation at 60 ticks per second. Spell targeting,
// eligibility, saves and damage still belong to CombatModel. The studio
// and the battlefield both sample these same clips at arbitrary ticks.
type Effect struct {
	Name   string
	Scope  EffectScope
	Realm  data.MagicType
	Status data.UnitEnchantment
	Flight int // time from entering the frame to contact
	Frames int // includes flight
}

type EffectScope string

const (
	Blessing      EffectScope = "Enchantment"
	Affliction    EffectScope = "Curse"
	StrikeOne     EffectScope = "Attack"
	Support       EffectScope = "Support"
	StrikeArmy    EffectScope = "Mass spell"
	Conjure       EffectScope = "Summon"
	TerrainEffect EffectScope = "Terrain"
	Battlefield   EffectScope = "Battlefield"
)

func LookupEffect(name string) Effect {
	switch name {
	case "Invisiblity":
		name = "Invisibility"
	case "Lion Heart":
		name = "Lionheart"
	case "Summon Demon":
		name = "Summon Demons"
	}
	return effectBook[name]
}

var effectBook = func() map[string]Effect {
	book := map[string]Effect{}
	put := func(e Effect) {
		if e.Name == "" || e.Frames <= e.Flight || book[e.Name].Name != "" {
			panic("invalid combat effect " + e.Name)
		}
		book[e.Name] = e
	}
	for name, status := range map[string]data.UnitEnchantment{
		"Resist Elements": data.UnitEnchantmentResistElements, "Giant Strength": data.UnitEnchantmentGiantStrength,
		"Stone Skin": data.UnitEnchantmentStoneSkin, "Elemental Armor": data.UnitEnchantmentElementalArmor,
		"Iron Skin": data.UnitEnchantmentIronSkin, "Regeneration": data.UnitEnchantmentRegeneration,
		"Resist Magic": data.UnitEnchantmentResistMagic, "Guardian Wind": data.UnitEnchantmentGuardianWind,
		"Spell Lock": data.UnitEnchantmentSpellLock, "Flight": data.UnitEnchantmentFlight,
		"Invisibility": data.UnitEnchantmentInvisibility, "Magic Immunity": data.UnitEnchantmentMagicImmunity,
		"Haste": data.UnitEnchantmentHaste, "Eldritch Weapon": data.UnitEnchantmentEldritchWeapon,
		"Flame Blade": data.UnitEnchantmentFlameBlade, "Immolation": data.UnitEnchantmentImmolation,
		"Chaos Channels": data.UnitEnchantmentChaosChannelsDemonWings,
		"Bless":          data.UnitEnchantmentBless, "Holy Weapon": data.UnitEnchantmentHolyWeapon,
		"Holy Armor": data.UnitEnchantmentHolyArmor, "Heroism": data.UnitEnchantmentHeroism,
		"True Sight": data.UnitEnchantmentTrueSight, "Lionheart": data.UnitEnchantmentLionHeart,
		"Invulnerability": data.UnitEnchantmentInvulnerability, "Righteousness": data.UnitEnchantmentRighteousness,
		"Cloak of Fear": data.UnitEnchantmentCloakOfFear, "Berserk": data.UnitEnchantmentBerserk,
		"Wraith Form": data.UnitEnchantmentWraithForm,
		"Web":         data.UnitCurseWeb, "Confusion": data.UnitCurseConfusion, "Vertigo": data.UnitCurseVertigo,
		"Mind Storm": data.UnitCurseMindStorm, "Creature Binding": data.UnitCurseCreatureBinding,
		"Shatter": data.UnitCurseShatter, "Warp Creature": data.UnitCurseWarpCreatureMelee,
		"Weakness": data.UnitCurseWeakness, "Black Sleep": data.UnitCurseBlackSleep, "Possession": data.UnitCursePossession,
	} {
		scope := Blessing
		if status.IsCurse() {
			scope = Affliction
		}
		put(Effect{name, scope, status.Magic(), status, 0, 60})
	}
	add := func(scope EffectScope, realm data.MagicType, frames int, names ...string) {
		for _, name := range names {
			put(Effect{Name: name, Scope: scope, Realm: realm, Frames: frames})
		}
	}
	for _, b := range []struct {
		name          string
		realm         data.MagicType
		flight, burst int
	}{
		{"Fire Bolt", data.ChaosMagic, 30, 24}, {"Fireball", data.ChaosMagic, 36, 36},
		{"Ice Bolt", data.NatureMagic, 27, 29}, {"Doom Bolt", data.ChaosMagic, 21, 35},
	} {
		put(Effect{Name: b.name, Scope: StrikeOne, Realm: b.realm, Flight: b.flight, Frames: b.flight + b.burst})
	}
	add(StrikeOne, data.ChaosMagic, 42, "Lightning Bolt", "Warp Wood")
	add(StrikeOne, data.ChaosMagic, 60, "Warp Lightning", "Disintegrate")
	add(StrikeOne, data.NatureMagic, 54, "Cracks Call", "Petrify")
	add(StrikeOne, data.SorceryMagic, 50, "Psionic Blast", "Banish")
	add(StrikeOne, data.LifeMagic, 54, "Star Fires", "Dispel Evil")
	add(StrikeOne, data.DeathMagic, 56, "Life Drain", "Word of Death")
	add(Support, data.LifeMagic, 54, "Healing")
	add(Support, data.SorceryMagic, 54, "Word of Recall", "Dispel Magic True")
	add(Support, data.ArcaneMagic, 54, "Recall Hero", "Dispel Magic")
	add(StrikeArmy, data.LifeMagic, 54, "Mass Healing", "Holy Word")
	add(StrikeArmy, data.DeathMagic, 60, "Death Spell")
	add(StrikeArmy, data.ChaosMagic, 60, "Flame Strike", "Call Chaos")

	add(Conjure, data.NatureMagic, 60, "Earth Elemental")
	add(Conjure, data.SorceryMagic, 60, "Phantom Warriors", "Phantom Beast", "Air Elemental")
	add(Conjure, data.ChaosMagic, 60, "Fire Elemental")
	add(Conjure, data.LifeMagic, 60, "Raise Dead")
	add(Conjure, data.DeathMagic, 60, "Animate Dead", "Summon Demons")
	add(Conjure, data.ArcaneMagic, 60, "Summoning Circle")
	add(TerrainEffect, data.NatureMagic, 72, "Earth to Mud")
	add(TerrainEffect, data.ChaosMagic, 42, "Disrupt")
	add(TerrainEffect, data.ChaosMagic, 64, "Wall of Fire", "Magic Vortex")
	add(TerrainEffect, data.DeathMagic, 64, "Wall of Darkness")
	add(Battlefield, data.NatureMagic, 90, "Entangle", "Call Lightning")
	add(Battlefield, data.SorceryMagic, 90, "Blur", "Counter Magic", "Mass Invisibility", "Disenchant True")
	add(Battlefield, data.ArcaneMagic, 90, "Disenchant Area")
	add(Battlefield, data.ChaosMagic, 90, "Metal Fires", "Warp Reality")
	add(Battlefield, data.LifeMagic, 90, "True Light", "Prayer", "High Prayer")
	add(Battlefield, data.DeathMagic, 90, "Terror", "Darkness", "Mana Leak", "Black Prayer", "Wrack")
	return book
}()

// Integration with the projectile queue. The optional delay is for a
// salvo, where several bolts can even land on the same company. Never
// replay a damage callback during scrubbing or while waiting for a bolt.
type spellClock struct {
	clip Effect
	tick int
}

func (p *Projectile) present(name string) *Projectile {
	p.fx = spellClock{clip: LookupEffect(name)}
	p.Exploding = p.fx.clip.Flight == 0
	if p.fx.clip.Name == "" {
		panic("unknown combat effect " + name)
	}
	return p
}

// Refine a shared factory (mass healing, targeted dispel or summons).
// Leave the headless combat system's own projectiles alone.
func (p *Projectile) asSpell(name string) *Projectile {
	if p.fx.clip.Name != "" {
		p.present(name)
	}
	return p
}

func (p *Projectile) advanceSpell() bool {
	p.fx.tick++
	p.Exploding = p.fx.tick >= p.fx.clip.Flight
	if p.fx.tick < p.fx.clip.Frames {
		return true
	}
	if p.fx.tick == p.fx.clip.Frames && p.Target != nil && p.Effect != nil {
		p.Effect(p.Target)
	}
	return false
}
