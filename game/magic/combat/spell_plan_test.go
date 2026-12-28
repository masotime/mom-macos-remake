package combat

import (
	"math/rand/v2"
	"os"
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	playerlib "github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
	"github.com/kazzmir/master-of-magic/lib/lbx"
	"github.com/kazzmir/master-of-magic/lib/set"
)

func planningField(all spellbook.Spells) *CombatModel {
	a, b := makeTestCombatPlayer(false), makeTestCombatPlayer(false)
	a.Mana, b.Mana = 500, 500
	a.Wizard.Banner, b.Wizard.Banner = data.BannerRed, data.BannerBlue
	offense, defense := &Army{Player: a}, &Army{Player: b}
	for _, u := range []units.Unit{units.HighMenSpearmen, units.OrcCavalry, units.Warlocks} {
		offense.AddUnit(units.MakeOverworldUnit(u, 1, 1, data.PlaneArcanus))
	}
	for _, u := range []units.Unit{units.HighMenSwordsmen, units.HighMenBowmen, units.HellHounds} {
		defense.AddUnit(units.MakeOverworldUnit(u, 1, 1, data.PlaneArcanus))
	}
	m := MakeCombatModel(all, defense, offense, CombatLandscapeGrass, data.PlaneArcanus, ZoneType{}, data.MagicNone, 1, 1, make(chan CombatEvent, 500), nil)
	offense.ManaPool, defense.ManaPool = 250, 250
	offense.Range, defense.Range = fraction.FromInt(1), fraction.FromInt(1)
	return m
}

func TestBattleSpellChoice(t *testing.T) {
	for i, v := range []int{25, 33, 66, 67, 300, 400} {
		if battleMode(v, 100) != i {
			t.Errorf("ratio %d: %d", v, battleMode(v, 100))
		}
	}
	m := planningField(spellbook.Spells{})
	a := m.AttackingArmy
	p := a.Player.(*playerlib.Player)
	heal := spellbook.Spell{Name: "Healing", CastCost: 10, SpellType: 5, Magic: data.LifeMagic}
	p.KnownSpells.AddSpell(heal)
	system := &ProxySpellSystem{Model: m}
	if m.doAiCast(system, a) || !a.considered {
		t.Fatal("no target")
	}
	weak := a.units[0]
	weak.TakeDamage(2, DamageNormal)
	if _, ok := m.castingTarget(a, heal); ok {
		t.Fatal("expected threshold of three")
	}
	weak.TakeDamage(1, DamageNormal)
	if m.doAiCast(system, a) {
		t.Fatal("decision repeated in a round")
	}
	m.NextTurn()
	if !m.doAiCast(system, a) || p.Mana != 490 || a.ManaPool != 240 {
		t.Fatalf("wizard cast %v mana %d pool %d", a.Casted, p.Mana, a.ManaPool)
	}
	if m.doAiCast(system, a) {
		t.Fatal("second cast")
	}
}

func TestHeroSpellScoringOrder(t *testing.T) {
	ice := spellbook.Spell{Index: 13, Name: "Ice Bolt", SpellType: 22, CastCost: 10, Magic: data.NatureMagic, Eligibility: spellbook.EligibilityCombatOnly}
	fire := spellbook.Spell{Index: 83, Name: "Fire Bolt", SpellType: 22, CastCost: 5, Magic: data.ChaosMagic, Eligibility: spellbook.EligibilityCombatOnly}
	all := spellbook.Spells{Spells: []spellbook.Spell{fire, ice}}
	m := planningField(all)
	a := m.AttackingArmy
	a.Player.(*playerlib.Player).KnownSpells = all
	u := a.units[0]
	u.Unit = hero.MakeHeroSimple(hero.HeroMalleus)
	u.InitializeSpells(all, a.Player, false)
	u.CastingSkill = 10

	// Both bolts have the same weight. The wizard considers Ice first,
	// then Fire. Malleus gets another Fire roll from his personal list.
	draws := 0
	best, _ := m.planCast(a, u, func(n int) int {
		if n != 20 {
			return n - 1
		}
		draws++
		return []int{10, 0, 19}[draws-1]
	})
	if best.Name != fire.Name || draws != 3 || len(u.Spells.Spells) != 2 {
		t.Fatalf("chose %s after %d draws with %d visible spells", best.Name, draws, len(u.Spells.Spells))
	}
}

