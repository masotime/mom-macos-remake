package player

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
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
