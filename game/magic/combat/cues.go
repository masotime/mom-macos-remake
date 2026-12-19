package combat

import (
	"image"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
)

// Unlike a projectile, a cue can never change combat. Its outcome has
// already been rolled. Store the tile now, including a fatal impact.
type cue struct {
	spellClock
	at, from image.Point
	damage   int
}

type effectTrack struct {
	visible func(*ArmyUnit) bool
	caption func(*ArmyUnit, string)
	active  []cue
}

const lightningInterval = 16

func (q *effectTrack) show(name string, unit *ArmyUnit, damage int) {
	if q == nil || !q.visible(unit) {
		return
	}
	e := LookupEffect(name)
	switch name {
	case "Wrack", "Terror", "Regeneration", "Mana Leak":
		e.Frames = 36
	}
	delay := 0
	for _, other := range q.active {
		// Preserve an entire salvo even for five hits on one enemy.
		if name == "Lightning Bolt" && other.clip.Name == name {
			delay = max(delay, lightningInterval-other.tick-1)
		} else if other.at == image.Pt(unit.X, unit.Y) && other.clip.Name != name {
			delay = max(delay, other.clip.Frames/2-other.tick-1)
		}
	}
	q.active = append(q.active, cue{spellClock: spellClock{e, -1 - delay}, at: image.Pt(unit.X, unit.Y), damage: damage})
}

// These transients belong to the spell queue so a tile cast, including
// one on empty ground, completes before the next action.
func (m *CombatModel) tileCast(name string, x, y int) {
	if m.cues != nil {
		m.AddProjectile((&Projectile{Target: &ArmyUnit{X: x, Y: y}}).present(name))
	}
}

func (s *CombatScreen) drawCues(dst *ebiten.Image) {
	if q := s.Model.cues; q != nil {
		for _, c := range q.active {
			target := s.atTile(dst, c.at.X, c.at.Y)
			if c.clip.Scope == Technique {
				c.interaction(s.atTile(dst, c.from.X, c.from.Y), target)
			} else {
				c.draw(target)
			}
		}
	}
}

func (s *CombatScreen) advanceCues() {
	q := s.Model.cues
	if q == nil {
		return
	}
	for i := range q.active {
		c := &q.active[i]
		c.tick++
		if c.tick == 0 && c.clip.Name == "Lightning Bolt" && s.AudioCache != nil {
			if sound, err := s.AudioCache.GetSound(LightningBoltSound); err == nil {
				sound.Play()
			}
		}
		if c.tick == c.clip.Frames/2 && c.damage >= 0 {
			// Visibility was checked at impact. The target may be gone.
			s.addDamageAt(c.at.X, c.at.Y, c.damage)
		}
	}
	q.active = slices.DeleteFunc(q.active, func(c cue) bool { return c.tick >= c.clip.Frames })
}

// Both human and automatic casters must finish the cast before issuing
// another command. A summon queues its rise separately from the circle,
// and an impact (e.g. a revival) can queue a second animation.
func (s *CombatScreen) resolveCast(yield coroutine.YieldFunc) CombatUpdates {
	var updates CombatUpdates
	for {
		if s.ProcessEvents(yield).SingleAuto {
			updates.SingleAuto = true
		}
		if len(s.Model.Projectiles) > 0 || s.Model.RemoteProjectiles > 0 {
			s.doProjectiles(yield)
		}
		s.finishCues(yield)
		if len(s.Events) == 0 {
			return updates
		}
	}
}

// Animate any remaining cues before victory, defeat or a new command.
// Cues triggered during an attack also run during its recovery frames.
func (s *CombatScreen) finishCues(yield coroutine.YieldFunc) {
	for s.Model.cues != nil && len(s.Model.cues.active) > 0 {
		s.Counter++
		s.ProcessInput()
		s.UpdateDamageIndicators()
		s.UpdateAnimations()
		if yield() != nil {
			return
		}
	}
}

func (s *CombatScreen) observeEffects() {
	if s.Model.cues != nil {
		s.Model.Observer.RemoveObserver(s.Model.cues)
	}
	s.Model.cues = &effectTrack{visible: s.IsUnitVisible, caption: func(u *ArmyUnit, text string) {
		// A second strike can repeat the same save before the first
		// label has faded. Keep both rolls in the log, one on the tile.
		if strings.HasSuffix(text, " resisted") {
			for i, old := range s.DamageIndicators {
				if old.X == u.X && old.Y == u.Y && old.Caption == text {
					s.DamageIndicators[i].Life = 65
					s.DamageIndicators[i].Count = 0
					return
				}
			}
		}
		s.DamageIndicators = append(s.DamageIndicators, DamageIndicator{
			X: u.X, Y: u.Y, Caption: text, Life: 65,
		})
	}}
	s.Model.Observer.AddObserver(s.Model.cues)
}

// A revival already has a model and a square. Only a live HD renderer
// should place it below ground for the reveal.
func (m *CombatModel) rise(unit *ArmyUnit) {
	if m.cues != nil {
		unit.SetHeight(-18)
		m.Events <- &CombatEventSummonUnit{Unit: unit}
	}
}

func risingHeight(tick int) int { return min(0, -18+max(0, tick)/3) }

func (s *CombatScreen) wallCast(name string) {
	create := createWallOfFire
	if name == "Wall of Darkness" {
		create = createWallOfDarkness
	}
	create(s.Model.Tiles, TownCenterX, TownCenterY, 4, s.Counter)
	s.Model.tileCast(name, TownCenterX, TownCenterY)
}
