package game

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/units"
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
