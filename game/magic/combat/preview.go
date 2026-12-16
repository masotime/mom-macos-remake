package combat

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// A Preview is a fixed illustration of one possible outcome. It samples
// the real cast clock without submitting an order or rerolling a save.
type Preview struct {
	Effect
	Variant int
	Also    data.UnitEnchantment
}

type Moment struct {
	Start, Frame int
	Label        string
}

func SpellsForPreview() []Effect {
	out := slices.Collect(maps.Values(effectBook))
	out = slices.DeleteFunc(out, func(e Effect) bool { return e.Name == "Summoning Circle" })
	slices.SortFunc(out, func(a, b Effect) int { return strings.Compare(a.Name, b.Name) })
	return out
}

// Persistent previews inspect the ongoing graphic, including overland
// enchantments brought into combat. They do not imply combat castability.
const Persistent EffectScope = "Status"

func Statuses() []Effect {
	var all []Effect
	for status := data.UnitEnchantmentGiantStrength; status <= data.UnitCurseWeb; status++ {
		all = append(all, Effect{Name: skin.EffectLabel(status), Status: status, Realm: status.Magic(), Scope: Persistent, Frames: 144})
	}
	slices.SortFunc(all, func(a, b Effect) int { return strings.Compare(a.Name, b.Name) })
	return all
}

func (e Effect) Summon() (units.Unit, bool) {
	switch e.Name {
	case "Phantom Warriors":
		return units.PhantomWarrior, true
	case "Phantom Beast":
		return units.PhantomBeast, true
	case "Fire Elemental":
		return units.FireElemental, true
	case "Earth Elemental":
		return units.EarthElemental, true
	case "Air Elemental":
		return units.AirElemental, true
	case "Summon Demons":
		return units.Demon, true
	}
	return units.Unit{}, false
}

func (e Effect) ArmyWide() bool { return e.Scope == StrikeArmy || e.Scope == Battlefield }

var chaosResults = []string{"No effect", "Healing", "Chaos Channels", "Warp Creature", "Fire Bolt", "Warp Lightning", "Doom Bolt", "Disintegrate"}

func (e Effect) Variants() []string {
	if e.Scope == Persistent {
		return []string{"Active"}
	}
	if e.Scope == Technique {
		return []string{"Single exchange"}
	}
	switch e.Name {
	case "Warp Creature":
		return []string{"Melee reduced", "Defense reduced", "Resistance reduced", "Resisted", "With Holy Weapon"}
	case "Chaos Channels":
		return []string{"Demon wings", "Demon skin", "Fire breath"}
	case "Call Chaos":
		return append([]string{"Mixed results"}, chaosResults...)
	case "Call Lightning":
		return []string{"3 strikes", "4 strikes", "5 strikes", "5 on one company"}
	case "Wrack", "Terror":
		return []string{"Affects three", "One target fails", "All resist"}
	case "Mass Invisibility", "Invisibility":
		return []string{"Translucent", "Hidden from enemy"}
	case "Dispel Magic", "Dispel Magic True":
		return []string{"Remove curse", "Remove boon", "Spell holds", "Dispel vortex"}
	case "Disenchant Area", "Disenchant True":
		return []string{"Remove effects", "Effects hold"}
	case "Disrupt":
		return []string{"Wall falls", "Wall stands"}
	case "Magic Vortex":
		return []string{"Moving", "Stationary"}
	case "Web":
		return []string{"Bound", "Break free"}
	case "Warp Wood":
		return []string{"Ammunition lost"}
	case "Cracks Call", "Petrify", "Banish", "Disintegrate", "Word of Death", "Dispel Evil", "Holy Word", "Death Spell":
		return []string{"Defeated", "Survives"}
	case "Healing", "Mass Healing", "Regeneration":
		return []string{"Restore a figure", "Full company"}
	case "Recall Hero", "Word of Recall":
		return []string{"Recalled"}
	case "Possession", "Creature Binding":
		return []string{"Control changes", "Resisted"}
	}
	switch e.Scope {
	case Affliction:
		return []string{"Cursed", "Resisted", "With Holy Weapon"}
	case Blessing:
		return []string{"Enchanted", "With Weakness"}
	case StrikeOne, StrikeArmy:
		return []string{"Hit", "Blocked", "Defeated"}
	case Conjure:
		return []string{"Emerge"}
	}
	return []string{"Cast"}
}

func (p Preview) result() string { return p.Variants()[p.Variant] }

func (p Preview) Start() int {
	if p.Scope == Technique {
		return 21
	}
	return 12
}

func (p Preview) bolts() int { return min(5, p.Variant+3) }

func (p Preview) repeat() bool {
	switch p.Name {
	case "Call Lightning", "Wrack", "Mana Leak", "Terror", "Regeneration":
		return true
	}
	return false
}

// A round boundary is compressed to a short pause. Individual clip
// lengths and the spacing within a lightning salvo are those of live play.
func (p Preview) nextRound() int { return p.Start() + p.Frames + 32 }

