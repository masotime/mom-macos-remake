package game

import (
	"image"

	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/player"
)

// The original has two independent records. Awareness uncovers a square
// around each town for the human. Rival spell targeting uses a town list.
func revealTown(observer *player.Player, town *city.City) {
	if observer.IsHuman() {
		if town.GetBanner() != observer.GetBanner() {
			observer.ExploreFogSquare(town.X, town.Y, 1, town.Plane)
		}
	} else if !observer.IsNeutral() {
		observer.RememberTown(town)
	}
}

// Only a moving scout makes this report. A report can reach beyond live
// sight, and seeing a human town does not introduce its ruler to the AI.
func (m *GameModel) scoutTowns(p *player.Player, party *player.UnitStack) {
	if p.IsNeutral() || party.IsEmpty() {
		return
	}
	radius := party.GetSightRange()
	world := m.GetMap(party.Plane())
	if radius <= 0 || world == nil {
		return
	}
	at := image.Pt(party.X(), party.Y())
	for _, owner := range m.Players {
		if owner == p || owner.IsNeutral() {
			continue
		}
		for _, c := range owner.Cities {
			if c.Plane == party.Plane() && world.WrapDistance(at, image.Pt(c.X, c.Y)) <= max(3, radius) {
				p.RememberTown(c)
			}
		}
	}
}

func (m *GameModel) scoutArrival(p *player.Player, party *player.UnitStack) {
	p.LiftFogSquare(party.X(), party.Y(), party.GetSightRange(), party.Plane())
	m.scoutTowns(p, party)
}

// Older native saves only have fog. Infer their targets once. Even an
// empty report list is written explicitly on the next save.
func (m *GameModel) restoreTownReports() {
	for _, owner := range m.Players {
		for _, c := range owner.Cities {
			if c.KnownBy != nil {
				continue
			}
			for _, p := range m.Players {
				if !p.IsNeutral() && p != owner && p.IsTileExplored(c.X, c.Y, c.Plane) {
					p.RememberTown(c)
				}
			}
		}
	}
}