func TestBattleSpellChargesAndMana(t *testing.T) {
	bolt := spellbook.Spell{Name: "Doom Bolt", Magic: data.ChaosMagic, CastCost: 40, SpellType: 4}
	m := planningField(spellbook.Spells{Spells: []spellbook.Spell{bolt}})
	a := m.AttackingArmy
	u := a.units[2]
	system := &ProxySpellSystem{Model: m}
	left := u.SpellCharges[bolt]
	u.MovesLeft = fraction.FromInt(1)
	m.aiImmobile = 3
	if left == 0 || !m.castUnitSpell(system, u) || u.SpellCharges[bolt] != left-1 || u.CastingSkill != 0 || !u.MovesLeft.IsZero() || !u.Casted || a.Casted || a.Player.GetMana() != 500 {
		t.Fatalf("charge %d -> %d, skill %v, wizard %v", left, u.SpellCharges[bolt], u.CastingSkill, a.Casted)
	}
	if !u.chargeTarget || u.previousTarget == nil || len(m.Projectiles) != 1 || u.previousTarget != m.Projectiles[0].Target || m.aiImmobile != 3 {
		t.Fatal("innate charge lost its actual target or counted as a skill cast")
	}
	v := a.units[0]
	v.previousTarget = m.DefendingArmy.units[0]
	v.Spells.AddSpell(bolt)
	v.CastingSkill = 45
	if !m.castUnitSpell(system, v) || v.CastingSkill != 5 || m.castUnitSpell(system, v) || a.Casted {
		t.Fatalf("caster skill %v", v.CastingSkill)
	}
	m.CurrentTurn = 2
	if v.previousTarget != v || v.chargeTarget || m.aiImmobile != -1 || m.engagedStrength(a, []*ArmyUnit{v}) != v.battleValue() {
		t.Fatal("caster did not count as active for the next odds review")
	}
}

func TestRevivalPlacementKeepsChosenCasualty(t *testing.T) {
	for _, count := range []int{1, 2} {
		m := planningField(spellbook.Spells{})
		a := m.AttackingArmy
		a.Player.(*playerlib.Player).Human = true
		var fallen *ArmyUnit
		for i := range count {
			fallen = a.units[0]
			fallen.Unit.AddExperience(10 + i)
			fallen.Unit.AddEnchantment(data.UnitEnchantmentEndurance)
			fallen.TakeDamage(fallen.GetHealth(), DamageNormal)
			m.KillUnit(fallen)
		}
		paid := false
		raise := spellbook.Spell{Name: "Raise Dead", Magic: data.LifeMagic, CastCost: 35}
		m.InvokeSpell(&ProxySpellSystem{Model: m}, a, nil, raise, func(bool) { paid = true })
		if count == 2 {
			if len(m.Events) == 0 {
				t.Fatal("missing casualty list")
			}
			choices := (<-m.Events).(*CombatSelectTargets)
			choices.Select(choices.Targets[1])
		}
		if len(m.Events) != 1 {
			t.Fatal("expected a placement cursor")
		}
		cursor := (<-m.Events).(*CombatEventSelectTile)
		if cursor.Revival != fallen || paid || !fallen.Unit.HasEnchantment(data.UnitEnchantmentEndurance) {
			t.Fatal("a preview must preserve the casualty and cost nothing")
		}
		if count == 1 && (revivalName(fallen) != "High Men Spearmen  ·  10 XP" || revivalSummary(fallen) != "4 of 8 figures  ·  Will lose Endurance") {
			t.Fatal(revivalName(fallen), revivalSummary(fallen))
		}
		if !cursor.CanTarget(fallen.X, fallen.Y) {
			t.Fatal("original square should be free")
		}
		cursor.SelectTile(fallen.X, fallen.Y)
		if !paid || fallen.Figures() != fallen.GetCount()/2 || fallen.Unit.HasEnchantment(data.UnitEnchantmentEndurance) {
			t.Fatal("revived unit did not match the preview")
		}
	}
}

func TestBattleSpellRevival(t *testing.T) {
	m := planningField(spellbook.Spells{})
	a := m.AttackingArmy
	raise := spellbook.Spell{Name: "Raise Dead", Magic: data.LifeMagic, CastCost: 50}
	for _, u := range []*ArmyUnit{a.units[0], a.units[1]} {
		u.TakeDamage(u.GetHealth(), DamageNormal)
		m.KillUnit(u)
	}
	if len(m.deadTargets(a, false)) != 2 {
		t.Fatal("targets")
	}
	m.InvokeSpell(&ProxySpellSystem{Model: m}, a, nil, raise, func(bool) {})
	if !a.Casted || len(a.units) != 2 || len(a.KilledUnits) != 1 {
		t.Fatal("AI failed to choose a unit")
	}
	for len(m.Events) > 0 {
		switch (<-m.Events).(type) {
		case *CombatSelectTargets, *CombatEventSelectTile:
			t.Fatal("AI requested a human action")
		}
	}
	for len(a.units) < 9 {
		a.AddUnit(units.MakeOverworldUnit(units.HighMenSpearmen, 1, 1, data.PlaneArcanus))
	}
	if _, ok := m.castingTarget(a, raise); ok {
		t.Fatal("full army")
	}
}