func (p Preview) end() int {
	end := p.Start() + p.Frames
	if p.Name == "Call Chaos" {
		return end + 60
	}
	if p.repeat() {
		if p.Name == "Call Lightning" {
			return p.nextRound() + (p.bolts()-1)*lightningInterval + LookupEffect("Lightning Bolt").Frames
		}
		return p.nextRound() + 36
	}
	return end
}

func (p Preview) Duration() int {
	if p.Scope == Persistent {
		return p.Start() + p.Frames
	}
	if p.Scope == Technique {
		return p.end() + 26
	}
	return p.end() + 70
}

const breakFreeAt = 38

func (p Preview) Moments() []Moment {
	s := p.Start()
	m := []Moment{{0, 0, "Before"}}
	if p.Scope == Persistent {
		return append(m, Moment{s, 22, "Active"}, Moment{50, 72, "Midpoint"}, Moment{98, 123, "Second pulse"})
	}
	if p.Scope == Technique {
		m = append(m, Moment{s, s + p.Frames/3, "Contact"}, Moment{s + p.Frames/2, s + p.Frames*2/3, "Reaction"})
	} else if p.Flight > 0 {
		m = append(m, Moment{s, s + p.Flight*3/4, "Flight"}, Moment{s + p.Flight, s + p.Flight + (p.Frames-p.Flight)/2, "Impact"})
	} else {
		title := "Cast"
		if p.Scope == Conjure {
			title = "Emerge"
		}
		m = append(m, Moment{s, s + p.Frames/2, title})
	}
	end := p.end()
	switch {
	case p.Name == "Call Lightning":
		for i := range p.bolts() {
			t := p.nextRound() + i*lightningInterval
			m = append(m, Moment{t, t + 12, fmt.Sprintf("Bolt %d", i+1)})
		}
	case p.repeat():
		m = append(m, Moment{p.nextRound(), p.nextRound() + 18, "Next round"})
	case p.Name == "Call Chaos":
		m = append(m, Moment{s + p.Frames, s + p.Frames + 34, "Outcomes"})
	case p.Flight == 0 && p.Scope != Technique:
		m = append(m, Moment{s + p.Frames*3/4, s + p.Frames*5/6, "Resolve"})
	}
	if p.Scope != Technique {
		switch p.result() {
		case "Break free":
			m = append(m, Moment{end, end + 18, "Bound"})
			end += breakFreeAt
		case "Defeated", "Hit":
			m = append(m, Moment{end, end + 16, "Casualties"})
			end += LostUnitsMax
		}
	}
	return append(m, Moment{end, end + min(19, p.Duration()-end-1), "After"})
}

func (e Effect) SpellSound(spells spellbook.Spells) (int, bool) {
	if e.Name == "Summon Demons" {
		return makeSummonDemonSpell().Sound, true
	}
	for _, sp := range spells.Spells {
		if LookupEffect(sp.Name).Name == e.Name {
			return sp.Sound, true
		}
	}
	return -1, false
}

func (p Preview) SoundTicks() []int {
	if p.Scope == Persistent {
		return nil
	}
	result := []int{p.Start()}
	if p.Scope == Technique {
		result[0] = 9
	}
	if p.Name == "Call Lightning" {
		for i := range p.bolts() {
			result = append(result, p.nextRound()+i*lightningInterval)
		}
	}
	return result
}

func (p Preview) chaos(index int) Effect {
	if p.Variant == 0 {
		return LookupEffect([]string{"Fire Bolt", "Warp Creature", "Healing"}[index])
	}
	return LookupEffect(chaosResults[p.Variant-1])
}

// Persistent effects live on the same unit fields as in a battle. Rebuild
// from the selected result on each draw so seeking backwards is reversible.
func (p Preview) status(u *ArmyUnit, elapsed int) {
	e := p.Status
	v := p.result()
	switch v {
	case "Resisted":
		return
	case "With Weakness":
		u.Curses = []data.UnitEnchantment{data.UnitCurseWeakness}
	case "With Holy Weapon":
		u.Enchantments = []data.UnitEnchantment{data.UnitEnchantmentHolyWeapon}
	case "Defense reduced":
		e = data.UnitCurseWarpCreatureDefense
	case "Resistance reduced":
		e = data.UnitCurseWarpCreatureResistance
	case "Demon skin":
		e = data.UnitEnchantmentChaosChannelsDemonSkin
	case "Fire breath":
		e = data.UnitEnchantmentChaosChannelsFireBreath
	case "Break free":
		if elapsed >= p.Frames+breakFreeAt {
			return
		}
	}
	if elapsed < p.Frames || e == data.UnitEnchantmentNone {
		return
	}
	addStatus(u, e)
}

func addStatus(u *ArmyUnit, e data.UnitEnchantment) {
	if e == data.UnitEnchantmentNone {
		return
	}
	if e.IsCurse() {
		u.Curses = append(u.Curses, e)
		if e == data.UnitCurseWeb {
			u.WebHealth = 12
		}
	} else {
		u.Enchantments = append(u.Enchantments, e)
	}
}
