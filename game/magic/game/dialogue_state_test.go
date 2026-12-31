package game

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy/dialogue"
	"github.com/kazzmir/master-of-magic/game/magic/player"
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
		if r.Dialogue.Greeting != player.GreetingDone || r.Dialogue.Pending.Group != 0 {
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
		r.Dialogue.Greeting, r.Dialogue.SpellGift = player.GreetingDue, "A gift"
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
			restored.Dialogue.Greeting != player.GreetingDue || restored.Dialogue.Reply.Group != dialogue.Distrust {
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

func TestFirstGreetingAtMonthEnd(t *testing.T) {
	for persona := player.Maniacal; persona <= player.Peaceful; persona++ {
		g, h, rival, _ := conquestFixture()
		conquestTown(h, 1, true)
		town := conquestTown(rival, 4, true)
		rival.Personality = persona
		h.LiftFogSquare(town.X, town.Y, 0, town.Plane)
		if !g.discoverWizards() || g.discoverWizards() || len(g.Events) != 0 {
			t.Fatal("sighting must record contact without opening an audience")
		}
		if len(g.Model.DiplomaticPlayers()) != 2 {
			t.Fatal("counted a neutral wizard")
		}
		r := h.PlayerRelations[rival]
		if r.Dialogue.Greeting != player.ContactMade {
			t.Fatal("missed contact")
		}
		// An active fortress is required, but exile does not spend the introduction.
		rival.Banished = true
		g.Model.AdvanceDiplomacy()
		if len(g.Events) != 0 || r.Dialogue.Greeting != player.GreetingDue {
			t.Fatal("exile consumed the greeting")
		}
		rival.Banished = false
		r.SetMessage(dialogue.Message{Group: dialogue.CitySpell})
		g.Model.AdvanceDiplomacy()
		if len(g.Events) != 1 {
			t.Fatal("expected one audience", persona, len(g.Events))
		}
		event := (<-g.Events).(*GameEventDiplomacy)
		if event.Enemy != rival || event.Envoy.Message.Group != dialogue.Introduction+dialogue.Group(persona-player.Maniacal) {
			t.Fatal("wrong introduction", persona, event.Envoy)
		}
		event.afterAudience()
		g.Model.AdvanceDiplomacy()
		if r.Dialogue.Greeting != player.GreetingDone || len(g.Events) != 0 {
			t.Fatal("introduced a known rival twice", persona)
		}
	}
}

func TestFirstContactAtWar(t *testing.T) {
	for _, seen := range []bool{false, true} {
		g, h, rival, _ := conquestFixture()
		conquestTown(h, 1, true)
		conquestTown(rival, 4, true)
		rival.Personality = player.Peaceful
		if seen {
			g.Model.MakeWizardContact(h, rival)
		}
		rival.DeclareWar(h)
		count := 0
		g.Model.advanceDiplomacy(func(e GameEvent) {
			msg := e.(*GameEventDiplomacy).Envoy.Message
			if msg.Group != 20 {
				t.Fatal("expected peaceful introduction", msg)
			}
			count++
		})
		if count != 1 || h.PlayerRelations[rival].Treaty != data.TreatyWar || rival.PlayerRelations[h].Treaty != data.TreatyWar {
			t.Fatal("first declaration or greeting was lost")
		}
	}
}