func prepareBerserk(m *CombatModel, u *ArmyUnit) {
	d := m.DefendingArmy.units[0]
	m.setTileUnit(d.X, d.Y, nil)
	d.X, d.Y = u.X, u.Y-1
	m.setTileUnit(d.X, d.Y, d)
	u.previousTarget, u.MovesLeft = d, fraction.FromInt(1)
}

func retailCastField(all spellbook.Spells, s spellbook.Spell) (*CombatModel, *Army) {
	m := planningField(all)
	a := m.AttackingArmy
	town := &city.City{Buildings: set.NewSet(building.BuildingFortress)}
	switch s.Name {
	case "Berserk":
		prepareBerserk(m, a.units[0])
	case "True Light":
		m.DefendingArmy.units[0].Unit.SetUndead()
	case "Darkness":
		a.units[0].Unit.SetUndead()
	case "Wall of Fire", "Wall of Darkness":
		a = m.DefendingArmy
		m.Zone.City = town
	case "Word of Recall", "Recall Hero":
		town.AddBuilding(building.BuildingSummoningCircle)
		a.Player.(*playerlib.Player).AddCity(town)
		for _, member := range []units.StackUnit{hero.MakeHeroSimple(hero.HeroBrax), units.MakeOverworldUnit(units.GreatDrake, 1, 1, data.PlaneArcanus)} {
			u := a.AddUnit(member)
			u.Team, u.Model, u.X, u.Y = TeamAttacker, m, 10+len(a.units), 15
			m.setTileUnit(u.X, u.Y, u)
		}
	case "Disrupt":
		createCityWall(m.Tiles, TownCenterX, TownCenterY, 4)
	}
	a.units[0].TakeDamage(4, DamageNormal)
	m.DefendingArmy.units[0].AddEnchantment(data.UnitEnchantmentHolyArmor)
	dead := a.units[1]
	dead.TakeDamage(dead.GetHealth(), DamageNormal)
	m.KillUnit(dead)
	return m, a
}

func TestRetailBattleSpells(t *testing.T) {
	root := os.Getenv("MOM_DATA")
	if root == "" {
		t.Skip("set MOM_DATA for the retail spell list")
	}
	all, err := spellbook.ReadSpellsFromCache(lbx.CacheFromPath(root))
	if err != nil {
		t.Fatal(err)
	}
	accepted := 0
	for _, s := range all.CombatSpells(true).Spells {
		if !s.Valid() {
			continue
		}
		m, a := retailCastField(all, s)
		if _, ok := m.castingTarget(a, s); !ok {
			t.Errorf("no suitable target for %s", s.Name)
			continue
		}
		called := 0
		system := &ProxySpellSystem{Model: m}
		m.InvokeSpell(system, a, nil, s, func(ok bool) { called++ })
		if called != 1 || !a.Casted {
			t.Errorf("%s paid %d times", s.Name, called)
			continue
		}
		(&ProxyActions{Model: m}).DoProjectiles()
		for len(m.Events) > 0 {
			switch (<-m.Events).(type) {
			case *CombatSelectTargets, *CombatEventSelectTile, *CombatEventSelectUnit:
				t.Errorf("%s requested human input", s.Name)
			}
		}
		finishTacticalBattle(t, m, s.Name)
		accepted++
	}
	t.Logf("%d casts", accepted)
	if accepted != 92 {
		t.Fatal("unexpected coverage drop")
	}
	m := planningField(all)
	a := m.AttackingArmy
	p := a.Player.(*playerlib.Player)
	p.KnownSpells = all
	rng := rand.New(rand.NewPCG(7, 31))
	choices := map[string]bool{}
	for i := range 200 {
		a.ManaPool = 10 + i
		s, _ := m.planCast(a, nil, rng.IntN)
		if !s.Valid() {
			t.Fatal("missing order")
		}
		choices[s.Name] = true
	}
	if len(choices) < 3 {
		t.Errorf("no response to changing skill: %v", choices)
	}
	t.Logf("%d spells chosen at different skill levels", len(choices))
}

func TestAutoHeroismPromotions(t *testing.T) {
	spell := spellbook.Spell{Name: "Heroism", SpellType: 15}
	for mask := range 4 {
		m := planningField(spellbook.Spells{})
		p := m.AttackingArmy.Player.(*playerlib.Player)
		if mask&1 != 0 {
			p.Wizard.Retorts = []data.Retort{data.RetortWarlord}
		}
		if mask&2 != 0 {
			p.AddEnchantment(data.EnchantmentCrusade)
		}
		for _, u := range []*ArmyUnit{m.AttackingArmy.units[0], m.AttackingArmy.AddUnit(hero.MakeHeroSimple(hero.HeroBrax))} {
			u.Model, u.Team = m, TeamAttacker
			u.Unit.SetExperienceInfo(p.MakeExperienceInfo())
			u.Unit.AddExperience(60)
			if u.targetRating(spell, true) < 0 {
				t.Errorf("mask %d rejected %s with 60 XP at rank %d", mask, u.Unit.GetName(), u.GetExperienceData().ToInt())
			}
			u.AddEnchantment(data.UnitEnchantmentHeroism)
			if u.targetRating(spell, true) >= 0 {
				t.Fatal("AI would cast Heroism twice")
			}
			u.dispelEnchantment(data.UnitEnchantmentHeroism)
			u.Unit.AddExperience(60)
			if u.targetRating(spell, true) >= 0 {
				t.Fatal("AI would cast Heroism at 120 earned XP")
			}
		}
	}
}

