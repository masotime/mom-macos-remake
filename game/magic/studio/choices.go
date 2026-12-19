package studio

import (
	"fmt"
	"slices"
	"strings"

	"github.com/kazzmir/master-of-magic/game/magic/banish"
	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

var directions = []string{"North", "North-east", "East", "South-east", "South", "South-west", "West", "North-west"}
var terrains = []string{"meadow", "desert", "upland", "tundra", "sea"}
var companions = []string{"From books", "Dove", "Scarab", "Snake", "Black cat", "Imp"}
var framing = []string{"Duel", "Formation", "One figure"}

type item struct {
	title, detail string
	key           int
}
type field struct {
	label    string
	items    []item
	selected int
	// Restrict quick cycling for spells. The searchable picker can jump
	// straight to an entry in any realm, changing both filters together.
	cycle []int
	set   func(*Take, int)
}

func (f field) next(delta int) int {
	n := len(f.items)
	if len(f.cycle) > 0 {
		pos := slices.Index(f.cycle, f.selected)
		return f.cycle[(pos+delta+len(f.cycle))%len(f.cycle)]
	}
	return (f.selected + delta + n) % n
}

func names(label string, choices []string, active int, set func(*Take, int)) field {
	f := field{label: label, selected: active, set: set}
	for k, name := range choices {
		f.items = append(f.items, item{name, "", k})
	}
	return f
}

func (f *field) add(title, detail string, key int, selected bool) {
	if selected {
		f.selected = len(f.items)
	}
	f.items = append(f.items, item{title, detail, key})
}

func capital(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func banners(label string, active data.BannerType, set func(*Take, int)) field {
	f := field{label: label, set: set}
	for _, b := range data.AllBanners() {
		f.add(capital(b.String()), "", int(b), b == active)
	}
	return f
}

func (s *Stage) spellsFor(realm data.MagicType, rank spellbook.SpellRarity) []int {
	var ids []int
	for i, sp := range s.spells.Spells {
		if sp.Magic == realm && sp.Rarity == rank && sp.Valid() {
			ids = append(ids, i)
		}
	}
	return ids
}

func (s *Stage) wizardField() field {
	t := s.take
	wiz := field{label: "Wizard", set: func(t *Take, k int) { t.Wizard = data.WizardBase(k) }}
	for _, w := range s.wizards {
		wiz.add(w.Name, "", int(w.Base), w.Base == t.Wizard)
	}
	return wiz
}

func (s *Stage) discoveryFields() []field {
	t := s.take
	wiz := s.wizardField()
	pet := names("Familiar", companions, int(t.Familiar), func(t *Take, k int) { t.Familiar = data.MagicType(k) })
	pet.items[0].detail = companions[s.wizard.FamiliarRealm()]
	for i := 1; i < len(companions); i++ {
		pet.items[i].detail = data.MagicType(i).String()
	}
	// Preserve a spell's position in a rarity band when switching realms.
	// The shorter Arcane bands have between one and five actual entries.
	sp := t.Spell
	band := s.spellsFor(sp.Magic, sp.Rarity)
	ordinal := max(0, slices.IndexFunc(band, func(i int) bool { return s.spells.Spells[i].Index == sp.Index }))
	selectBand := func(t *Take, realm data.MagicType, rank spellbook.SpellRarity) {
		matches := s.spellsFor(realm, rank)
		if len(matches) > 0 {
			t.Spell = s.spells.Spells[matches[min(ordinal, len(matches)-1)]]
		}
	}
	realm := field{label: "Realm", set: func(t *Take, k int) { selectBand(t, data.MagicType(k), t.Spell.Rarity) }}
	for _, r := range []data.MagicType{data.ArcaneMagic, data.NatureMagic, data.ChaosMagic, data.DeathMagic, data.LifeMagic, data.SorceryMagic} {
		realm.add(r.String(), "", int(r), r == sp.Magic)
	}
	rank := field{label: "Rarity", set: func(t *Take, k int) { selectBand(t, t.Spell.Magic, spellbook.SpellRarity(k)) }}
	for r := spellbook.SpellRarityCommon; r <= spellbook.SpellRarityVeryRare; r++ {
		rank.add(r.String(), "", int(r), r == sp.Rarity)
	}
	spell := field{label: "Spell", set: func(t *Take, k int) { t.Spell = s.spells.Spells[k] }}
	for i, x := range s.spells.Spells {
		if !x.Valid() {
			continue
		}
		if x.Magic == sp.Magic && x.Rarity == sp.Rarity {
			spell.cycle = append(spell.cycle, len(spell.items))
		}
		spell.add(x.DisplayName(), x.Magic.String()+"  ·  "+x.Rarity.String(), i, x.Index == sp.Index)
	}
	method := names("Source", []string{"Research", "Lair treasure"}, 0, func(t *Take, k int) { t.Treasure = k == 1 })
	if t.Treasure {
		method.selected = 1
	}
	return []field{wiz, pet, realm, rank, spell, method}
}

func unitPicker(label string, u units.Unit, set func(*Take, int)) field {
	f := field{label: label, set: set}
	for i, def := range units.AllUnits {
		detail := def.Race.String()
		if def.Race == data.RaceFantastic && def.Realm != data.MagicNone {
			detail = def.Realm.String() + "  ·  " + detail
		}
		f.add(def.Name, detail, i, u.Equals(def))
	}
	return f
}

func chooseActor(t *Take, actor units.Unit) {
	t.Actor = actor
	t.View.Figures = actor.GetVisibleCount()
	if t.View.Motion == combat.Shoot && actor.RangedAttackPower <= 0 {
		t.View.Motion = combat.Strike
	}
	if t.View.Motion == combat.Strike && actor.MeleeAttackPower == 0 && actor.RangedAttackPower > 0 {
		t.View.Motion = combat.Shoot
	}
}

func townRace(t Take, label string) field {
	race := field{label: label, set: func(t *Take, k int) { t.Race = data.Race(k) }}
	for _, r := range append(data.ArcanianRaces(), data.MyrranRaces()...) {
		race.add(r.String(), "", int(r), t.Race == r)
	}
	return race
}

func townPlane(t Take) field {
	return names("Plane", []string{"Arcanus", "Myrror"}, int(t.Plane), func(t *Take, k int) { t.Plane = data.Plane(k) })
}

func (s *Stage) fields() []field {
	t := s.take
	banner := banners("Banner", t.Banner, func(t *Take, k int) { t.Banner = data.BannerType(k) })
	switch t.Scene {
	case Discovery:
		return s.discoveryFields()
	case Summoning:
		return s.arrivalFields()
	case Mastery:
		scene := names("Sequence", []string{"Invocation", "Victory", "Defeat"}, int(t.Sequence), func(t *Take, k int) { t.Sequence = Sequence(k) })
		options := []field{s.wizardField(), scene}
		if t.Sequence == Invocation {
			rival := field{label: "Rival", set: func(t *Take, k int) { t.Rival = data.WizardBase(k) }}
			for _, w := range s.wizards {
				rival.add(w.Name, "", int(w.Base), w.Base == t.Rival)
			}
			options = append(options, rival)
		}
		return options
	case Banishment:
		attacker := field{label: "Invader", set: func(t *Take, k int) {
			t.Duel.Raiders = k < 0
			if !t.Duel.Raiders {
				t.Duel.Attacker = data.WizardBase(k)
			}
		}}
		defender := field{label: "Defender", set: func(t *Take, k int) { t.Duel.Defender = data.WizardBase(k) }}
		for _, w := range s.wizards {
			attacker.add(w.Name, "", int(w.Base), w.Base == t.Duel.Attacker && !t.Duel.Raiders)
			defender.add(w.Name, "", int(w.Base), w.Base == t.Duel.Defender)
		}
		attacker.add("Raiders", "", -1, t.Duel.Raiders)
		result := names("Outcome", []string{"Exile", "Last city lost", "Realm dissolved"}, int(t.Duel.Result), func(t *Take, k int) { t.Duel.Result = banish.Outcome(k) })
		pov := field{label: "Player", set: func(t *Take, k int) { t.Duel.HumanLoss = k == 1 }}
		if !t.Duel.Raiders {
			pov.add("Invader", "", 0, !t.Duel.HumanLoss)
		}
		pov.add("Defender", "", 1, t.Duel.HumanLoss)
		return []field{attacker, defender, result, pov}
	case TownMagic:
		return s.townFields()
	case Outpost:
		race, plane := townRace(t, "Settlers"), townPlane(t)
		site := field{label: "Terrain", set: func(t *Take, k int) { t.Terrain = terrain.TerrainType(k) }}
		for kind, label := range skin.FoundingTerrains {
			site.add(label, "", int(kind), t.Terrain == kind)
		}
		return []field{race, plane, banner, site}
	}
	a := unitPicker("Unit", t.Actor, func(t *Take, k int) { t.base = nil; chooseActor(t, units.AllUnits[k]) })
	b := unitPicker("Opponent", t.Target, func(t *Take, k int) { t.base = nil; t.Target = units.AllUnits[k] })
	action := field{label: "Action", set: func(t *Take, k int) { t.View.Motion = combat.Motion(k) }}
	for m := combat.Rest; m <= combat.Rotate; m++ {
		if m == combat.Shoot && t.Actor.RangedAttackPower <= 0 {
			continue
		}
		detail := ""
		if m == combat.Shoot {
			detail = t.Actor.Missile.String()
		}
		action.add(m.String(), detail, int(m), t.View.Motion == m)
	}
	facing := names("Facing", directions, int(t.View.Facing), func(t *Take, k int) { t.View.Facing = units.Facing(k) })
	frame := names("View", framing, int(t.View.Framing), func(t *Take, k int) { t.View.Framing = combat.Framing(k) })
	count := field{label: "Survivors", set: func(t *Take, k int) { t.View.Figures = k }}
	for i := 1; i <= t.Actor.GetVisibleCount(); i++ {
		count.add(fmt.Sprintf("%d of %d", i, t.Actor.GetVisibleCount()), "", i, i == t.View.Figures)
	}
	ground := field{label: "Terrain", set: func(t *Take, k int) { t.View.Terrain = terrains[k] }}
	for i, name := range terrains {
		ground.add(capital(name), "", i, t.View.Terrain == name)
	}
	zoom := field{label: "Zoom limit", set: func(t *Take, k int) { t.View.Zoom = float64(k) / 2 }}
	for k := 2; k <= 10; k++ {
		zoom.add(fmt.Sprintf("%g×", float64(k)/2), "", k, t.View.Zoom*2 == float64(k))
	}
	other := banners("Rival banner", t.Other, func(t *Take, k int) { t.Other = data.BannerType(k) })
	if t.Preview.Name != "" {
		if t.Preview.Scope == combat.Technique {
			if t.soloHazard() {
				b.label, other.label = "Unit", "Banner"
				return []field{s.effectField(), b, facing, zoom, ground, other}
			}
			frame = names("View", []string{"Duel", "Target only", "One each"}, int(t.View.Framing), frame.set)
			return []field{s.effectField(), a, b, facing, zoom, frame, ground, banner, other}
		}
		outcome := names("Outcome", t.Preview.Variants(), t.Preview.Variant, func(t *Take, k int) { t.Preview.Variant = k })
		if t.Preview.Scope == combat.TerrainEffect && t.Preview.Name != "Earth to Mud" {
			return []field{s.effectField(), outcome, ground, zoom}
		}
		if t.Preview.ArmyWide() {
			a.label, b.label = "Allies", "Enemies"
			frame = names("View", []string{"Both sides", "Targets", "One each"}, int(t.View.Framing), frame.set)
			if t.Preview.Name == "Call Lightning" {
				frame.items = nil
				frame.add("Both sides", "", int(combat.Pair), t.View.Framing == combat.Pair)
				frame.add("One each", "", int(combat.Single), t.View.Framing == combat.Single)
			}
			return []field{s.effectField(), outcome, a, b, zoom, ground, frame, facing}
		}
		frame = names("View", []string{"Compare", "Formation", "One figure"}, int(t.View.Framing), frame.set)
		if t.Preview.Name == "Earth to Mud" {
			return []field{s.effectField(), a, zoom, facing, ground, count, banner}
		}
		if t.Preview.Scope == combat.Persistent {
			outcome = s.additionalStatus()
		}
		if _, locked := t.Preview.Summon(); locked {
			a = names("Summoned unit", []string{t.Actor.Name}, 0, func(t *Take, k int) {})
		}
		return []field{s.effectField(), outcome, a, frame, zoom, facing, ground, count, banner}
	}
	return []field{a, b, action, frame, facing, zoom, count, ground, banner, other}
}
