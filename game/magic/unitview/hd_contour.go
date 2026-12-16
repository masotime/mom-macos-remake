package unitview

import (
	_ "embed"
	"math"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
)

// In Combat.c Set_Combat_Enchantment_Outline the realm comes from a
// priority list, independent of cast order. Invisibility suppresses it.
// Keep a separate channel for curses so neither can obscure the other.
var realmPriority = func() map[data.UnitEnchantment]int {
	highFirst := []data.UnitEnchantment{
		data.UnitEnchantmentRegeneration, data.UnitEnchantmentResistMagic,
		data.UnitEnchantmentRighteousness, data.UnitEnchantmentPlanarTravel,
		data.UnitEnchantmentHaste, data.UnitEnchantmentBlackChannels,
		data.UnitEnchantmentLionHeart, data.UnitEnchantmentIronSkin,
		data.UnitEnchantmentMagicImmunity, data.UnitEnchantmentWindWalking,
		data.UnitEnchantmentElementalArmor, data.UnitEnchantmentTrueSight,
		data.UnitEnchantmentInvulnerability, data.UnitEnchantmentPathFinding,
		data.UnitEnchantmentFlight, data.UnitEnchantmentEldritchWeapon,
		data.UnitEnchantmentWraithForm, data.UnitEnchantmentGiantStrength,
		data.UnitEnchantmentImmolation, data.UnitEnchantmentGuardianWind,
		data.UnitEnchantmentSpellLock, data.UnitEnchantmentHeroism,
		data.UnitEnchantmentBerserk, data.UnitEnchantmentHolyArmor,
		data.UnitEnchantmentWaterWalking, data.UnitEnchantmentEndurance,
		data.UnitEnchantmentCloakOfFear, data.UnitEnchantmentStoneSkin,
		data.UnitEnchantmentFlameBlade, data.UnitEnchantmentBless,
		data.UnitEnchantmentHolyWeapon, data.UnitEnchantmentResistElements,
		// Permanent mutations have no entry in the classic priority
		// table. Show Chaos only when no regular enchantment is visible.
		data.UnitEnchantmentChaosChannelsDemonWings, data.UnitEnchantmentChaosChannelsDemonSkin,
		data.UnitEnchantmentChaosChannelsFireBreath,
	}
	priority := make(map[data.UnitEnchantment]int, len(highFirst))
	for i, e := range highFirst {
		priority[e] = len(highFirst) - i
	}
	return priority
}()

func outlineEffects(effects []data.UnitEnchantment, hidden bool) (boon data.UnitEnchantment, harm bool) {
	if hidden {
		return
	}
	for _, e := range effects {
		if e.IsCurse() {
			harm = true
		} else if realmPriority[e] > realmPriority[boon] {
			boon = e
		}
	}
	return
}

//go:embed hd_contour.kage
var contourSource []byte

var contourShader = sync.OnceValue(func() *ebiten.Shader {
	s, err := ebiten.NewShader(contourSource)
	if err != nil {
		panic(err)
	}
	return s
})

var outlineColors = map[data.MagicType][3]float32{
	data.LifeMagic: {1, .88, .48}, data.DeathMagic: {.72, .34, 1},
	data.NatureMagic: {.32, 1, .42}, data.SorceryMagic: {.23, .70, 1},
	data.ChaosMagic: {1, .47, .08},
}

func drawContour(dst, frame *ebiten.Image, opt ebiten.DrawImageOptions, boon data.UnitEnchantment, harm bool, tick uint64) {
	var op ebiten.DrawRectShaderOptions
	op.GeoM, op.Images[0] = opt.GeoM, frame
	t := float64(tick) / 60
	c := outlineColors[boon.Magic()]
	pulse := .5 + .5*math.Sin(3.95*t)
	threat := 0.
	if harm {
		threat = .5 + .5*math.Sin(6.4*t) + .001
	}
	op.Uniforms = map[string]any{
		"Realm": c[:], "Glow": float32(pulse), "Curse": float32(threat), "Opacity": opt.ColorScale.A(),
	}
	dst.DrawRectShader(frame.Bounds().Dx(), frame.Bounds().Dy(), contourShader(), &op)
}