func TestCombatBeneficialTargets(t *testing.T) {
	m := planningField(spellbook.Spells{})
	a := m.AttackingArmy
	h := a.AddUnit(hero.MakeHeroSimple(hero.HeroBrax))
	h.Model, h.Team = m, TeamAttacker
	boost := spellbook.Spell{Name: "Heroism", SpellType: 15}
	if h.targetRating(boost, true) < 0 || !h.canReceive(boost) {
		t.Fatal("excluded novice hero")
	}
	if m.DefendingArmy.units[2].canReceive(boost) {
		t.Fatal("fantastic unit got Heroism")
	}
	u := a.units[0]
	base := u.GetDefense()
	u.AddEnchantment(data.UnitEnchantmentStoneSkin)
	if !u.canReceive(spellbook.Spell{Name: "Iron Skin"}) {
		t.Fatal("cannot upgrade")
	}
	u.AddEnchantment(data.UnitEnchantmentIronSkin)
	if u.GetDefense() != base+5 || u.canReceive(spellbook.Spell{Name: "Iron Skin"}) {
		t.Fatal("skin effects stacked or could be duplicated")
	}
}
func TestCombatAreaChoice(t *testing.T) {
	m := planningField(spellbook.Spells{})
	mud := spellbook.Spell{Name: "Earth to Mud"}
	a := m.AttackingArmy
	x, y, ok := m.spellSquare(a, mud, nil)
	if !ok || y > 13 {
		t.Fatalf("mud landed near allies: %d %d", x, y)
	}
	m.Landscape = CombatLandscapeWater
	if _, ok := m.castingTarget(a, mud); ok {
		t.Fatal("mud at sea")
	}
}

func TestMudTargetsInBattlefieldOrder(t *testing.T) {
	m := planningField(spellbook.Spells{})
	m.Zone.Site = &BattleSite{}
	a, d := m.AttackingArmy, m.DefendingArmy
	mud := spellbook.Spell{Name: "Earth to Mud"}
	place := func(u *ArmyUnit, x, y int) {
		p := boardPoint(x, y)
		u.X, u.Y = p.X, p.Y
	}
	for i, u := range a.units {
		place(u, 15, 10+i)
	}
	d.units = d.units[:2]
	place(d.units[0], 8, 10)
	place(d.units[1], 8, 11)
	check := func(x, y int) {
		t.Helper()
		p := boardPoint(x, y)
		bx, by, ok := m.spellSquare(a, mud, nil)
		if !ok || bx != p.X || by != p.Y {
			t.Fatalf("mud target (%d,%d), ok %t, want %v", bx, by, ok, p)
		}
	}
	// Equal scores. The earlier DOS row is farther right in HD.
	check(8, 10)
	place(d.units[1], 7, 12)
	check(7, 11)
	// Invisible ground troops still affect an area spell. Aimed attacks
	// on that same unit must continue to require a visible target.
	d.units[1].Unit.AddEnchantment(data.UnitEnchantmentInvisibility)
	if a.sees(d.units[1]) {
		t.Fatal("expected the second unit to be hidden")
	}
	check(7, 11)
}

func TestRecallGate(t *testing.T) {
	m := strategicFixture(true, units.HighMenSpearmen, units.HighMenSpearmen)
	a := m.AttackingArmy
	p := a.Player.(*playerlib.Player)
	if m.recallWarning(a, "Word of Recall") == "" {
		t.Fatal("banished wizard should have no destination")
	}
	town := &city.City{Buildings: set.NewSet(building.BuildingSummoningCircle), Plane: data.PlaneMyrror}
	p.AddCity(town)
	if m.recallWarning(a, "Word of Recall") != "" || m.recallWarning(a, "Recall Hero") == "" {
		t.Fatal("no hero to recall")
	}
	a.AddUnit(hero.MakeHeroSimple(hero.HeroBrax))
	p.AddEnchantment(data.EnchantmentPlanarSeal)
	if m.recallWarning(a, "Recall Hero") != "" || m.recallWarning(a, "Word of Recall") != "" {
		t.Fatal("blocked hero on other plane")
	}
	m.Zone = ZoneType{City: &city.City{Plane: data.PlaneArcanus}}.forBattle()
	if m.recallWarning(a, "Recall Hero") != "" {
		t.Fatal("same coordinates on the other plane")
	}
	m.Zone = ZoneType{City: town}.forBattle()
	if m.recallWarning(a, "Recall Hero") == "" || m.recallWarning(a, "Word of Recall") != "" {
		t.Fatal("1.31 checks the battlefield only for Recall Hero")
	}
}

