package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// This review precedes casting and movement. A wizard with ample reserves
// still retires cheap troops independently of the later deficit review.
func (m *GameModel) retireObsoleteUnits() {
	if m.TurnNumber < 100 || m.GetAggressiveAI() {
		return
	}
	review := m.TurnNumber%25 == 0
	if m.averageUnitCost == nil {
		if !review {
			return
		}
		m.averageUnitCost = make(map[*player.Player]int)
	}
	for _, p := range m.Players {
		if p.IsHuman() || p.IsNeutral() || p.Skip || p.Defeated {
			continue
		}
		if !review && m.averageUnitCost[p] < 2 {
			continue
		}
		average, retired := obsoleteUnits(p, review, m.averageUnitCost[p])
		m.averageUnitCost[p] = average
		for _, u := range retired {
			m.spellCasualty(p, u)
		}
	}
}

func countsTowardAverage(raw units.Unit) bool {
	return !raw.HasAbility(data.AbilityCreateOutpost) && !raw.HasAbility(data.AbilityMeld) &&
		!raw.HasAbility(data.AbilityConstruction) && !raw.HasAbility(data.AbilityTransport)
}

func obsoleteUnits(p *player.Player, review bool, average int) (int, []units.StackUnit) {
	roster := recruitmentList(p)
	if review {
		sum, n := 0, 0
		for _, u := range roster {
			raw := u.GetRawUnit()
			if countsTowardAverage(raw) {
				sum += raw.StrategicCost()
				n++
			}
		}
		if n > 0 {
			average = sum / n
		}
	}
	cutoff := average / 2
	if cutoff == 0 {
		return average, nil
	}

	// City lists take the first nine recruits on the square, including
	// separate orders. Only the field check exempts heroes and specialists.
	cities := p.GetCities()
	guards := make(map[data.PlanePoint][]units.StackUnit, len(cities))
	for _, c := range cities {
		guards[data.PlanePoint{X: c.X, Y: c.Y, Plane: c.Plane}] = nil
	}
	var field, retired []units.StackUnit
	for _, u := range roster {
		pos := data.PlanePoint{X: u.GetX(), Y: u.GetY(), Plane: u.GetPlane()}
		if group, ok := guards[pos]; ok && len(group) < 9 {
			guards[pos] = append(group, u)
			continue
		}
		raw := u.GetRawUnit()
		if raw.Race != data.RaceHero && !raw.Equals(units.Trireme) && countsTowardAverage(raw) && raw.StrategicCost() < cutoff {
			field = append(field, u)
		}
	}
	if review {
		for _, c := range cities {
			for _, u := range guards[data.PlanePoint{X: c.X, Y: c.Y, Plane: c.Plane}] {
				if u.GetRawUnit().StrategicCost() < cutoff {
					retired = append(retired, u)
					break
				}
			}
		}
	}
	return average, append(retired, field...)
}
