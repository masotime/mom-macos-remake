package player

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

func TestHostilityTimingAndThresholds(t *testing.T) {
	a, b := testDiplomats()
	b.AwarePlayer(a)
	b.Personality = Aggressive
	r := b.PlayerRelations[a]
	b.HostilityReview = 2
	others := []*Player{a, b}
	never := func(n int) int { t.Fatalf("premature d%d", n); return 0 }
	b.reviewHostility(99, others, never)
	b.reviewHostility(100, others, never)
	if b.HostilityReview != 1 {
		t.Fatal("timer before turn 100")
	}
	test := func(want Hostility, faces ...int) {
		t.Helper()
		b.HostilityReview = 1
		b.reviewHostility(101, others, func(n int) int {
			if n == 10 {
				return 9
			}
			if n != 100 || len(faces) == 0 {
				t.Fatalf("unexpected d%d", n)
			}
			v := faces[0]
			faces = faces[1:]
			return v - 1
		})
		if len(faces) != 0 || r.Hostility != want || b.HostilityReview != 25 {
			t.Errorf("got %d want %d, rolls left %v, timer %d", r.Hostility, want, faces, b.HostilityReview)
		}
	}
	// Strictly under 25 + 10. The last two rolls both have to pass.
	test(HostilityNone, 35)
	test(HostilityAnnoyed, 34, 35)
	test(HostilityAnnoyed, 34, 34, 35)
	test(HostilityWarlike, 34, 34, 34)
	r.VisibleRelation = -5
	r.HiddenRelation = -1
	b.Personality = Lawful
	test(HostilityNone, 91)
	test(HostilityAnnoyed, 90, 91)
	r.Treaty = data.TreatyPact
	test(HostilityNone)
	a.CastingSpell = spellbook.SpellOfMastery
	test(HostilityWarlike, 100, 100, 100)
	if !b.ProtectedFrom(a) {
		t.Fatal("hostility must not cancel pact")
	}
}

func TestWartimeHostility(t *testing.T) {
	a, b := testDiplomats()
	b.AttackedBy(a)
	r := b.PlayerRelations[a]
	if r.Hostility != 2 || b.HostilityReview < 16 || b.HostilityReview > 25 {
		t.Fatal("reaction")
	}
	a.DeclareWar(b)
	if r.Hostility != 3 || a.PlayerRelations[b].Hostility != 3 {
		t.Fatal("declaration")
	}
	for _, test := range []struct {
		p     Personality
		count int
	}{{Maniacal, 4}, {Ruthless, 2}, {Aggressive, 0}, {Chaotic, 1}, {Lawful, 1}, {Peaceful, 1}} {
		b.Personality = test.p
		count := 0
		for face := range 10 {
			b.HostilityReview = 0
			b.reviewHostility(120, []*Player{a}, func(n int) int { return face })
			if r.Hostility == 4 {
				count++
			} else if r.Hostility != 3 {
				t.Fatal(r.Hostility)
			}
		}
		if count != test.count {
			t.Errorf("%s %d", test.p, count)
		}
	}
	b.HostilityReview = 0
	b.reviewHostility(130, []*Player{a}, func(n int) int { return 0 })
	if b.HostilityReview != 16 || r.Hostility != HostilityJihad {
		t.Fatal("first face")
	}
	s := SerializePlayer(b)
	restored, _, link := ReconstructPlayer(&s, nil, spellbook.Spells{}, nil, nil)
	link([]*Player{a, restored})
	if restored.HostilityReview != 16 || restored.PlayerRelations[a].Hostility != HostilityJihad {
		t.Fatal("lost AI state")
	}
	b.AttackedBy(a)
	if r.Hostility != HostilityWarlike {
		t.Fatal("attacked during war")
	}
	a.SignTreaty(b, data.TreatyNone)
	if r.Hostility != HostilityNone {
		t.Fatal("war did not end")
	}
}
