package combat

import (
	"image"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/pathfinding"
)

func (m *CombatModel) resumeAfterVortex(u *ArmyUnit) {
	if u == nil {
		return
	}
	if u.GetHealth() > 0 && slices.Contains(m.GetArmy(u).units, u) {
		m.SelectedUnit = u
	} else {
		m.NextUnit()
	}
}

func (m *CombatModel) vortexStepAllowed(v *MagicVortex, x, y int) bool {
	// Vortices can cross occupied tiles and walls. The central lair,
	// tower or node is still impassable on the teleport movement map.
	return max(abs(v.X-x), abs(v.Y-y)) == 1 && m.IsInsideMap(x, y) && !m.structureAt(x, y)
}

// Roll both coordinates independently. The random part avoids a square
// within one orthogonal step of the previous position. The owner's
// optional fourth step can double back.
func (m *CombatModel) vortexStep(v *MagicVortex, roll func(int) int) image.Point {
	here := image.Pt(v.X, v.Y)
	previous := here
	if v.hasPrevious {
		previous = v.previous
	}
	if m.MaxWidth() <= 1 && m.MaxHeight() <= 1 {
		return here
	}
	for i := 0; i < 100; i++ {
		x, y := v.X+roll(3)-1, v.Y+roll(3)-1
		if !m.vortexStepAllowed(v, x, y) {
			continue
		}
		if i < 50 && abs(x-previous.X)+abs(y-previous.Y) <= 1 {
			continue
		}
		return image.Pt(x, y)
	}
	// Bound a degenerate roll stream without stepping off the tactical map.
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			if m.vortexStepAllowed(v, v.X+dx, v.Y+dy) {
				return image.Pt(v.X+dx, v.Y+dy)
			}
		}
	}
	return here
}

func (m *CombatModel) addVortex(v *MagicVortex) {
	v.Moved = true
	v.Id = m.NextMagicVortexId()
	m.MagicVortexes = append(m.MagicVortexes, v)
	m.clearPaths()
	m.tileCast("Magic Vortex", v.X, v.Y)
}

func (m *CombatModel) MoveMagicVortex(v *MagicVortex, actions AIUnitActionsInterface, indicators AddDamageIndicators, directed bool, x, y int) {
	step := func(to image.Point) {
		if !m.vortexStepAllowed(v, to.X, to.Y) {
			return
		}
		v.previous, v.hasPrevious = image.Pt(v.X, v.Y), true
		path := pathfinding.Path{to}
		actions.MoveMagicVortex(v, path)
		m.clearPaths()
		m.RemoteMoveMagicVortex(v, path)
		m.ApplyMagicVortexDamage(v, indicators)
	}
	if directed {
		step(image.Pt(x, y))
		return
	}
	for range 3 {
		step(m.vortexStep(v, dice.IntN))
	}
	// With no directed step the next round starts from this square.
	v.hasPrevious = false
}

func (m *CombatModel) ApplyMagicVortexDamage(v *MagicVortex, indicators AddDamageIndicators) {
	m.vortexDamage(v, indicators, dice.IntN, ComputeRoll)
}

func (m *CombatModel) vortexDamage(v *MagicVortex, indicators AddDamageIndicators, roll func(int) int, dice func(int, int) int) {
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			u := m.GetUnit(v.X+dx, v.Y+dy)
			if u == nil || u.GetHealth() <= 0 {
				continue
			}
			damage := 0
			if dx == 0 && dy == 0 {
				if u.IsMagicImmune(data.ChaosMagic) {
					continue
				}
				damage = 5
			} else if roll(3) == 0 {
				damage = lightning(5, data.ChaosMagic).damage(u, dice)
			} else {
				continue
			}
			if q := m.cues; q != nil && q.visible(u) {
				name := "Vortex arc"
				if dx == 0 && dy == 0 {
					name = "Vortex eye"
				}
				q.launch(name, image.Pt(v.X, v.Y), image.Pt(u.X, u.Y))
			}
			// The central hit ignores defense but is recorded as normal damage.
			hurt := min(damage, u.GetHealth())
			u.TakeDamage(damage, DamageNormal)
			m.RemoteDamage(u, DamageNormal, damage)
			indicators.AddDamageIndicator(u, hurt)
			m.RemoteDamageIndicator(u, hurt)
			if u.GetHealth() <= 0 {
				m.KillUnit(u)
			}
		}
	}
	if m.InsideTown(v.X, v.Y) {
		m.CollateralDamage += 5
	}
}
