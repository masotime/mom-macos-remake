package game

import (
	"encoding/json"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

func TestCampaignScore(t *testing.T) {
	g, p, n := eventFixture()
	m := g.Model
	q := player.MakePlayer(setup.WizardCustom{Name: "Rival", Banner: data.BannerRed}, false, 14, 10, nil, m)
	m.Players = append(m.Players, q)
	p.Fame = 5
	p.KnownSpells.Spells = []spellbook.Spell{{Index: 1}, {Index: 1}, {Index: 214}, {Index: 0}, {Index: 241}}
	m.creditBanishment(p, n)
	m.creditBanishment(p, q)
	m.creditBanishment(p, q)
	r := m.campaignScore(nil)
	if r.Banished != 1 || r.Spells != 2 || r.Citizens != 9 || r.Points != 1766 {
		t.Fatal(r)
	}
	raw, err := json.Marshal(SerializeModel(m, "Score", nil))
	if err != nil {
		t.Fatal(err)
	}
	var saved SerializedGame
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatal(err)
	}
	restored := MakeModelFromSerialized(&saved, nil, nil, spellbook.Spells{}, m.ArtifactPool, m.BuildingInfo, m.ArcanusMap.Data)
	if restored.GetHumanPlayer().Vanquished != 4 {
		t.Fatal("lost banishment credit")
	}
	if got := m.campaignScore(q); got.Won || got.Mastery || got.Points != 66 || got.RivalMaster != "Rival" {
		t.Fatal(got)
	}
	if got := m.campaignScore(p); !got.Won || !got.Mastery || got.Points != 2016 || got.RivalMaster != "" {
		t.Fatal(got)
	}
	p.Vanquished = 0
	q.Defeated = true
	if got := m.campaignScore(p); got.Banished != 0 {
		t.Fatal("rival defeated by a third party", got)
	}
	q.Defeated = false
	c := n.GetCities()[0]
	ChangeCityOwner(c, n, q, ChangeCityRemoveOwnerEnchantments)
	c.AddBuilding(building.BuildingFortress)
	if got := m.campaignScore(p); got.Banished != 1 {
		t.Fatal("mastery misses active rival", got)
	}
	p.Defeated = true
	if got := m.campaignScore(nil); got.Won || got.Points != 16 || got.RivalMaster != "" {
		t.Fatal(got)
	}
}
