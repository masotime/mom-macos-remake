package combat

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/colorm"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/game/magic/unitview"
)

// Classic's Battle_Unit_Set_Animation_Flags keeps three types of motion
// running between orders. Only native flyers have wing poses. Casting
// Flight on ordinary infantry mustn't make them march on the spot.
func (u *ArmyUnit) continuousPoseTicks() uint64 {
	if u.Unit == nil || u.IsAsleep() || u.IsWebbed() {
		return 0
	}
	raw := u.Unit.GetRawUnit()
	switch {
	case raw.Equals(units.GreatWyrm):
		return 10 // a full coil and release each second
	case raw.Equals(units.FireElemental), raw.Flying && u.IsFlying():
		return 5
	}
	return 0
}

// Animation timing is relative to each movement or exchange. The middle of
// the forward pose coincides with the combat model applying damage at tick 21.
func (combat *CombatScreen) guardPose(u *ArmyUnit) int {
	switch {
	case u == combat.shooter && combat.Counter-combat.releaseAt < 19:
		return [...]int{7, 8, 9, 10}[(combat.Counter-combat.releaseAt)/5]
	case u.Attacking:
		elapsed := combat.Counter - combat.meleeStart
		if elapsed >= 6 && elapsed < 34 {
			return [...]int{7, 8, 9, 10}[(elapsed-6)/7]
		}
	case u.Defending:
		if combat.Counter-combat.meleeStart < 36 {
			return 11
		}
	}
	// Keep the same phase across a move and between attacks, including
	// while another unit has the turn. The Studio uses this clock too.
	if ticks := u.continuousPoseTicks(); ticks > 0 {
		return 1 + int(combat.Counter/ticks%6)
	}
	if u.Moving {
		return 1 + int((combat.Counter-combat.moveStart)/4%6)
	}
	if u.Unit != nil && !u.IsAsleep() && !u.IsWebbed() {
		switch unitview.FormationCycle(u.Unit) {
		case "hover":
			return 1 + int(combat.Counter/5%6)
		case "sea":
			return 1 + int(combat.Counter/8%6)
		}
	}
	return 0
}

func (combat *CombatScreen) drawGuardFormation(screen *ebiten.Image, unit *ArmyUnit, options ebiten.DrawImageOptions, dying colorm.ColorM, effects []data.UnitEnchantment) bool {
	if unit.Height <= -unitview.MergeDepth {
		return true
	}
	pose := combat.guardPose(unit)
	sprite := unitview.FormationImage(&combat.ImageCache, unit.Unit, unit.Facing, pose)
	if sprite == nil {
		return false
	}

	// The legacy selection pulse doubles two RGB channels. The new artwork
	// has bright metal already, so leave headroom for specular highlights.
	soften := func(v float32) float32 {
		if v > 1 {
			return 1 + (v-1)*.28
		}
		return v
	}
	options.ColorScale.SetR(soften(options.ColorScale.R()))
	options.ColorScale.SetG(soften(options.ColorScale.G()))
	// Scale the whole company around the tile origin. Casualties change
	// placement but must never change the relative height of survivors.
	if unit.GetVisibleCount() > 1 {
		var footprint ebiten.GeoM
		size := .63
		if unit.GetVisibleCount() <= 3 {
			size = .80
		}
		footprint.Scale(size, size)
		footprint.Concat(options.GeoM)
		options.GeoM = footprint
	}
	// Offset the two wing beats, keeping the actual strike synchronized.
	var second *ebiten.Image
	if unit.GetVisibleCount() == 2 && unitview.FormationCycle(unit.Unit) == "air" && pose >= 1 && pose <= 6 {
		second = unitview.FormationImage(&combat.ImageCache, unit.Unit, unit.Facing, 1+pose%6)
	}
	unitview.DrawFormation(screen, sprite, second, options, unitview.FormationState{
		Visible: unit.VisibleFigures(), Lost: unit.LostUnits, Dying: dying,
		Height: unit.Height, Hidden: unit.IsInvisible(), Asleep: unit.IsAsleep(),
		Effects: effects, Counter: combat.Counter,
	})
	return true
}

// Never swap in a low-resolution formation if a mod ships damaged sheets.
func (combat *CombatScreen) drawReservePortrait(screen *ebiten.Image, u *ArmyUnit, opt ebiten.DrawImageOptions) {
	pic := skin.UnitPortrait(u.Unit)
	if pic == nil {
		return
	}
	geom := opt.GeoM
	opt.GeoM.Reset()
	opt.GeoM.Scale(15/float64(pic.Bounds().Dx()), 15/float64(pic.Bounds().Dy()))
	opt.GeoM.Translate(-7.5, -13)
	opt.GeoM.Concat(geom)
	opt.GeoM = scale.ScaleGeom(opt.GeoM)
	if u.IsInvisible() {
		opt.ColorScale.ScaleAlpha(.45)
	}
	opt.Filter = ebiten.FilterLinear
	screen.DrawImage(pic, &opt)
}
