package game

import (
	"fmt"

	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/player"
)

type battleItems struct {
	recipient *player.Player
	pool      []*artifact.Artifact
	lost      int
}

func gatherItems(state combat.CombatState, strategic bool, attacker, defender *player.Player, attack, defense *player.UnitStack) battleItems {
	var b battleItems
	if !strategic {
		if state.IsWinner(combat.TeamAttacker) {
			b.recipient = attacker
		}
		if state.IsWinner(combat.TeamDefender) {
			b.recipient = defender
		}
	}
	if b.recipient != nil && b.recipient.IsNeutral() {
		b.recipient = nil
	}
	collect := func(p *player.Player, s *player.UnitStack) {
		for _, u := range s.Units() {
			h, ok := u.(*hero.Hero)
			if !ok {
				continue
			}
			if h.GetHealth() > 0 {
				// Regeneration or a tactical revival can undo the lethal hit.
				if h.Status == hero.StatusDead {
					h.SetStatus(hero.StatusEmployed)
				}
				continue
			}
			for i, item := range h.Equipment {
				if item == nil {
					continue
				}
				h.Equipment[i] = nil
				if p.IsHuman() && p != b.recipient {
					b.lost++
				}
				if b.recipient != nil && len(b.pool) < 18 {
					b.pool = append(b.pool, item)
				}
			}
		}
	}
	collect(defender, defense)
	collect(attacker, attack)
	return b
}

func (b battleItems) report() string {
	count, verb := b.lost, "lost"
	if b.recipient != nil && b.recipient.IsHuman() {
		count, verb = len(b.pool), "recovered"
	}
	if count == 0 {
		return ""
	}
	if count == 1 {
		return "1 artifact " + verb
	}
	return fmt.Sprintf("%d artifacts %s", count, verb)
}
