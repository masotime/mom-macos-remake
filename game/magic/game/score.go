package game

import (
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/score"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
)

// Slots are stable even after elimination. The same wizard returning and
// losing another fortress must never yield a second fifty points.
func (m *GameModel) creditBanishment(winner, loser *player.Player) {
	if winner.IsHuman() && !loser.IsNeutral() && winner != loser {
		if i := slices.Index(m.Players, loser); i >= 0 {
			winner.Vanquished |= 1 << i
		}
	}
}

func (m *GameModel) campaignScore(master *player.Player) score.Report {
	p := m.GetHumanPlayer()
	r := score.Report{
		Entry: score.Entry{Name: p.Wizard.Name, Portrait: int(p.Wizard.Base), Race: p.Wizard.Race.String(), Difficulty: m.Settings.DifficultyString()},
		Turn:  int(m.TurnNumber), Fame: p.GetFame(),
		Won: !p.Defeated && (master == nil || master == p), Mastery: master == p,
	}
	if master != nil && master != p {
		r.RivalMaster = master.Wizard.Name
	}
	var seen [241]bool
	for _, s := range p.KnownSpells.Spells {
		if s.Index > 0 && s.Index < len(seen) && !seen[s.Index] {
			seen[s.Index] = true
			r.Spells++
		}
	}
	for _, c := range p.Cities {
		r.Citizens += c.Citizens()
	}
	for i, q := range m.Players {
		if q == p || q.IsNeutral() {
			continue
		}
		if p.Vanquished&(1<<i) != 0 || (r.Mastery && !q.Defeated && !q.Banished && q.FindFortressCity() != nil) {
			r.Banished++
		}
	}
	r.Calculate(m.GetDifficulty(), !p.Banished && p.FindFortressCity() != nil)
	return r
}

func (g *Game) endCampaign(yield coroutine.YieldFunc, master *player.Player) {
	if !g.WatchMode && g.Model.GetHumanPlayer().IsHuman() {
		report := g.Model.campaignScore(master)
		pages := score.Results(report, !g.Sample)
		g.PushDrawer(pages.Draw)
		pages.Run(yield)
		g.PopDrawer()
	}
	g.State = GameStateQuit
	// Research prompts and other orders queued beside either ending are obsolete.
	for {
		select {
		case <-g.Events:
		default:
			return
		}
	}
}