func TestWizardDispelDuringUnitTurn(t *testing.T) {
	for _, name := range []string{"Disenchant Area", "Disenchant True", "Dispel Magic", "Dispel Magic True"} {
		for _, auto := range []bool{false, true} {
			m := planningField(spellbook.Spells{})
			m.DefendingArmy.Player.(*playerlib.Player).Human = true
			m.DefendingArmy.Auto = auto
			s := spellbook.Spell{Name: name, CastCost: 10, Magic: data.ArcaneMagic, SpellType: 19}
			if name == "Dispel Magic" || name == "Dispel Magic True" {
				s.SpellType = 18
			}
			m.AttackingArmy.Player.(*playerlib.Player).KnownSpells.AddSpell(s)
			u := m.DefendingArmy.units[2]
			m.ApplyCreatureBinding(u)
			u.AddCurse(data.UnitCurseWeakness)
			m.Turn, m.SelectedUnit = TeamAttacker, u
			moves, last := u.MovesLeft, u.LastTurn
			m.Update(&ProxySpellSystem{Model: m}, &ProxyActions{Model: m}, false, 0, 0)
			if !m.AttackingArmy.Casted || u.controller() != TeamDefender {
				t.Fatalf("%s (auto %t) did not free the selected unit", name, auto)
			}
			if u.MovesLeft != moves || u.LastTurn != last || m.Turn != TeamAttacker || m.SelectedUnit == nil || m.SelectedUnit.controller() != m.Turn {
				t.Fatalf("%s (auto %t) spent the freed unit's turn or left the wrong side selected", name, auto)
			}
		}
	}
}

func recallBattle(control string, caster Team) (*CombatModel, *ArmyUnit) {
	a, b := &Army{Player: makeTestCombatPlayer(false)}, &Army{Player: makeTestCombatPlayer(true)}
	p := a.Player.(*playerlib.Player)
	p.Mana, p.Wizard.Banner = 250, data.BannerBlue
	p.AddCity(&city.City{Buildings: set.NewSet(building.BuildingSummoningCircle)})
	s := spellbook.Spell{Name: "Word of Recall", CastCost: 20, Magic: data.SorceryMagic, SpellType: 1}
	var u *ArmyUnit
	switch control {
	case "own unit":
		u = a.AddUnit(units.MakeOverworldUnit(units.GreatDrake, 1, 1, data.PlaneArcanus))
	case "Possession":
		s.Name, s.Magic = "Recall Hero", data.ArcaneMagic
		u = b.AddUnit(hero.MakeHeroSimple(hero.HeroBrax))
	default:
		u = b.AddUnit(units.MakeOverworldUnit(units.GreatDrake, 1, 1, data.PlaneArcanus))
	}
	p.KnownSpells.AddSpell(s)
	for _, army := range []*Army{a, b} {
		army.AddUnit(units.MakeOverworldUnit(units.HighMenSpearmen, 1, 1, data.PlaneArcanus))
	}
	attacker, defender := a, b
	if caster == TeamDefender {
		attacker, defender = b, a
	}
	m := MakeCombatModel(spellbook.Spells{}, defender, attacker, CombatLandscapeGrass, data.PlaneArcanus, ZoneType{}, data.MagicNone, 1, 1, make(chan CombatEvent, 100), nil)
	a.ManaPool, a.Range = 250, fraction.FromInt(1)
	switch control {
	case "Creature Binding":
		m.ApplyCreatureBinding(u)
	case "Possession":
		m.ApplyPossession(u)
	case "Animate Dead":
		u.TakeDamage(u.GetHealth(), DamageNormal)
		m.KillUnit(u)
		m.doAnimateDeadUnit(a, u, u.X, u.Y)
	}
	u.TakeDamage(u.GetHealth()-2, DamageNormal)
	return m, u
}

