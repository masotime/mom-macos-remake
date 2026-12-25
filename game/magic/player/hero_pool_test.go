package player

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestHeroPoolWithActiveArmy(t *testing.T) {
	p := MakePlayer(setup.WizardCustom{}, false, 6, 6, nil, &NoGlobalEnchantments{})
	h := p.HeroPool[hero.HeroBrax]
	if !p.AddHero(h, 1, 1, data.PlaneArcanus) {
		t.Fatal("hire")
	}
	saved := SerializePlayer(p)
	q, _, _ := ReconstructPlayer(&saved, &NoGlobalEnchantments{}, spellbook.Spells{}, nil, nil)
	h = q.Heroes[0]
	if h == nil || h != q.HeroPool[hero.HeroBrax] || q.FindStackByUnit(h) == nil {
		t.Fatal("lost hero identity")
	}
	h.AdjustHealth(-h.GetMaxHealth())
	q.RemoveUnit(h)
	if dead := q.GetDeadHeroes(); len(dead) != 1 || dead[0] != h {
		t.Fatal("cannot resurrect")
	}
	if !q.AddHero(h, 2, 2, data.PlaneArcanus) || len(q.GetDeadHeroes()) != 0 || h.GetHealth() != h.GetMaxHealth() {
		t.Fatal("failed to resurrect")
	}
	q.RemoveUnit(h)
	if h.Status != hero.StatusAvailable {
		t.Fatal("cannot rehire after dismissal")
	}
}

func TestHeroRankAfterDeathAndReload(t *testing.T) {
	for _, human := range []bool{true, false} {
		p := MakePlayer(setup.WizardCustom{Retorts: []data.Retort{data.RetortWarlord}}, human, 6, 6, nil, &NoGlobalEnchantments{})
		p.AddEnchantment(data.EnchantmentCrusade)
		for _, kind := range []hero.HeroType{hero.HeroBrax, hero.HeroTorin} {
			h := p.HeroPool[kind]
			if !p.AddHero(h, 1, 1, data.PlaneArcanus) {
				t.Fatal("hire")
			}
			h.AddExperience(763)
			h.AdjustHealth(-h.GetHealth())
			p.RemoveUnit(h)
			if h.GetHealth() != 0 {
				t.Fatal("departed hero survived for battle experience")
			}
		}
		saved := SerializePlayer(p)
		q, _, _ := ReconstructPlayer(&saved, &NoGlobalEnchantments{}, spellbook.Spells{}, nil, nil)
		want := 600 // earned rank seven
		if human {
			want = 763
		}
		for _, kind := range []hero.HeroType{hero.HeroBrax, hero.HeroTorin} {
			h := q.HeroPool[kind]
			if kind == hero.HeroTorin {
				want = 450 // new hire, capped at rank six
			}
			if !q.AddHero(h, 2, 2, data.PlaneArcanus) || h.GetExperience() != want {
				t.Errorf("human %t, %s: experience %d, want %d", human, h.GetName(), h.GetExperience(), want)
			}
		}
	}
}

func TestHeroOfferAfterReload(t *testing.T) {
	p := MakePlayer(setup.WizardCustom{Retorts: []data.Retort{data.RetortWarlord}}, true, 6, 6, nil, &NoGlobalEnchantments{})
	p.AddEnchantment(data.EnchantmentCrusade)
	saved := SerializePlayer(p)
	q, _, _ := ReconstructPlayer(&saved, &NoGlobalEnchantments{}, spellbook.Spells{}, nil, nil)
	for _, w := range []*Player{p, q} {
		h := w.HeroPool[hero.HeroBrax]
		if got, want := h.GetHireFee(), h.BaseHireFee(); got != want {
			t.Errorf("unemployed hero quoted %d, want %d", got, want)
		}
		h.GainLevel(units.ExperienceChampionHero)
		if h.GetExperience() != 20 || h.GetHeroExperienceLevel() != units.ExperienceMyrmidon {
			t.Errorf("declined once: XP %d, rank %d", h.GetExperience(), h.GetHeroExperienceLevel())
		}
		if !w.AddHero(h, 1, 1, data.PlaneArcanus) || h.GetHeroExperienceLevel() != units.ExperienceCommander {
			t.Fatal("missing promotions on hire")
		}
	}
}
