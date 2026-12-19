package combat

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/colorm"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/game/magic/unitview"
	"github.com/kazzmir/master-of-magic/game/magic/util"
)

// Motion selects a visual rehearsal. These never submit orders, consume
// ammunition, roll damage or touch the campaign's random number stream.
type Motion int

const (
	Rest Motion = iota
	Walk
	Strike
	Shoot
	Guard
	Emerge
	Rotate
)

var motionLabels = [...]string{"Idle", "Move", "Melee", "Ranged", "Defend", "Emerge", "Turntable"}

func (m Motion) String() string { return motionLabels[m] }
func (m Motion) Ticks() int     { return [...]int{120, 96, 60, 72, 60, 66, 192}[m] }

// RangedRelease is the rehearsal tick when the first missile and its sound start.
const RangedRelease = 19

type Framing int

const (
	Pair Framing = iota
	Company
	Single
)

type RehearsalView struct {
	Motion  Motion
	Framing Framing
	Facing  units.Facing
	Terrain string
	Figures int
	Zoom    float64
}

type Rehearsal struct {
	screen        CombatScreen
	actor, target *ArmyUnit
}

func NewRehearsal(actor, target units.Unit, banner, other data.BannerType) *Rehearsal {
	m := &CombatModel{DefendingArmy: &Army{}, AttackingArmy: &Army{}, Tiles: make([][]Tile, 30)}
	// drawGround only needs the dimensions and plane of the clear board.
	m.Tiles[0] = make([]Tile, 30)
	unit := func(def units.Unit, b data.BannerType, team Team) *ArmyUnit {
		troop := units.MakeOverworldUnit(def, 0, 0, data.PlaneArcanus)
		troop.Banner = b
		return &ArmyUnit{Model: m, Unit: troop, Team: team}
	}
	return &Rehearsal{screen: CombatScreen{Model: m, ImageCache: util.MakeImageCache(nil)},
		actor: unit(actor, banner, TeamAttacker), target: unit(target, other, TeamDefender)}
}

// Keep the active unit's textures for all directions, release them when
// casting a different pair. Both sides use the unmodified battle pose clock.
func (r *Rehearsal) Close() { r.screen.ImageCache.Clear() }

func (r *Rehearsal) position(v RehearsalView, tick int) {
	c, a, b := &r.screen, r.actor, r.target
	c.Counter = uint64(tick)
	c.moveStart, c.meleeStart, c.releaseAt = 0, 9, 10
	c.shooter = nil
	a.Attacking, a.Moving, a.Defending, a.Height = false, false, false, 0
	b.Attacking, b.Defending = false, false
	a.Facing = v.Facing
	body := a.Unit.(*units.OverworldUnit)
	full := body.GetVisibleCount()
	body.Damage = body.GetMaxHealth() * (full - min(full, max(1, v.Figures))) / full
	switch v.Motion {
	case Walk:
		a.Moving = true
	case Strike:
		a.Attacking, b.Defending = tick >= 9, tick >= 9
	case Shoot:
		if tick >= 10 {
			c.shooter = a
		}
		c.meleeStart = 37
		b.Defending = tick >= 37
	case Guard:
		b.Attacking, a.Defending = tick >= 9, tick >= 9
	case Emerge:
		a.Height = min(0, tick/3-unitview.MergeDepth)
	case Rotate:
		a.Facing = (v.Facing + units.Facing(tick/24)) % 8
	}
	b.Facing = (a.Facing + 4) % 8
}

func (r *Rehearsal) Pose(v RehearsalView, tick int) (int, units.Facing) {
	r.position(v, tick)
	return r.screen.guardPose(r.actor), r.actor.Facing
}

