package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"testing"
)

func TestRivalTownCasts(t *testing.T) {
	g, h, p, _ := conquestFixture()
	home := conquestTown(p, 0, true)
	remote := conquestTown(p, 1, false)
	remote.Plane = data.PlaneMyrror
	g.Model.TurnNumber = 80
	h.Wizard.Books = []data.WizardBook{{Magic: data.DeathMagic, Count: 7}, {Magic: data.ChaosMagic, Count: 4}}
	for _, name := range []string{"Wall of Stone", "Prosperity", "Prosperity", "Spell Ward", "Spell Ward", "Dark Rituals"} {
		g.doCastSpell(p, spellbook.Spell{Name: name})
	}
	if !home.Buildings.Contains(building.BuildingCityWalls) || !home.HasEnchantment(data.CityEnchantmentProsperity) || !remote.HasEnchantment(data.CityEnchantmentProsperity) {
		t.Fatal("fortress and then other plane")
	}
	if home.HasEnchantment(data.CityEnchantmentDarkRituals) || !home.HasEnchantment(data.CityEnchantmentDeathWard) || !home.HasEnchantment(data.CityEnchantmentChaosWard) {
		t.Fatal("Temple and ward checks", home.Enchantments)
	}
	remote.AddBuilding(building.BuildingTemple)
	remote.AddEnchantment(data.CityEnchantmentCursedLands, h.GetBanner())
	g.doCastSpell(p, spellbook.Spell{Name: "Dark Rituals"})
	home.AddEnchantment(data.CityEnchantmentConsecration, p.GetBanner())
	g.doCastSpell(p, spellbook.Spell{Name: "Consecration"})
	if !remote.HasEnchantment(data.CityEnchantmentDarkRituals) || remote.HasEnchantment(data.CityEnchantmentCursedLands) {
		t.Fatal("missing callback effects")
	}
	if len(g.Events) > 0 || g.Model.Plane != data.PlaneArcanus {
		t.Fatal("human UI disturbed")
	}
}
func TestRivalCurseRespectsKnowledgeAndWards(t *testing.T) {
	g, h, p, n := conquestFixture()
	fort := conquestTown(h, 1, true)
	target := conquestTown(h, 2, false)
	target.Plane = data.PlaneMyrror
	conquestTown(n, 3, true)
	s := spellbook.Spell{Name: "Famine", Magic: data.DeathMagic, CastCost: 100}
	p.DeclareWar(h)
	if ai.EnemyTown(p, g.Model, s) != nil {
		t.Fatal("unknown towns")
	}
	p.ExploreFogSquare(2, 1, 2, data.PlaneMyrror)
	p.ExploreFogSquare(2, 1, 2, data.PlaneArcanus)
	if ai.EnemyTown(p, g.Model, s) != fort {
		t.Fatal("strongest target")
	}
	fort.AddEnchantment(data.CityEnchantmentDeathWard, h.GetBanner())
	g.doCastSpell(p, s)
	if !target.HasEnchantment(data.CityEnchantmentFamine) || ai.EnemyTown(p, g.Model, s) != nil {
		t.Fatal("duplicate or protected")
	}
	if _, ok := (<-g.Events).(*GameEventNotice); !ok || g.Model.Plane != data.PlaneArcanus {
		t.Fatal("should notify without moving camera")
	}
}
