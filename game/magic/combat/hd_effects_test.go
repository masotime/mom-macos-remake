package combat

import (
	"os"
	"strings"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/help"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestBattleEffectTopics(t *testing.T) {
	root := os.Getenv("MOM_DATA")
	if root == "" {
		t.Skip("set MOM_DATA to check the live spell reference")
	}
	cache := lbx.CacheFromPath(root)
	h, err := help.ReadHelpFromCache(cache)
	if err != nil {
		t.Fatal(err)
	}
	m := strategicFixture(true, units.HighMenSpearmen, units.Skeleton)
	m.AllSpells, err = spellbook.ReadSpellsFromCache(cache)
	if err != nil {
		t.Fatal(err)
	}
	old := scale.HD
	scale.HD = true
	defer func() { scale.HD = old }()
	m.Zone.Encounter = ZoneChaosNode
	m.Influence = data.ChaosMagic
	m.AttackingArmy.Player.GetWizard().Name = "My · Wizard"
	for e := data.CombatEnchantmentHighPrayer; e <= data.CombatEnchantmentWrack; e++ {
		m.AttackingArmy.AddEnchantment(e)
	}
	effects := m.battleEffects(nil)
	if len(effects) != 17 {
		t.Fatal(effects)
	}
	for _, name := range []string{"Crusade", "Holy Arms", "Heavenly Light", "Charm of Life", "Chaos Surge", "Eternal Night", "Cloud of Shadow", "Zombie Mastery"} {
		effects = append(effects, battleEffect{name: name})
	}
	for _, e := range effects {
		topic := e.entries(m, &h)[0]
		if topic.Text == "" || strings.HasPrefix(topic.Text, "No description") {
			t.Errorf("empty help for %s", e.name)
		}
		if e.name == "True Light" && (e.source != "My · Wizard" || !strings.Contains(topic.Text, "Torin") || topic.RarityGems == 0) {
			t.Errorf("missing source, rule or rarity for %s", e.name)
		}
	}
	c := CombatScreen{Model: m, Cache: cache}
	g := c.MakeInfoUI(func() { t.Fatal("closed list while inspecting effect") })
	rows := g.Elements[1]
	if len(rows) != 15 {
		t.Fatalf("got %d rows and controls", len(rows))
	}
	for _, index := range []int{1, 12, 14, 5, 13, 2} {
		row := rows[index]
		row.LeftClick(row)
		if index >= 13 {
			continue
		}
		if len(g.Elements[2]) != 1 {
			t.Fatalf("row %d did not open", index)
		}
		entry := g.Elements[2][0]
		entry.Escape(entry)
		g.Delays[0].Func()
		g.Delays = nil
		if len(g.Elements[2]) != 0 {
			t.Fatal("detail stayed open")
		}
	}
}