func TestRecallAfterControl(t *testing.T) {
	for _, control := range []string{"own unit", "Creature Binding", "Possession", "Animate Dead"} {
		for _, caster := range []Team{TeamAttacker, TeamDefender} {
			for _, result := range []CombatState{CombatStateAttackerWin, CombatStateDefenderWin} {
				m, u := recallBattle(control, caster)
				a, b := m.GetArmyForTeam(caster), m.GetOppositeArmyForTeam(caster)
				x, y, moves := u.X, u.Y, u.MovesLeft
				m.Turn, m.SelectedUnit = caster, u
				m.Update(&ProxySpellSystem{Model: m}, &ProxyActions{Model: m}, false, 0, 0)
				if !a.Casted || m.GetUnit(x, y) != nil || m.SelectedUnit == u || u.MovesLeft != moves || u.GetHealth() != 2 {
					t.Fatalf("%s, %v: failed to recall the active unit cleanly", control, caster)
				}
				m.FinishCombat(result)
				temporary := control == "Creature Binding" || control == "Possession"
				won := result.HoldsField(caster)
				survives := !temporary || !won
				transferred, escaped := slices.Contains(m.Captured, u), slices.Contains(a.EscapedUndead, u.Unit)
				if control == "Animate Dead" && (transferred != won || escaped == won) {
					t.Errorf("%v, %v: missing or duplicate ownership transfer", caster, result)
				}
				recalls := slices.Contains(a.RecalledUnits, u)
				returns := slices.Contains(b.RecalledUnits, u)
				if (u.GetHealth() > 0) != survives || recalls != (!temporary) || returns != (temporary && survives) {
					t.Errorf("%s, %v, %v: %d HP, caster recalls %d, opponent recalls %d", control, caster, result, u.GetHealth(), len(a.RecalledUnits), len(b.RecalledUnits))
				}
			}
		}
	}
}

func TestWizardRecallDuringUnitTurn(t *testing.T) {
	for _, order := range []string{"hero first", "hero alone", "guard first"} {
		p := makeTestCombatPlayer(false)
		p.Mana, p.Wizard.Banner = 100, data.BannerBlue
		p.AddCity(&city.City{Buildings: set.NewSet(building.BuildingSummoningCircle)})
		p.KnownSpells.AddSpell(spellbook.Spell{Name: "Recall Hero", Magic: data.ArcaneMagic, CastCost: 10, SpellType: 1})
		defense, offense := &Army{Player: p}, &Army{Player: makeTestCombatPlayer(true)}
		spearmen := func() *units.OverworldUnit {
			return units.MakeOverworldUnit(units.HighMenSpearmen, 1, 1, data.PlaneArcanus)
		}
		var guard *ArmyUnit
		if order == "guard first" {
			guard = defense.AddUnit(spearmen())
		}
		u := defense.AddUnit(hero.MakeHeroSimple(hero.HeroBrax))
		if order == "hero first" {
			guard = defense.AddUnit(spearmen())
		}
		offense.AddUnit(spearmen())
		m := MakeCombatModel(spellbook.Spells{}, defense, offense, CombatLandscapeGrass, data.PlaneArcanus, ZoneType{}, data.MagicNone, 1, 1, make(chan CombatEvent, 100), nil)
		defense.ManaPool, defense.Range = 100, fraction.FromInt(1)
		defense.heroes.takeRisks = true
		u.TakeDamage(u.GetHealth()-3, DamageNormal)
		x, y, moves := u.X, u.Y, u.MovesLeft
		m.Update(&ProxySpellSystem{Model: m}, &ProxyActions{Model: m}, false, 0, 0)
		if len(defense.RecalledUnits) != 1 || defense.RecalledUnits[0] != u {
			t.Fatalf("%s: wizard did not recall the hero", order)
		}
		if u.X != x || u.Y != y || u.MovesLeft != moves || m.GetUnit(x, y) != nil {
			t.Fatalf("%s: recalled hero acted after removal at (%d,%d), now (%d,%d)", order, x, y, u.X, u.Y)
		}
		if order == "guard first" {
			if !guard.MovesLeft.IsZero() {
				t.Fatal("recalling a different unit interrupted the guard's turn")
			}
		} else if m.SelectedUnit != guard {
			t.Fatalf("%s: expected the next defender or the end of battle", order)
		}
	}
}

