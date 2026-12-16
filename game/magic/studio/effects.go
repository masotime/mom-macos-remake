package studio

import (
	"fmt"

	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

const (
	unitsTab = iota
	spellsTab
	abilitiesTab
	statusTab
	combatTabs
)

func (t Take) tab() int {
	if t.Preview.Name == "" {
		return unitsTab
	}
	if t.Preview.Scope == combat.Technique {
		return abilitiesTab
	}
	if t.Preview.Scope == combat.Persistent {
		return statusTab
	}
	return spellsTab
}

func (t Take) canSwap() bool {
	return t.tab() == unitsTab || t.tab() == abilitiesTab && !t.soloHazard() || t.Preview.ArmyWide()
}

func (t Take) soloHazard() bool {
	if t.Preview.Scope != combat.Technique {
		return false
	}
	switch t.Preview.Name {
	case "Wall of Fire", "Vortex arc", "Vortex eye":
		return true
	}
	return false
}

func (t Take) hint() string {
	p := t.Preview
	switch {
	case p.Name == "":
		return ""
	case p.Scope == combat.Technique:
		if t.soloHazard() {
			return "The unit shows the point of contact."
		}
		return "Change the unit to compare the same ability."
	case p.ArmyWide():
		if t.View.Framing == combat.Pair || p.Name == "Call Lightning" {
			return "Allies below  ·  Enemies above"
		}
		return "Close view of the affected companies"
	case p.Scope == combat.TerrainEffect:
		if p.Name == "Magic Vortex" {
			return "See Abilities for vortex hits and arcs."
		}
		return ""
	case t.View.Framing == combat.Pair:
		return "Original on the left  ·  Effect on the right"
	case p.Scope == combat.Affliction && p.Name != "Web":
		return "Choose a result to compare a resisted cast."
	}
	return ""
}

type cast struct {
	actor, target units.Unit
	figures       int
}

func (t *Take) restoreCast() {
	if t.base != nil {
		chooseActor(t, t.base.actor)
		t.Target, t.View.Figures = t.base.target, t.base.figures
		t.base = nil
	}
}

// Pick an appropriate starting subject for effects whose eligibility
// or result would be hard to see on the ordinary pair. The studio still
// accepts other units for comparisons, even combinations illegal in play.
func (t *Take) castFor(e combat.Effect) {
	actor, target := t.Actor, t.Target
	if u, ok := e.Summon(); ok {
		actor = u
	} else {
		switch e.Name {
		case "Recall Hero":
			if actor.Race != data.RaceHero {
				actor = units.HeroBrax
			}
		case "Banish", "Creature Binding":
			if actor.Race != data.RaceFantastic {
				actor = units.GuardianSpirit
			}
		case "Dispel Evil", "Star Fires":
			if actor.Realm != data.DeathMagic && actor.Realm != data.ChaosMagic {
				actor = units.HellHounds
			}
		case "Mana Leak":
			if target.RangedAttackDamageType != units.DamageRangedMagical {
				target = units.Warlocks
			}
		case "Wrack", "Flame Strike", "Death Spell", "Call Chaos", "Entangle":
			if target.Equals(units.GuardianSpirit) {
				target = units.HighMenSwordsmen
			}
		case "Holy Word":
			if target.Equals(units.GuardianSpirit) {
				target = units.HellHounds
			}
		}
	}
	if !actor.Equals(t.Actor) || !target.Equals(t.Target) {
		t.base = &cast{t.Actor, t.Target, t.View.Figures}
		if !actor.Equals(t.Actor) {
			chooseActor(t, actor)
		}
		t.Target = target
	}
}

// ChooseEffect picks the cast, initial outcome and framing for both
// the interactive control and the offline inspection pass.
func (t *Take) ChooseEffect(e combat.Effect) {
	t.restoreCast()
	prior := t.Preview
	t.Preview = combat.Preview{Effect: e}
	if e.Scope == combat.Persistent {
		if prior.Scope == combat.Persistent {
			if prior.Also != e.Status {
				t.Preview.Also = prior.Also
			}
		} else {
			t.View.Framing = combat.Pair
		}
		return
	}
	if e.Scope == combat.Technique {
		chooseActor(t, e.Performer(t.Actor))
	} else {
		t.castFor(e)
	}
	if e.Scope == combat.TerrainEffect {
		t.View.Framing = combat.Company
	}
	if e.Name == "Call Lightning" && t.View.Framing == combat.Company {
		t.View.Framing = combat.Pair
	}
	if prior.Name == "" || prior.ArmyWide() != e.ArmyWide() || prior.Scope == combat.Technique || e.Scope == combat.Technique {
		t.View.Framing = combat.Company
		if e.ArmyWide() || e.Scope == combat.Technique {
			t.View.Framing = combat.Pair
		}
	}
}

var spellEffects = combat.SpellsForPreview()
var skillEffects = combat.Abilities()
var statusEffects = combat.Statuses()

func statusDetail(e combat.Effect) string {
	s := "Enchantment"
	if e.Status.IsCurse() {
		s = "Curse"
	}
	if e.Status.SpellName() == "Chaos Channels" {
		s = "Chaos Channels"
	}
	return e.Realm.String() + "  ·  " + s
}

func (s *Stage) additionalStatus() field {
	f := field{label: "Combine with", set: func(t *Take, k int) { t.Preview.Also = data.UnitEnchantment(k) }}
	f.add("None", "", 0, s.take.Preview.Also == data.UnitEnchantmentNone)
	for _, e := range statusEffects {
		if e.Status != s.take.Preview.Status {
			f.add(e.Name, statusDetail(e), int(e.Status), e.Status == s.take.Preview.Also)
		}
	}
	return f
}

func (s *Stage) effectField() field {
	list := spellEffects
	label := "Spell"
	if s.take.tab() == abilitiesTab {
		list = skillEffects
		label = "Ability"
	}
	if s.take.tab() == statusTab {
		list = statusEffects
		label = "Status"
	}
	f := field{label: label, set: func(t *Take, i int) { t.ChooseEffect(list[i]) }}
	for i, e := range list {
		detail := fmt.Sprintf("%s  ·  %s", e.Realm, e.Scope)
		if e.Name == "Chaos Channels" {
			detail = "Chaos  ·  via Call Chaos"
		}
		if e.Name == "Summon Demons" {
			detail = "Death  ·  Unit summon"
		}
		if e.Scope == combat.Persistent {
			detail = statusDetail(e)
		}
		if e.Scope == combat.Technique {
			detail = fmt.Sprintf("%d of %d  ·  %d frames", i+1, len(list), e.Frames)
		}
		f.add(e.Name, detail, i, s.take.Preview.Name == e.Name)
	}
	return f
}

func (a *App) switchTab(next int) error {
	t := a.stage.take
	cur := t.tab()
	if cur == next {
		return nil
	}
	a.tabs[cur] = t
	a.tour = false
	if a.tabs[next].Actor.Name != "" {
		return a.change(a.tabs[next])
	}
	t.restoreCast()
	switch next {
	case unitsTab:
		t.Preview = combat.Preview{}
		t.View.Framing = combat.Pair
	case spellsTab:
		t.ChooseEffect(combat.LookupEffect("Warp Creature"))
	case abilitiesTab:
		t.ChooseEffect(skillEffects[0])
	case statusTab:
		for _, e := range statusEffects {
			if e.Status == data.UnitEnchantmentHeroism {
				t.ChooseEffect(e)
				break
			}
		}
	}
	return a.change(t)
}

func (a *App) advance(delta int) error {
	f := a.fields[0]
	return a.pick(f, f.next(delta))
}
