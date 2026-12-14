package ai

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"testing"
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