func TestHeroTacticalRace(t *testing.T) {
	m := planningField(spellbook.Spells{})
	a, b := m.AttackingArmy, m.DefendingArmy
	a.Player.(*playerlib.Player).Human = true
	brax := b.AddUnit(hero.MakeHeroSimple(hero.HeroBrax))
	torin := b.AddUnit(hero.MakeHeroSimple(hero.HeroTorin))
	for _, u := range []*ArmyUnit{brax, torin} {
		u.Team, u.Model = TeamDefender, m
	}
	m.bonusesReady = true
	m.bonuses[TeamDefender] = armyBonuses{leadership: 3}
	if m.GetLeadershipBonus(brax) != 3 || m.GetLeadershipBonus(torin) != 0 {
		t.Error("only the normal hero should receive Leadership")
	}
	heroism := spellbook.Spell{Name: "Heroism", SpellType: 15}
	if !brax.canReceive(heroism) || torin.canReceive(heroism) {
		t.Error("normal-unit enchantments should exclude the Chosen")
	}

	possession := spellbook.Spell{Name: "Possession", SpellType: 16, Magic: data.DeathMagic, CastCost: 35}
	m.InvokeSpell(&ProxySpellSystem{Model: m}, a, nil, possession, func(bool) {})
	if len(m.Events) != 1 {
		t.Fatalf("expected target selection, got %d events", len(m.Events))
	}
	event, ok := (<-m.Events).(*CombatEventSelectUnit)
	if !ok || !event.CanTarget(brax) || event.CanTarget(torin) {
		t.Error("Possession should allow a normal hero")
	}
	// The AI skips normal-curse targets with ten or more resistance.
	brax.AddCurse(data.UnitCurseMindStorm)
	if brax.targetRating(possession, false) < 0 || torin.targetRating(possession, false) >= 0 {
		t.Error("AI should distinguish hero races too")
	}
	m.CreatePossessionProjectileEffect(100)(brax)
	if brax.Team != TeamAttacker || !brax.HasCurse(data.UnitCursePossession) {
		t.Fatal("successful Possession did not switch control")
	}

	torin.TakeDamage(torin.GetHealth(), DamageNormal)
	b.KilledUnits = []*ArmyUnit{torin}
	if len(m.deadTargets(b, false)) != 0 {
		t.Error("Raise Dead only accepts normal races")
	}
}

func TestBerserkNeedsAnAttackTarget(t *testing.T) {
	m, u := movementField(units.HighMenSpearmen)
	s := spellbook.Spell{Name: "Berserk"}
	if u.targetRating(s, true) >= 0 {
		t.Error("accepted without an attack target")
	}
	u.previousTarget = u
	if u.targetRating(s, true) >= 0 {
		t.Error("accepted own square")
	}
	u.previousTarget = fieldOpponent(m, units.HighMenBowmen, 8, 5)
	u.MovesLeft = fraction.FromInt(1)
	if u.targetRating(s, true) >= 0 {
		t.Error("accepted a distant attack")
	}
	u.MovesLeft = fraction.Make(3, 2)
	if u.targetRating(s, true) < 0 {
		t.Error("rejected at the half-move boundary")
	}
}

func TestHealingUsesRemainingAttacks(t *testing.T) {
	_, u := movementField(units.HighMenBowmen)
	u.TakeDamage(3, DamageNormal)
	heal := spellbook.Spell{Name: "Healing"}
	u.RangedAttacks = 1
	with := u.targetRating(heal, true)
	u.UseRangeAttack()
	if delta := with - u.targetRating(heal, true); delta != 3*u.GetRangedAttackPower() || delta == 0 {
		t.Errorf("last shot should reduce the healing priority, got difference %d", delta)
	}
	_, u = movementField(units.ChaosSpawn)
	u.TakeDamage(3, DamageNormal)
	if got := u.targetRating(heal, true); got != 3*(1+4) {
		t.Errorf("healing ignored Doom Gaze, got %d", got)
	}
}

func TestDarknessCountsAllShots(t *testing.T) {
	for _, raw := range []units.Unit{units.HighMenBowmen, units.Warlocks, units.StoneGiant} {
		m, _ := movementField(units.HighMenSpearmen)
		m.DefendingArmy.units = nil
		d := fieldOpponent(m, raw, 9, 5)
		score := func() int {
			b := m.assess(m.AttackingArmy)
			b.mode = 3
			return b.weight("Wall of Darkness", nil, 1)
		}
		before := score()
		d.RangedAttacks = 0
		if diff := before - score(); diff != 2*raw.RangedAttackPower || diff == 0 {
			t.Errorf("%s: Wall of Darkness shot bonus %d", raw.Name, diff)
		}
	}
}

func TestDispelTargetPriority(t *testing.T) {
	m := planningField(spellbook.Spells{})
	a := m.AttackingArmy
	u, v := a.units[0], m.DefendingArmy.units[0]
	s := spellbook.Spell{Name: "Dispel Magic", SpellType: 18}
	if got := u.targetRating(s, true); got >= 0 {
		t.Error("would dispel an unaffected ally")
	}
	u.AddCurse(data.UnitCurseWeakness)
	u.AddCurse(data.UnitCurseBlackSleep)
	v.AddEnchantment(data.UnitEnchantmentLionHeart)
	v.AddEnchantment(data.UnitEnchantmentSpellLock)
	if got, want := u.targetRating(s, true), u.battleValue()+50; got != want {
		t.Errorf("ally priority %d, want %d", got, want)
	}
	if got, want := v.targetRating(s, false), v.battleValue()+20; got != want {
		t.Errorf("enemy priority %d, want %d", got, want)
	}
	for _, member := range a.units[1:] {
		member.AddCurse(data.UnitCurseMindStorm)
	}
	if got := m.assess(a).dispels; got != 4 {
		t.Errorf("should count units, got %d", got)
	}
}

