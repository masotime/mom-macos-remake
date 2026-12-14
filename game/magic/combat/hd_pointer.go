package combat

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
)

// Show only the result of the same predicate that accepts the click.
// A modal, animation or AI turn must not inherit a previous movement cue.
func (combat *CombatScreen) drawHDPointer(dst *ebiten.Image) {
	if combat.MouseState == CombatClickHud || combat.ShowInfoLevel != 0 || combat.UI.GetHighestLayerValue() > 0 {
		return
	}
	m := combat.Model
	selecting := combat.DoSelectUnit || combat.DoSelectTile
	if !selecting && !combat.directingVortex {
		u := m.SelectedUnit
		if u == nil || m.IsAIControlled(u) || u.Moving || u.Attacking || combat.ButtonsDisabled || len(m.Projectiles) > 0 || m.RemoteProjectiles > 0 {
			return
		}
		combat.groundHint(dst)
	}
	var icon *ebiten.Image
	tint := skin.Positive
	switch combat.MouseState {
	case CombatMoveOk:
		icon = skin.Emblem(10)
	case CombatMeleeAttackOk, CombatRangeAttackOk:
		if target := m.GetUnit(combat.MouseTileX, combat.MouseTileY); target != nil && !combat.IsUnitVisible(target) {
			return
		}
		icon, tint = skin.Badge(skin.Blade), skin.Gold
		if combat.MouseState == CombatRangeAttackOk {
			icon = skin.Badge(skin.Bow)
		}
	case CombatCast:
		icon, tint = skin.Charm(combat.targetSpell, skin.Emblem(4)), skin.Gold
	case CombatNotOk:
		icon, tint = skin.Symbol("Cancel"), skin.Negative
	default:
		return
	}
	skin.Pointer(dst, icon, image.Pt(inputmanager.MousePosition()), image.Rect(0, 0, 320, 166), 9, tint)
}
