package game

import (
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

func TestSpecialPicks(t *testing.T) {
	w := setup.WizardCustom{}
	w.AddMagicLevel(data.DeathMagic, 12)
	low := func(int) int { return 0 }
	if s := specialTreasure(w, maplib.EncounterTypeAncientTemple, 1, low); len(s) > 0 {
		t.Fatal("Life after Death", s)
	}
	s := specialTreasure(w, maplib.EncounterTypeRuins, 2, low)
	if len(s) != 2 || s[0].(*TreasureSpellbook).Magic != data.DeathMagic || s[1].(*TreasureRetort).Retort != data.RetortAlchemy || w.TotalBooks() != 12 {
		t.Fatal("new book cap or preview mutated wizard", w, s)
	}
	w.AddMagicLevel(data.DeathMagic, 1)
	w.Retorts = []data.Retort{data.RetortAlchemy, data.RetortRunemaster, data.RetortCharismatic, data.RetortNodeMastery, data.RetortArchmage}
	for _, r := range []data.Retort{data.RetortFamous, data.RetortWarlord, data.RetortChanneler, data.RetortDivinePower, data.RetortInfernalPower} {
		force := func(int) int { return slices.Index(classicRetorts[:], r) }
		if v := specialTreasure(w, maplib.EncounterTypeRuins, 1, force); len(v) != 0 {
			t.Fatal("bought double with one", r)
		}
		if v := specialTreasure(w, maplib.EncounterTypeRuins, 2, force); len(v) != 1 || v[0].(*TreasureRetort).Retort != r {
			t.Fatal("double without creation gates", v)
		}
	}
	if v := specialTreasure(w, maplib.EncounterTypeRuins, 2, func(int) int { return 9 }); len(v) != 0 {
		t.Fatal("found Myrran")
	}
	w.EnableRetort(data.RetortFamous)
	if v := specialTreasure(w, maplib.EncounterTypeRuins, 2, low); len(v) != 0 {
		t.Fatal("full wizard", v)
	}
}

func TestTreasureBands(t *testing.T) {
	w := setup.WizardCustom{}
	w.AddMagicLevel(data.NatureMagic, 1)
	low := func(int) int { return 0 }
	all := spellbook.SpellsFromArray([]spellbook.Spell{
		{Name: "Common", Index: 9}, {Name: "Uncommon", Index: 11}, {Name: "Rare", Index: 23}, {Name: "Very Rare", Index: 32}, {Name: "A", Index: 201}, {Name: "B", Index: 212},
	})
	var known spellbook.Spells
	for _, c := range []struct{ books, rank, id int }{{1, 4, 11}, {1, 3, 9}, {2, 4, 9}, {2, 3, 23}, {3, 4, 32}} {
		w.SetMagicLevel(data.NatureMagic, c.books)
		if s := treasureSpell(w, known, all, c.rank, low); s.Index != c.id {
			t.Fatal("band wrap", c, s)
		}
	}
	known.AddSpell(all.FindById(32))
	if s := treasureSpell(w, known, all, 4, low); s.Index != 9 {
		t.Fatal("wrapped to already-known spell", s)
	}
	w = setup.WizardCustom{}
	if s := treasureSpell(w, known, all, 1, low); s.Valid() {
		t.Fatal("Arcane without flags")
	}
	w.EnableRetort(data.RetortWarlord)
	if s := treasureSpell(w, known, all, 1, low); s.Index != 201 {
		t.Fatal("missing Arcane", s)
	}
}

func TestFullPartyAndFailedSpecial(t *testing.T) {
	game, p, _, _ := conquestFixture()
	point := data.PlanePoint{}
	e := &maplib.ExtraEncounter{Type: maplib.EncounterTypeRuins, Treasure: &maplib.TreasurePlan{Prisoner: true}}
	if v := game.makeTreasure(e, point, p, 9); len(v.Treasures) != 0 {
		t.Fatal("awarded prisoner to full army")
	}
	if v := game.makeTreasure(e, point, p, 8); len(v.Treasures) != 1 {
		t.Fatal("missing prisoner")
	}
	p.Wizard.AddMagicLevel(data.NatureMagic, 13)
	p.Wizard.Retorts = []data.Retort{data.RetortAlchemy, data.RetortArchmage, data.RetortSageMaster, data.RetortChanneler, data.RetortWarlord, data.RetortRunemaster}
	game.Model.ArtifactPool = artifact.MakeCatalog([]artifact.Artifact{{Name: "Replacement", Cost: 800}})
	e.Treasure = &maplib.TreasurePlan{Picks: 2}
	v := game.makeTreasure(e, point, p, 8)
	if len(v.Treasures) != 1 || v.Treasures[0].(*TreasureMagicalItem).Artifact.Name != "Replacement" || game.Model.ArtifactPool.IsAvailable(0) {
		t.Fatal("failed special", v)
	}
}

func TestLairPrisonerAndItems(t *testing.T) {
	g, human, rival, _ := conquestFixture()
	point := data.PlanePoint{X: 2, Y: 4, Plane: data.PlaneMyrror}
	hoard := &maplib.ExtraEncounter{Type: maplib.EncounterTypeRuins, Treasure: &maplib.TreasurePlan{
		Gold: 9, Mana: 3, Prisoner: true, Items: []int{400}, SpellRank: 1,
	}}
	loot := []artifact.Artifact{{Name: "Prize", Type: artifact.ArtifactTypeMisc, Cost: 400}}
	spell := spellbook.Spell{Name: "Insight", Index: 3, Magic: data.NatureMagic}
	g.Model.allSpells.AddSpell(spell)

	t.Run("a prisoner can equip gear at the site", func(t *testing.T) {
		human.Wizard.AddMagicLevel(data.NatureMagic, 1)
		g.Model.ArtifactPool = artifact.MakeCatalog(loot)
		prizes := g.makeTreasure(hoard, point, human, 8)
		if len(prizes.Treasures) != 5 {
			t.Fatal(prizes)
		}
		rescued, ok := prizes.Treasures[2].(*TreasurePrisonerHero)
		prize, item := prizes.Treasures[3].(*TreasureMagicalItem)
		_, learn := prizes.Treasures[4].(*TreasureSpell)
		if !ok || !item || !learn {
			t.Fatal("expected prisoner, item and spell after resources", prizes)
		}
		human.Mana = 0
		if !human.AddHero(rescued.Hero, point.X, point.Y, point.Plane) {
			t.Fatal("rescue")
		}
		held := pickup(human, prize.Artifact, &prizes.Point)
		if !held.equip(g.Model, human, rescued.Hero, 2) || rescued.Hero.Equipment[2] != prize.Artifact || human.Mana != 0 {
			t.Fatal("field transfer", rescued.Hero.GetName())
		}
	})
	t.Run("rival keeps resources and spell only", func(t *testing.T) {
		rival.Wizard.AddMagicLevel(data.NatureMagic, 1)
		rival.AIBehavior = ai.MakeEnemy2AI()
		g.Model.ArtifactPool = artifact.MakeCatalog(loot)
		gold, mana, slots := rival.Gold, rival.Mana, rival.FreeHeroSlots()
		g.ApplyTreasure(nil, rival, g.makeTreasure(hoard, point, rival, 1))
		if g.Model.ArtifactPool.IsAvailable(0) || rival.FreeHeroSlots() != slots || rival.Gold != gold+9 || rival.Mana != mana+3 || !rival.KnownSpells.Contains(spell) {
			t.Fatal("rival received an unexpected reward", rival.FreeHeroSlots(), rival.Gold-gold, rival.Mana-mana)
		}
	})
}

func TestHeroOfferSource(t *testing.T) {
	for _, tc := range []struct {
		source        recruitSource
		kind          hero.HeroType
		price         int
		title, button string
	}{
		{paidOffer, hero.HeroBrax, 75, "Hero for Hire (75 gold)", "Hire"},
		{summonOffer, hero.HeroBrax, 0, "Hero Summoned", "Accept"},
		{summonOffer, hero.HeroRoland, 0, "Champion Summoned", "Accept"},
		{rescueOffer, hero.HeroBrax, 0, "Hero Rescued", "Accept"},
	} {
		if title, button := tc.source.labels(hero.MakeHeroSimple(tc.kind), tc.price); title != tc.title || button != tc.button {
			t.Errorf("source %d: %s, %s", tc.source, title, button)
		}
	}
}

func TestTreasureRetortOdds(t *testing.T) {
	// All thirteen books force the retort branch. Hold the roll fixed
	// through retries and check just the first reward from the two picks.
	var w setup.WizardCustom
	w.AddMagicLevel(data.NatureMagic, 10)
	w.AddMagicLevel(data.LifeMagic, 3)
	hits := map[data.Retort]int{}
	for raw := range 512 {
		rewards := specialTreasure(w, maplib.EncounterTypeRuins, 2, func(n int) int { return raw % n })
		if len(rewards) > 0 {
			hits[rewards[0].(*TreasureRetort).Retort]++
		}
	}
	favored := []data.Retort{data.RetortAlchemy, data.RetortWarlord, data.RetortChaosMastery, data.RetortNatureMastery,
		data.RetortSorceryMastery, data.RetortInfernalPower, data.RetortDivinePower, data.RetortSageMaster}
	for r := data.RetortAlchemy; r < data.RetortNone; r++ {
		want := 28
		if slices.Contains(favored, r) {
			want++
		}
		if r == data.RetortMyrran {
			want = 0
		}
		if hits[r] != want {
			t.Errorf("%v has %d faces, want %d", r, hits[r], want)
		}
	}
}

func TestLairDrawSequence(t *testing.T) {
	var dice []int
	roll := func(n int) int {
		dice = append(dice, n)
		return 0
	}
	w := setup.WizardCustom{}
	w.AddMagicLevel(data.NatureMagic, 12)
	items := specialTreasure(w, maplib.EncounterTypeNatureNode, 2, roll)
	if len(items) != 2 || items[1].(*TreasureRetort).Retort != data.RetortAlchemy || !slices.Equal(dice, []int{100, 100, 18}) {
		t.Fatalf("reaching the book cap on pick one should still roll both picks, got %v", dice)
	}
	dice = nil
	w.Retorts = slices.Clone(classicRetorts[:6])
	specialTreasure(w, maplib.EncounterTypeCave, 2, roll)
	if !slices.Equal(dice, []int{100, 5, 100}) {
		t.Fatalf("forced book followed by both limits, got %v", dice)
	}
	dice = nil
	w = setup.WizardCustom{Retorts: []data.Retort{data.RetortAlchemy}}
	all := spellbook.SpellsFromArray([]spellbook.Spell{{Name: "Arcane", Index: 201}})
	if s := treasureSpell(w, spellbook.Spells{}, all, 1, roll); s.Index != 201 || !slices.Equal(dice, []int{1, 10, 11}) {
		t.Fatalf("Arcane should roll an offset before its first slot, got %v", dice)
	}
	dice = nil
	w = setup.WizardCustom{}
	w.AddMagicLevel(data.NatureMagic, 1)
	treasureSpell(w, spellbook.Spells{}, all, 4, roll)
	if !slices.Equal(dice, []int{1, 10, 10, 10, 10}) {
		t.Fatalf("a failed search should still try four bands, got %v", dice)
	}
}
