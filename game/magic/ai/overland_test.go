package ai

import (
	"os"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestClassicDraw(t *testing.T) {
	for _, tc := range []struct {
		limit, want int
		w           []int
	}{
		{511, 0, []int{1, 510}},
		{255, 1, []int{1, 511}},
		{375, 2, []int{1, 2, 3000}},
	} {
		if got := classicDraw(tc.w, func(n int) int {
			if n != tc.limit {
				t.Fatalf("range %d expected %d", n, tc.limit)
			}
			return 0
		}); got != tc.want {
			t.Fatalf("picked %d", got)
		}
	}
	if classicDraw([]int{0, 0}, nil) != -1 {
		t.Fatal("empty lottery")
	}
}

func TestPlannerRealmsAndUpkeep(t *testing.T) {
	makeWizard := func(human bool, r data.MagicType) *player.Player {
		p := player.MakePlayer(setup.WizardCustom{Books: []data.WizardBook{{Magic: r, Count: 10}}}, human, 8, 8, nil, &player.NoGlobalEnchantments{})
		p.Mana = 200
		return p
	}
	p, h := makeWizard(false, data.LifeMagic), makeWizard(true, data.ChaosMagic)
	a := spellPlan{p: p, human: h, others: []*player.Player{h}, turn: 121, known: map[string]spellbook.Spell{}}
	for _, name := range []string{"Life Force", "Tranquility", "Nature's Wrath", "Evil Omens", "Awareness", "Suppress Magic", "Spell of Mastery"} {
		a.known[name] = spellbook.Spell{Name: name}
	}
	p.Wizard.Retorts = []data.Retort{data.RetortConjurer, data.RetortChanneler}
	a.node = true
	a.flags[10], a.flags[25], a.flags[37] = true, true, true
	w := a.groups()
	if w[summon] != 285 || w[global] != 300 || w[support] != 164 || w[suppress] != 300 || w[improve] != 150 || w[mastery] != 500 {
		t.Fatal(w)
	}
	p.Mana = 199
	w = a.groups()
	if w[global] != 0 || w[suppress] != 0 {
		t.Fatal(w)
	}
	p.AddEnchantment(data.EnchantmentEvilOmens)
	p.AddEnchantment(data.EnchantmentTranquility)
	p.AddEnchantment(data.EnchantmentEternalNight)
	p.AddEnchantment(data.EnchantmentAwareness)
	if !ReviewGlobals(p) || p.HasEnchantment(data.EnchantmentEternalNight) || p.HasEnchantment(data.EnchantmentEvilOmens) || !p.HasEnchantment(data.EnchantmentTranquility) {
		t.Fatal("incompatible globals")
	}
	p.Mana = 0
	if !ReviewGlobals(p) || p.GlobalEnchantments.Size() != 0 {
		t.Fatal("empty reserves")
	}
	h.AddEnchantment(data.EnchantmentNaturesWrath)
	if a.adjust(spellbook.Spell{Magic: data.DeathMagic}, 19) != 0 || a.adjust(spellbook.Spell{Magic: data.ChaosMagic}, 21) != 7 || a.adjust(spellbook.Spell{Magic: data.ChaosMagic}, 50) != 25 {
		t.Fatal("suppression thresholds")
	}
}

type orderEconomy struct {
	player.NoGlobalEnchantments
	level data.DifficultySetting
}

func (e *orderEconomy) GetDifficulty() data.DifficultySetting { return e.level }

func TestSpellOrderUsesProjectedUpkeep(t *testing.T) {
	p := testPlayer()
	settings := &orderEconomy{level: data.DifficultyAverage}
	p.GlobalEnchantmentsProvider = settings
	p.Wizard.Banner = data.BannerGreen
	home := testCity("Home", 2, 3)
	home.AddBuilding(building.BuildingFortress)
	p.AddCity(home)
	p.AddUnit(units.MakeOverworldUnit(units.WarBear, 3, 3, data.PlaneArcanus))
	s := spellbook.SpellOfMastery
	s.Eligibility = spellbook.EligibilityOverlandOnly
	s.CastCost = 5000
	p.KnownSpells.AddSpell(s)
	world := &stubAIServices{}
	pick := func() bool { return ChooseOrder(p, world, func(n int) int { return n - 1 }).IsSpellOfMastery() }
	p.Mana = 1010
	if p.ManaPerTurn(0, world) != -2 {
		t.Fatal("the actual bill must remain two mana")
	}
	if !pick() {
		t.Fatal("Average projects one mana upkeep, leaving exactly 100 for the order")
	}
	p.Mana--
	if pick() {
		t.Fatal("a tenth of reserves should round down before upkeep")
	}
	p.Mana++
	settings.level = data.DifficultyIntro
	if pick() {
		t.Fatal("at full upkeep the order is out of reach")
	}
	settings.level = data.DifficultyAverage
	p.AddEnchantment(data.EnchantmentTimeStop)
	if pick() {
		t.Fatal("Time Stop should project the spell's full upkeep")
	}
}

func TestOrderWeightsUseKnownGroupsBeforeCastEligibility(t *testing.T) {
	for _, s := range []spellbook.Spell{
		{Name: "Healing", AiGroup: 18, Eligibility: spellbook.EligibilityCombatOnly},
		{Name: "Mass Invisibility", AiGroup: 75, Eligibility: spellbook.EligibilityCombatOnly},
	} {
		p := testPlayer()
		p.KnownSpells.AddSpell(s)
		plan := makePlan(p, &stubAIServices{}, func(int) int { return 0 })
		plan.turn = 50
		if got := plan.groups()[support]; got != 100 {
			t.Errorf("%s support weight %d, want 100", s.Name, got)
		}
		if plan.has(s.Name) || plan.pick(support).Valid() {
			t.Errorf("%s should never be cast on the overland map", s.Name)
		}
	}
}

func TestTranquilityDiscouragesChaosOrders(t *testing.T) {
	p, rival := testPlayer(), testPlayer()
	a := spellPlan{p: p, others: []*player.Player{rival}}
	rival.AddEnchantment(data.EnchantmentTranquility)
	for _, tc := range []struct {
		name       string
		magic      data.MagicType
		base, want int
	}{
		{"Eldritch Weapon", data.ChaosMagic, 15, 0},
		{"Flame Blade", data.ChaosMagic, 30, 10},
		{"Chaos Rift", data.ChaosMagic, 100, 50},
		{"Corruption", data.ChaosMagic, 8, 8},
		{"Pestilence", data.DeathMagic, 175, 175},
	} {
		if got := a.adjust(spellbook.Spell{Name: tc.name, Magic: tc.magic}, tc.base); got != tc.want {
			t.Errorf("%s has weight %d, want %d", tc.name, got, tc.want)
		}
	}
	p.AddEnchantment(data.EnchantmentNaturesWrath)
	if got := a.adjust(spellbook.Spell{Magic: data.ChaosMagic}, 30); got != 10 {
		t.Errorf("stacked global deterrents applied more than once, weight %d", got)
	}
}

func TestRealmPolicyAfterBookReward(t *testing.T) {
	p := player.MakePlayer(setup.WizardCustom{Books: []data.WizardBook{
		{Magic: data.ChaosMagic, Count: 5},
		{Magic: data.NatureMagic, Count: 4},
	}}, false, 8, 8, nil, &player.NoGlobalEnchantments{})
	p.Mana = 200
	p.AddEnchantment(data.EnchantmentChaosSurge)
	p.AddEnchantment(data.EnchantmentTranquility)
	if player.PrimaryRealm(p.Wizard) != data.ChaosMagic {
		t.Fatal("expected Chaos at creation")
	}
	p.Wizard.AddMagicLevel(data.NatureMagic, 1)
	if player.PrimaryRealm(p.Wizard) != data.NatureMagic {
		t.Fatal("expected Nature to win the new tie")
	}
	if !ReviewGlobals(p) || !p.HasEnchantment(data.EnchantmentChaosSurge) || p.HasEnchantment(data.EnchantmentTranquility) {
		t.Fatal("book reward changed the rival's original Chaos preference")
	}
}

// A nine-bit draw modulo 149 has 65 extra low faces. The first 49 go to
// War Bears even when Sprites were learned first.
func TestSpellDrawIndependentOfAcquisition(t *testing.T) {
	bears := spellbook.Spell{Name: "War Bears", CastCost: 70, Section: spellbook.SectionSummoning, Eligibility: spellbook.EligibilityOverlandOnly}
	sprites := bears
	sprites.Name, sprites.CastCost = "Sprites", 100
	for _, order := range [][]spellbook.Spell{{sprites, bears}, {bears, sprites}} {
		p := testPlayer()
		p.AddCity(testCity("Home", 1, 1)).AddBuilding(building.BuildingSummoningCircle)
		for _, s := range order {
			p.KnownSpells.AddSpell(s)
		}
		face, hits := 0, 0
		plan := makePlan(p, &stubAIServices{}, func(n int) int { return face % n })
		for face = 0; face < 512; face++ {
			s := plan.pick(summon)
			if s.Name == bears.Name {
				hits++
			} else if s.Name != sprites.Name {
				t.Fatal("unexpected spell", s.Name)
			}
		}
		if hits != 196 || p.KnownSpells.Spells[0].Name != order[0].Name {
			t.Errorf("%s first gave %d War Bears", order[0].Name, hits)
		}
	}
}

func TestRetailRivalSlots(t *testing.T) {
	root := os.Getenv("MOM_DATA")
	if root == "" {
		t.Skip("set MOM_DATA for the retail spell list")
	}
	book, err := spellbook.ReadSpellsFromCache(lbx.CacheFromPath(root))
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]int{}
	for group, slots := range overlandSlots {
		for _, slot := range slots {
			if prev, ok := seen[slot.name]; ok {
				t.Errorf("%s appears twice in groups %d and %d", slot.name, prev, group)
			}
			seen[slot.name] = group
			s := book.FindByName(slot.name)
			if !s.Valid() || !s.Eligibility.CanCastInOverland() {
				t.Errorf("%q isn't an overland spell", slot.name)
			}
		}
	}
	for _, s := range book.Spells {
		if s.IsSummoning() && s.Eligibility.CanCastInOverland() && s.Name != "Nagas" && seen[s.Name] != summon {
			t.Errorf("missing summon %s", s.Name)
		}
	}
}