func TestAutoLeavesHumanWizardInControl(t *testing.T) {
	bolt := spellbook.Spell{Name: "Doom Bolt", Magic: data.ChaosMagic, CastCost: 40, SpellType: 4}
	for _, side := range []Team{TeamAttacker, TeamDefender} {
		m := planningField(spellbook.Spells{Spells: []spellbook.Spell{bolt}})
		a := m.GetArmyForTeam(side)
		p := a.Player.(*playerlib.Player)
		p.Human, a.Auto = true, true
		system := &ProxySpellSystem{Model: m}
		p.KnownSpells.AddSpell(spellbook.Spell{Name: "Healing", CastCost: 10, SpellType: 5, Magic: data.LifeMagic})
		a.units[0].TakeDamage(3, DamageNormal)
		if m.doAiCast(system, a) || a.Casted || p.Mana != 500 || a.ManaPool != 250 {
			t.Errorf("side %v spent wizard mana on Auto: %d, pool %d", side, p.Mana, a.ManaPool)
		}
		if side == TeamAttacker {
			u := a.units[2]
			charges := u.SpellCharges[bolt]
			if !m.castUnitSpell(system, u) || u.SpellCharges[bolt] != charges-1 {
				t.Error("Auto stopped using Warlocks' Doom Bolt")
			}
		}
	}
}

type singleUnitAuto struct{ *ProxyActions }

func (singleUnitAuto) SingleAuto() bool { return true }

func TestWizardCastsOnlyOnFullAuto(t *testing.T) {
	for _, side := range []Team{TeamAttacker, TeamDefender} {
		m := planningField(spellbook.Spells{})
		m.WizardCastsOnAuto = true
		a := m.GetArmyForTeam(side)
		p := a.Player.(*playerlib.Player)
		p.Human = true
		p.KnownSpells.AddSpell(spellbook.Spell{Name: "Healing", CastCost: 10, SpellType: 5, Magic: data.LifeMagic})
		u := a.units[0]
		u.TakeDamage(3, DamageNormal)
		m.Turn, m.SelectedUnit = side, u
		system, actions := &ProxySpellSystem{Model: m}, &ProxyActions{Model: m}
		m.Update(system, actions, false, 0, 0)
		m.Update(system, singleUnitAuto{actions}, false, 0, 0)
		if a.Casted || a.considered || p.Mana != 500 || a.ManaPool != 250 {
			t.Fatalf("side %v delegated wizard during manual or single-unit orders", side)
		}

		a.Auto = true
		m.Update(system, actions, false, 0, 0)
		if !a.Casted || p.Mana != 490 || a.ManaPool != 240 || u.GetHealth() != u.GetMaxHealth() {
			t.Fatalf("side %v: cast %v, mana %d, skill %d, health %d", side, a.Casted, p.Mana, a.ManaPool, u.GetHealth())
		}
		u.TakeDamage(3, DamageNormal)
		if m.doAiCast(system, a) || p.Mana != 490 {
			t.Fatal("wizard cast twice in one round")
		}
		m.NextTurn()
		a.Auto = false
		if m.doAiCast(system, a) || a.considered {
			t.Fatal("wizard kept casting after taking back control")
		}
		a.Auto = true
		if !m.doAiCast(system, a) || p.Mana != 480 {
			t.Fatal("wizard did not resume on the next round")
		}
	}
}

func TestAutoLightTargets(t *testing.T) {
	for _, name := range []string{"True Light", "Darkness"} {
		m := planningField(spellbook.Spells{})
		a := m.AttackingArmy
		u := a.AddUnit(hero.MakeHeroSimple(hero.HeroBrax))
		u.Team, u.Model = TeamAttacker, m
		s := spellbook.Spell{Name: name, SpellType: 10}
		u.SpellCharges = map[spellbook.Spell]int{s: 1}
		if s, _ := m.planCast(a, u, func(int) int { return 0 }); s.Valid() {
			t.Errorf("would waste %s charge with no Life or Death troops", name)
		}
		torin := m.DefendingArmy.AddUnit(hero.MakeHeroSimple(hero.HeroTorin))
		torin.Team, torin.Model = TeamDefender, m
		if _, ok := m.castingTarget(a, s); !ok {
			t.Errorf("%s missed Torin on opposite side", name)
		}
		m.DefendingArmy.RemoveUnit(torin)
		if _, ok := m.castingTarget(a, s); ok {
			t.Errorf("%s counted Torin after he left the field", name)
		}
		a.units[0].Unit.SetUndead()
		if _, ok := m.castingTarget(a, s); !ok {
			t.Errorf("%s missed friendly undead", name)
		}
	}
}

// Spell-only checks can ignore the ordinary attack chosen when a charge loses.
func (m *CombatModel) castUnitSpell(system SpellSystem, u *ArmyUnit) bool {
	cast, _ := m.tryUnitSpell(system, u)
	return cast
}
