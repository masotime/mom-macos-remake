package game

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy/dialogue"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

func TestDialogueAcrossTurnsAndSaves(t *testing.T) {
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		g, p, rival, _ := turnWorld()
		p.AwarePlayer(rival)
		rival.AwarePlayer(p)
		town := rival.GetCities()[0]
		town.Plane, town.Name = plane, "Harbor"
		r := p.PlayerRelations[rival]
		if r.Dialogue.GreetingDue || r.Dialogue.Pending.Group != 0 {
			t.Fatal("invented business before an incident")
		}
		g.townReaction(p, town, spellbook.Spell{Name: "Famine"})
		g.townReaction(p, town, spellbook.Spell{Name: "Evil Presence"})
		if got := r.Dialogue.Pending; got != (dialogue.Message{Group: dialogue.CitySpell, City: "Harbor", Subject: "Famine"}) {
			t.Fatal("equal strength must keep first incident", got)
		}
		town.Population = 8000
		g.Model.defendedTown(p, rival, town)
		rival.ReactToGlobal(p, data.EnchantmentWindMastery, false, 0, 0)
		rival.ReactToGlobal(p, data.EnchantmentAuraOfMajesty, false, 0, 0)
		town.Name = "Renamed"
		if got := r.Dialogue.Pending; got != (dialogue.Message{Group: dialogue.CityAttack, City: "Harbor", CitySize: "Village"}) {
			t.Fatal("lost the strongest incident or original city", got)
		}
		r.Dialogue.GreetingDue, r.Dialogue.SpellGift = true, "A gift"
		r.Dialogue.BrokenTreaty = data.TreatyPact
		r.Dialogue.Reply = dialogue.Message{Group: dialogue.Distrust}
		model := roundTripFieldwork(t, g.Model)
		h, other := model.Players[0], model.Players[1]
		restored := h.PlayerRelations[other]
		if restored == nil || *restored != *r {
			t.Fatalf("%v: relationship changed on load: %+v, want %+v", plane, restored, r)
		}
		h.RecoverInterestWith(other)
		if restored.PendingAction || restored.ActionStrength != 0 || restored.Dialogue.Pending.Group != 0 ||
			restored.Dialogue.SpellGift != "A gift" || restored.Dialogue.BrokenTreaty != data.TreatyPact ||
			!restored.Dialogue.GreetingDue || restored.Dialogue.Reply.Group != dialogue.Distrust {
			t.Fatal("wrong memories survived the month", restored)
		}
		other.ReactToGlobal(h, data.EnchantmentEvilOmens, false, 1, 0)
		other.ReactToGlobal(h, data.EnchantmentArmageddon, false, 1, 0)
		if restored.Dialogue.Pending.Subject != "Armageddon" {
			t.Fatal("lost the offending spell", restored)
		}
		// At this opinion the -50 for Mastery scales down to -25,
		// tying Armageddon. The previous spell still wins.
		other.ReactToMastery(h, false, 1, 0)
		if restored.Dialogue.Pending.Group != dialogue.Enchantment || restored.ActionStrength != -25 {
			t.Fatal("ranked raw instead of adjusted strength", restored)
		}
		h.RecoverInterestWith(other)
		other.ReactToMastery(h, false, 2, 0)
		if restored.Dialogue.Pending.Group != dialogue.Mastery {
			t.Fatal("Mastery", restored)
		}
	}
}