// Draw accepts any frame in any order. Rewind needs no simulation, delayed
// actions or RNG. The tactical shader, pose selector, formation and shot
// painter are the same implementations used by the live battlefield.
func (r *Rehearsal) Draw(dst *ebiten.Image, v RehearsalView, tick int) bool {
	r.position(v, tick)
	c, a, b := &r.screen, r.actor, r.target
	zoom := max(1., min(v.Zoom, 5.))
	pair := v.Framing == Pair
	if pair && v.Motion == Shoot {
		zoom = min(zoom, 3.5)
	}
	theta := (float64(a.Facing) - 2) * math.Pi / 4
	dx, dy := math.Cos(theta), math.Sin(theta)*.56
	x, y := 160., 100+5.3*zoom
	distance := 32.
	if v.Motion == Shoot {
		distance = 72
	}
	if v.Motion == Walk {
		distance = 54
	}
	if pair && v.Motion == Rotate {
		distance = 43
	}
	// The paired composition always keeps both foot positions on camera.
	if pair {
		zoom = min(zoom, 277/(distance*math.Abs(dx)+39), 171/(distance*math.Abs(dy)+38))
		y = 100 + 5.3*zoom
	}
	c.CameraScale = zoom
	ax, ay, bx, by := x, y, x, y
	if pair {
		ax, ay = x-dx*distance*.5*zoom, y-dy*distance*.5*zoom
		bx, by = x+dx*distance*.5*zoom, y+dy*distance*.5*zoom
	}
	// Track a walking unit by moving the ground at the rate of its gait.
	travel := 0.
	if v.Motion == Walk {
		travel = 24 * float64(tick) / float64(v.Motion.Ticks())
	}
	var camera ebiten.GeoM
	camera.Translate(-14.5, -14.5)
	camera.Rotate(-math.Pi / 4)
	camera.Scale(20*zoom, 11*zoom)
	camera.Translate(x-dx*travel*zoom, y-dy*travel*zoom)
	r.board(dst, v, camera)
	if v.Motion == Walk {
		bx -= dx * travel * zoom
		by -= dy * travel * zoom
	}
	draw := func(unit *ArmyUnit, x, y float64) bool {
		return r.drawCompany(dst, v, unit, x, y, 1)
	}
	ok := true
	if pair && by < ay {
		ok = draw(b, bx, by)
	}
	ok = draw(a, ax, ay) && ok
	if pair && by >= ay {
		ok = draw(b, bx, by) && ok
	}
	if v.Motion == Shoot && tick >= RangedRelease && tick < RangedRelease+33 {
		if !pair {
			bx = ax + dx*distance*zoom
			by = ay + dy*distance*zoom
		}
		shot := volley{kind: a.Unit.GetMissile(), span: math.Hypot(bx-ax, by-ay)}
		n := a.VisibleFigures()
		if v.Framing == Single {
			n = 1
		}
		for i := range n {
			age := tick - RangedRelease - i%3
			if age < 0 || age >= 31 {
				continue
			}
			t := min(1, float64(age)/23)
			fan := float64(i) - .5*float64(n-1)
			px := ax + (bx-ax)*t + zoom*fan*1.43
			py := ay + (by-ay)*t + zoom*(fan*.78-7)
			burst := max(0, float64(age-22)/9)
			c.paintVolley(dst, shot, px, py, math.Atan2(by-ay, bx-ax), t, burst)
		}
	}
	return ok
}

func (r *Rehearsal) board(dst *ebiten.Image, v RehearsalView, camera ebiten.GeoM) {
	c := &r.screen
	board := boards[v.Terrain]
	if board == nil {
		board = boards["meadow"]
	}
	c.Model.Landscape = CombatLandscapeGrass
	if v.Terrain == "sea" {
		c.Model.Landscape = CombatLandscapeWater
	}
	board().drawGround(dst, camera, c.Model, c.Counter)
}

func (r *Rehearsal) drawCompany(dst *ebiten.Image, v RehearsalView, u *ArmyUnit, x, y, alpha float64) bool {
	if alpha <= 0 || u.Height <= -unitview.MergeDepth {
		return true
	}
	c := &r.screen
	var opts ebiten.DrawImageOptions
	opts.GeoM.Scale(c.CameraScale, c.CameraScale)
	opts.GeoM.Translate(x, y)
	opts.ColorScale.ScaleAlpha(float32(alpha))
	if v.Framing == Single {
		sprite := unitview.FormationImage(&c.ImageCache, u.Unit, u.Facing, c.guardPose(u))
		if sprite == nil {
			return false
		}
		unitview.DrawFormation(dst, sprite, nil, opts, unitview.FormationState{Visible: 1, Height: u.Height, Counter: c.Counter, Hidden: u.IsInvisible(), Effects: u.GetEnchantments(), Asleep: u.IsAsleep()})
	} else {
		var dying colorm.ColorM
		if u.LostUnits > 0 {
			dying.Scale(.70, .49, .47, float64(u.LostUnitsTime)/LostUnitsMax)
		}
		if !c.drawGuardFormation(dst, u, opts, dying, u.GetEnchantments()) {
			return false
		}
	}
	c.drawHDStatus(dst, u, opts)
	return true
}
