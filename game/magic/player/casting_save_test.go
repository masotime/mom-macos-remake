package player

import (
	"encoding/json"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

func TestRestoreCastingOrder(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		cost, itemCost, want int
	}{
		{"Create Artifact", 635, 850, 635},
		{"Enchant Item", 0, 420, 420},
		{"Create Artifact", 0, 850, 850},
		{"Disjunction", 350, 0, 350},
		{"Spell of Mastery", 0, 420, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			all := spellbook.Spells{Spells: []spellbook.Spell{{Name: tc.name}}}
			order := SerializedPlayer{CastingSpell: tc.name, CastingSpellProgress: 33, CastingOverrideCost: tc.cost}
			if tc.itemCost != 0 {
				order.CreateArtifact = &artifact.SerializedArtifact{Name: "Test", Cost: tc.itemCost}
			}
			raw, err := json.Marshal(order)
			if err != nil {
				t.Fatal(err)
			}
			var save SerializedPlayer
			if err := json.Unmarshal(raw, &save); err != nil {
				t.Fatal(err)
			}
			p, _, _ := ReconstructPlayer(&save, nil, all, nil, nil)
			if p.CastingSpell.Name != tc.name || p.CastingSpell.OverrideCost != tc.want || p.CastingSpellProgress != 33 {
				t.Fatalf("bad restored order %q (%d/%d)", p.CastingSpell.Name, p.CastingSpellProgress, p.CastingSpell.OverrideCost)
			}
			next := SerializePlayer(p)
			if next.CastingOverrideCost != tc.want {
				t.Errorf("cost lost on next save: %d", next.CastingOverrideCost)
			}
		})
	}
}

func TestLegacyMasteryOrder(t *testing.T) {
	spell := spellbook.SpellOfMastery
	spell.CastCost = 5000
	spell.Eligibility = spellbook.EligibilityOverlandOnly
	all := spellbook.Spells{Spells: []spellbook.Spell{spell}}
	order := SerializedPlayer{CastingSpell: spell.Name, SpellOfMasteryCost: 38000, CastingSpellProgress: 37891}
	p, _, _ := ReconstructPlayer(&order, nil, all, nil, nil)
	if p.RemainingSpellCost() != 109 {
		t.Fatal(p.CastingCost, p.CastingSpellProgress)
	}
	next := SerializePlayer(p)
	if next.CastingCost != 38000 {
		t.Fatal(next.CastingCost)
	}
	p.OrderSpell(spell)
	if p.CastingCost != 5000 || p.RemainingSpellCost() != 5000 {
		t.Fatal(p.CastingCost, p.CastingSpellProgress)
	}
	next = SerializePlayer(p)
	q, _, _ := ReconstructPlayer(&next, nil, all, nil, nil)
	if q.CastingCost != 5000 || q.SpellOfMasteryCost != 38000 {
		t.Fatal(q.CastingCost, q.SpellOfMasteryCost)
	}
}
