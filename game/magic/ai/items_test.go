package ai

import (
	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"testing"
)

func TestMerchantEquipping(t *testing.T) {
	p := player.MakePlayer(setup.WizardCustom{Banner: data.BannerRed}, false, 3, 3, nil, &player.NoGlobalEnchantments{})
	h := p.HeroPool[hero.HeroBrax]
	p.AddHero(h, 1, 1, data.PlaneArcanus)
	h.SetStatus(hero.StatusEmployed)
	p.Gold = 110
	item := &artifact.Artifact{Type: artifact.ArtifactTypeSword}
	if !placeItem(p, item, 90) || p.Gold != 20 || h.Equipment[0] != item {
		t.Fatal("purchase", p.Gold)
	}
	other := &artifact.Artifact{Type: artifact.ArtifactTypeSword}
	if placeItem(p, other, 90) || !placeItem(p, other, 0) || p.Gold != 20 || p.VaultEquipment[0] != other {
		t.Fatal("recovery", p.Gold)
	}
}
