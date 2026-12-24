package player

import (
	"fmt"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

func TestExchangeLimits(t *testing.T) {
	from, to := &Player{}, &Player{}
	for i := 80; i > 0; i-- {
		from.KnownSpells.AddSpell(spellbook.Spell{Name: fmt.Sprintf("Spell %d", i), Index: i, Magic: data.ArcaneMagic, ResearchCost: i})
	}
	draws := 0
	got := from.ExchangeSpells(to, 6, func(n int) int {
		if n != 80 {
			t.Fatalf("candidate die changed to d%d", n)
		}
		draws++
		return (draws - 1) % n
	})
	// Outside the pool, a price of 4 becomes 6. Ten offers fill
	// the list before reaching the trial limit.
	if len(got) != 10 || draws != 13 || got[0].Index != 4 || got[9].Index != 13 {
		t.Fatalf("offers %d, draws %d", len(got), draws)
	}
	draws = 0
	got = from.ExchangeSpells(to, 0, func(int) int { draws++; return 0 })
	if draws != 100 || len(got) != 1 || got[0].Index != 1 || from.KnownSpells.Spells[0].Index != 80 {
		t.Fatalf("repeat draws %d, offers %d or changed source order", draws, len(got))
	}
}
