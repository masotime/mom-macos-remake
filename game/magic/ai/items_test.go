package ai

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
)

func TestMerchantEquipping(t *testing.T) {
	p := player.MakePlayer(setup.WizardCustom{Banner: data.BannerRed}, false, 3, 3, nil, &player.NoGlobalEnchantments{})
	h := p.HeroPool[hero.HeroBrax]
	p.AddHero(h, 1, 1, data.PlaneArcanus)
	h.SetStatus(hero.StatusEmployed)
	p.Gold = 110
	item := &artifact.Artifact{Type: artifact.ArtifactTypeSword, Cost: 95}
	if !placeItem(p, item, 90) || p.Gold != 20 || h.Equipment[0] != item {
		t.Fatal("purchase", p.Gold)
	}
	other := &artifact.Artifact{Type: artifact.ArtifactTypeSword, Cost: 91}
	if placeItem(p, other, 90) || !placeItem(p, other, 0) || p.Gold != 20 || p.VaultEquipment[0] != nil || p.Mana != 45 || h.Equipment[0] != item {
		t.Fatal("recovery", p.Gold)
	}
}

func TestPoolReassignment(t *testing.T) {
	p := player.MakePlayer(setup.WizardCustom{Banner: data.BannerRed}, false, 3, 3, nil, &player.NoGlobalEnchantments{})
	b := p.HeroPool[hero.HeroBrax]
	a := p.HeroPool[hero.HeroBShan]
	for _, h := range []*hero.Hero{b, a} {
		p.AddHero(h, 1, 1, data.PlaneArcanus)
		h.SetStatus(hero.StatusEmployed)
	}
	bow := &artifact.Artifact{Type: artifact.ArtifactTypeBow, Cost: 150}
	sword := &artifact.Artifact{Type: artifact.ArtifactTypeSword, Cost: 999}
	inferior := &artifact.Artifact{Type: artifact.ArtifactTypeSword, Cost: 125}
	a.Equipment[0] = sword
	p.Mana = 0
	DistributeItems(p, bow, inferior)
	if b.Equipment[0] != sword || a.Equipment[0] != bow || p.Mana != 62 {
		t.Fatalf("redistribution %v %v %v", a.Equipment, b.Equipment, p.Mana)
	}
	p.Mana = 29999
	DistributeItems(p, inferior)
	if p.Mana != 30000 {
		t.Fatal("mana cap")
	}
}

func TestItemPreferencesAndFallback(t *testing.T) {
	p := player.MakePlayer(setup.WizardCustom{Banner: data.BannerRed}, false, 3, 3, nil, &player.NoGlobalEnchantments{})
	h := p.HeroPool[hero.HeroBrax]
	p.AddHero(h, 1, 1, data.PlaneArcanus)
	h.SetStatus(hero.StatusEmployed)
	delete(h.Abilities, data.AbilityCaster)
	jewel := &artifact.Artifact{Type: artifact.ArtifactTypeMisc, Cost: 200, Powers: []artifact.Power{{Type: artifact.PowerTypeSpellSkill, Amount: 3}}}
	simpler := &artifact.Artifact{Type: artifact.ArtifactTypeMisc, Cost: 120}
	DistributeItems(p, jewel, simpler)
	if h.Equipment[2] != simpler {
		t.Fatal("unused spell skill")
	}
	h.Equipment[2] = nil
	DistributeItems(p, jewel)
	if h.Equipment[2] != jewel {
		t.Fatal("second pass left a slot vacant")
	}
	h.Abilities[data.AbilityCaster] = data.MakeAbilityValue(data.AbilityCaster, 2)
	DistributeItems(p, simpler)
	if h.Equipment[2] != jewel {
		t.Fatal("caster preference")
	}
}
