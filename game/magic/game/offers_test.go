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

func TestSummonChampionRealmAndFallback(t *testing.T) {
	p, _ := makeContactPlayers()
	for kind := range p.HeroPool {
		if kind != hero.HeroBrax && kind != hero.HeroElana && kind != hero.HeroTorin && kind != hero.HeroMortu {
			delete(p.HeroPool, kind)
		}
	}
	if availableHero(p, p.HeroPool[hero.HeroElana]) || availableHero(p, p.HeroPool[hero.HeroMortu]) || availableHero(p, p.HeroPool[hero.HeroTorin]) {
		t.Fatal("restricted hero offered")
	}
	if h := summonedHero(p, true); h == nil || h.HeroType != hero.HeroBrax {
		t.Fatal("no fallback when both champions are unavailable")
	}
	p.Wizard.Books = []data.WizardBook{{Magic: data.LifeMagic, Count: 1}}
	delete(p.HeroPool, hero.HeroMortu)
	if h := summonedHero(p, true); h == nil || h.HeroType != hero.HeroElana {
		t.Fatal("one life book should allow Elana")
	}
	p.HeroPool[hero.HeroBrax].Status = hero.StatusDead
	if h := summonedHero(p, false); h != nil {
		t.Fatal("dead hero summoned")
	}
}
