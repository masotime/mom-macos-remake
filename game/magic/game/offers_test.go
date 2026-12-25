package game

import (
	"os"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestFamousOfferOrder(t *testing.T) {
	p, ai := makeContactPlayers()
	if heroChance(p) != 3 || heroChance(ai) != 13 {
		t.Fatal("base hero chance")
	}
	p.Fame, ai.Fame = 125, 125
	p.Wizard.EnableRetort(data.RetortFamous)
	ai.Wizard.EnableRetort(data.RetortFamous)
	if heroChance(p) != 10 || heroChance(ai) != 20 {
		t.Fatal("Famous must precede the cap and AI bonus")
	}
	p.Fame = 25
	if heroChance(p) != 8 {
		t.Fatal("fame step")
	}
	for i, want := range []int{4, 4, 2, 2, 2, 0} {
		p.Heroes[i] = hero.MakeHeroSimple(hero.HeroBrax)
		if n := heroChance(p); n != want {
			t.Errorf("with %d heroes, got %d%%, want %d%%", i+1, n, want)
		}
	}
}

func TestCharismaticOffers(t *testing.T) {
	p, ai := makeContactPlayers()
	p.Wizard.EnableRetort(data.RetortCharismatic)
	ai.Wizard.EnableRetort(data.RetortCharismatic)
	h := hero.MakeHeroSimple(hero.HeroBrax)
	h.GainLevel(units.ExperienceChampionHero)
	p.Gold = 124
	if price, ok := heroPrice(p, h); ok || price != 62 {
		t.Errorf("hero offer %d, %v", price, ok)
	}
	p.Gold++
	if _, ok := heroPrice(p, h); !ok {
		t.Error("human at full threshold")
	}
	ai.Gold = 55
	if price, ok := heroPrice(ai, h); ok || price != 50 {
		t.Errorf("AI hero %d, %v", price, ok)
	}
	ai.Gold++
	if _, ok := heroPrice(ai, h); !ok {
		t.Error("AI at 90 percent threshold")
	}
	p.Gold = 302
	if n, ok := merchantPrice(p, 101); ok || n != 50 {
		t.Errorf("merchant %d, %v", n, ok)
	}
	p.Gold++
	if _, ok := merchantPrice(p, 101); !ok {
		t.Fatal("merchant at threshold")
	}
	ai.Gold = 9000
	if _, ok := merchantPrice(ai, 101); ok {
		t.Error("no AI merchants")
	}
}

func TestMercenaryThresholds(t *testing.T) {
	p, ai := makeContactPlayers()
	p.Wizard.EnableRetort(data.RetortCharismatic)
	for r, w := range map[int]int{60: 1, 61: 2, 90: 2, 91: 3} {
		if mercenaryRoll(r) != w {
			t.Errorf("roll %d", r)
		}
	}
	p.Gold = 110
	if price, ok := mercenaryPrice(p, 30, 15, 2, 3); ok || price != 55 {
		t.Errorf("per-unit rounding %d, %v", price, ok)
	}
	p.Gold++
	if _, ok := mercenaryPrice(p, 30, 15, 2, 3); ok {
		t.Error("must have more than the undiscounted quote")
	}
	p.Gold++
	if _, ok := mercenaryPrice(p, 29, 15, 2, 3); ok {
		t.Error("early human offer")
	}
	if _, ok := mercenaryPrice(p, 30, 15, 2, 3); !ok {
		t.Error("valid human offer")
	}
	ai.Gold = 222
	if _, ok := mercenaryPrice(ai, 49, 15, 2, 3); ok {
		t.Error("early AI offer")
	}
	if _, ok := mercenaryPrice(ai, 50, 15, 2, 3); !ok {
		t.Error("AI half treasury")
	}
	ai.Gold--
	if _, ok := mercenaryPrice(ai, 50, 15, 2, 3); ok {
		t.Error("over AI budget")
	}
	arcanus := [2]bool{true, false}
	if mercenaryAllowed(&units.DwarfSwordsmen, arcanus) || !mercenaryAllowed(&units.HighMenSwordsmen, arcanus) || mercenaryAllowed(&units.DraconianSettlers, [2]bool{true, true}) {
		t.Error("mercenary plane or type")
	}
}

func TestMercenaryDrawLimit(t *testing.T) {
	for _, success := range []int{1, 20, 21} {
		rolls := 0
		u := rollMercenary([2]bool{true, false}, func(n int) int {
			if n != 198 {
				t.Fatalf("draw from %d roster slots", n)
			}
			rolls++
			if rolls == success {
				return units.HighMenSwordsmen.Index
			}
			return 72 // retired
		})
		if rolls != min(success, 20) || (success <= 20 && !u.Equals(units.HighMenSwordsmen)) || (success > 20 && !u.IsNone()) {
			t.Errorf("valid draw %d, got %q after %d attempts", success, u.Name, rolls)
		}
	}
}

func TestSummonChampionRealmAndFallback(t *testing.T) {
	p, _ := makeContactPlayers()
	p.Fame = 100
	for _, c := range []struct {
		kind  hero.HeroType
		realm data.MagicType
	}{
		{hero.HeroElana, data.LifeMagic}, {hero.HeroRoland, data.LifeMagic},
		{hero.HeroMortu, data.DeathMagic}, {hero.HeroRavashack, data.DeathMagic},
	} {
		h := p.HeroPool[c.kind]
		for _, book := range []data.MagicType{data.LifeMagic, data.DeathMagic, data.ChaosMagic} {
			p.Wizard.Books = []data.WizardBook{{Magic: book, Count: 1}}
			for _, request := range []heroRequest{paidHero, freeChampion} {
				got := rollHero(p, request, func(n int) int {
					if n == 10 {
						return h.GetLbxIndex() - 24
					}
					if n != 34 {
						t.Fatal(n)
					}
					return h.GetLbxIndex()
				})
				if (got == h) != (book == c.realm) {
					t.Fatal(h.Name, book, request)
				}
			}
		}
	}
	if availableHero(p, p.HeroPool[hero.HeroTorin]) {
		t.Fatal("Chosen offered")
	}
	for _, i := range []int{0, 27} {
		calls := 0
		h := rollHero(p, freeChampion, func(n int) int {
			calls++
			if calls <= 100 && n == 10 {
				return 3
			} // Elana, no Life books
			if calls != 101 || n != 34 {
				t.Fatal(calls, n)
			}
			return i
		})
		if calls != 101 || i == 0 && h != p.HeroPool[hero.HeroBrax] || i == 27 && h != nil {
			t.Fatal("fallback", calls, i)
		}
	}
	p.HeroPool[hero.HeroBrax].Status = hero.StatusDead
	if h := rollHero(p, freeHero, func(n int) int {
		if n != 24 {
			t.Fatal(n)
		}
		return 0
	}); h != nil {
		t.Fatal("dead hero summoned")
	}
}

func TestHeroRollSlots(t *testing.T) {
	p, _ := makeContactPlayers()
	p.Fame = 200
	for index := range 34 {
		p.Wizard.Books = []data.WizardBook{{Magic: data.LifeMagic, Count: 1}}
		if index == 29 || index == 32 {
			p.Wizard.Books[0].Magic = data.DeathMagic
		}
		h := rollHero(p, paidHero, func(n int) int { return index })
		if h == nil || h.GetLbxIndex() != index {
			t.Fatal(index)
		}
		request, slot := freeHero, index
		if index >= 24 {
			request, slot = freeChampion, index-24
		}
		if rollHero(p, request, func(n int) int { return slot }) != h {
			t.Fatal("summon", index)
		}
	}
}

func TestMerchantDraw(t *testing.T) {
	p, _ := makeContactPlayers()
	p.Gold = 300
	pool := artifact.MakeCatalog([]artifact.Artifact{
		{Name: "Spent"},
		{Name: "Beyond the limit", Requirements: []artifact.Requirement{{MagicType: data.LifeMagic, Amount: 13}}},
		{Name: "Unused", Cost: 100, Major: true, Requirements: []artifact.Requirement{{MagicType: data.DeathMagic, Amount: 12}}},
	})
	pool.Award(pool.Slots[0])
	g := &Game{Model: &GameModel{ArtifactPool: pool}, Events: make(chan GameEvent, 1)}
	// Count a spent slot and a book rejection. The 50th attempt is legal.
	n := 0
	draw := func(size int) int {
		if size == 100 {
			return 0
		}
		if size != 3 {
			t.Fatalf("rolled %d slots instead of 3", size)
		}
		n++
		if n == 50 {
			return 2
		}
		return n % 2
	}
	g.maybeBuyFromMerchant(p, draw, g.queueOffer)
	if n != 50 || len(g.Events) != 1 {
		t.Fatalf("after %d rolls, got %d offers", n, len(g.Events))
	}
	offer := (<-g.Events).(*GameEventMerchant)
	if offer.Artifact != pool.Slots[2] || offer.Cost != 100 || !pool.IsAvailable(2) || p.Gold != 300 {
		t.Fatal("merchant must quote the chosen slot before awarding or charging")
	}
	// With no item data for generation, 50 rejections end the offer.
	pool.Award(pool.Slots[2])
	n = 0
	g.maybeBuyFromMerchant(p, draw, g.queueOffer)
	if n != 50 || len(g.Events) != 0 {
		t.Fatalf("exhausted catalog, %d draws and %d offers", n, len(g.Events))
	}
}

func TestMerchantFallback(t *testing.T) {
	root := os.Getenv("MOM_DATA")
	if root == "" {
		t.Skip("set MOM_DATA for item powers")
	}
	p, _ := makeContactPlayers()
	p.Gold = 100000
	g := &Game{Model: &GameModel{}, Cache: lbx.CacheFromPath(root), Events: make(chan GameEvent, 1)}
	g.maybeBuyFromMerchant(p, func(int) int { return 0 }, g.queueOffer)
	if len(g.Events) != 1 {
		t.Fatal("expected a newly generated item")
	}
	item := (<-g.Events).(*GameEventMerchant).Artifact
	if item.CatalogIndex != artifact.NotPremade || len(item.Powers) == 0 {
		t.Fatalf("bad fallback item %v", item)
	}
}

func TestMerchantBeforeDiscountedBand(t *testing.T) {
	for _, left := range []int{20, 21} {
		g, p, _, _ := turnWorld()
		g.Model.TurnNumber = 30
		p.GetCities()[0].AddBuilding(building.BuildingFortress)
		p.Wizard.EnableRetort(data.RetortCharismatic)
		g.Model.ArtifactPool = artifact.MakeCatalog([]artifact.Artifact{{Name: "Ring", Cost: 8, Major: true}})
		p.Gold = left + 4
		bought, offered := false, false
		g.rollOffers(p, func(n int) int {
			if n == 198 {
				return 120 + units.OrcSpearmen.Index
			}
			return 0
		}, func(event GameEvent) {
			switch e := event.(type) {
			case *GameEventMerchant:
				bought = true
				p.Gold -= e.Cost
			case *GameEventHireMercenaries:
				offered = true
				if !bought || e.Cost != 10 || len(e.Units) != 1 {
					t.Fatalf("premature or wrong offer %+v", e)
				}
			}
		})
		if !bought || p.Gold != left || offered != (left > 20) {
			t.Errorf("expected %d gold left, got %d, merchant %t, mercenaries %t", left, p.Gold, bought, offered)
		}
	}
}

func TestMonthlyOffersBeforeTraining(t *testing.T) {
	g, h, p, n := turnWorld()
	g.Model.TurnNumber = 50
	h.GetCities()[0].AddBuilding(building.BuildingFortress)
	p.GetCities()[0].AddBuilding(building.BuildingFortress)
	p.AIBehavior = ai.MakeEnemy2AI()
	p.Gold = 500
	for range 946 {
		u := units.MakeOverworldUnit(units.OrcSpearmen, 2, 2, data.PlaneArcanus)
		n.Stacks = append(n.Stacks, player.MakeUnitStackFromUnits([]units.StackUnit{u}))
	}
	roll := func(n int) int {
		switch n {
		case 198:
			return 120 + units.OrcSpearmen.Index
		case 34:
			return p.HeroPool[hero.HeroBrax].GetLbxIndex()
		default:
			return 0
		}
	}
	g.rollOffers(p, roll, func(e GameEvent) { g.presentOffer(nil, e) })
	if p.UnitCount() != 2 || p.Gold != 380 || len(g.Events) != 0 {
		t.Fatalf("last eligible wizard should hire both, units %d, gold %d, events %d", p.UnitCount(), p.Gold, len(g.Events))
	}
	g.advanceTroops(p, roll)
	for u := range p.Units() {
		want := 1
		if !u.IsHero() {
			want += units.ExperienceRegular.ExperienceRequired(false, false)
		}
		if u.GetExperience() != want {
			t.Errorf("%s after training got %d XP, want %d", u.GetName(), u.GetExperience(), want)
		}
	}
	// The next ruler still gets the merchant roll, then fails the shared gate.
	draws := 0
	g.rollOffers(h, func(n int) int { draws++; return n - 1 }, func(GameEvent) { t.Fatal("unexpected offer") })
	if draws != 1 {
		t.Errorf("next ruler drew %d times", draws)
	}
}
