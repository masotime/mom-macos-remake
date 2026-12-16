package cityview

import (
	"fmt"
	"image"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/game/magic/unitview"
	"github.com/kazzmir/master-of-magic/lib/font"
)

// Use an unregistered unit so the preview shares the city's equipment,
// rank and global bonuses without changing the garrison or rolling any
// random on-completion effects such as Chaos Channels.
func previewRecruit(c *city.City, unit units.Unit) *units.OverworldUnit {
	var experience units.ExperienceInfo = &units.NoExperienceInfo{}
	var globals units.GlobalEnchantmentProvider = &units.NoEnchantments{}
	if p, ok := c.ReignProvider.(interface {
		MakeExperienceInfo() units.ExperienceInfo
		MakeUnitEnchantmentProvider() units.GlobalEnchantmentProvider
	}); ok {
		experience = p.MakeExperienceInfo()
		globals = p.MakeUnitEnchantmentProvider()
	}
	u := units.MakeOverworldUnitFromUnit(unit, c.X, c.Y, c.Plane, c.GetBanner(), experience, globals)
	if u.GetRace() != data.RaceFantastic {
		u.SetWeaponBonus(c.GetWeaponBonus())
		u.AddExperience(c.StartingExperience())
	}
	return u
}

// Keep the detail and its hit targets in the same group. Changing selection
// removes the old unit's tooltips and ability callbacks together.
func addBuildUnitHD(group *uilib.UIElementGroup, build *BuildScreen, unit units.Unit) {
	city := build.City
	u := previewRecruit(city, unit)
	level := u.GetExperienceLevel()
	rank := level.Name()
	cost := city.UnitProductionCost(&unit)
	price := fmt.Sprintf("Cost %d", cost)
	if cost != unit.ProductionCost {
		price += fmt.Sprintf("  (base %d)", unit.ProductionCost)
	}
	mode, movement := unitview.Movement(u.IsFlying(), u.IsSailing(), u.IsSwimmer())
	moves := fmt.Sprintf("%s %d   ·   %d figure", mode, u.GetMovementSpeed(true).ToInt(), u.GetCount())
	if u.GetCount() != 1 {
		moves += "s"
	}
	upkeep := []int{u.GetUpkeepGold(), u.GetUpkeepFood(), u.GetUpkeepMana()}
	abilities := u.GetAbilities()
	group.AddElement(&uilib.UIElement{
		Draw: func(_ *uilib.UIElement, screen *ebiten.Image) {
			drawArt(screen, recruitArt(unit), ebiten.DrawImageOptions{}, 92, 31, 46, 46)
			frame := scale.ScaleRect(image.Rect(92, 31, 138, 77))
			border(screen, frame.Inset(-4), brass, 4)
			border(screen, frame, gold, 1)
			cityHeading(screen, unit.Name, image.Rect(142, 30, 228, 45), gold, 10.5)
			cityLabel(screen, price, image.Rect(142, 45, 185, 56), cream)
			if level > 0 {
				r := scale.ScaleRect(image.Rect(185, 49, 196, 53))
				skin.DrawRank(screen, r.Min.X, r.Min.Y, scale.Scale(3), int(level), 1)
			} else {
				skin.Icon(screen, skin.Symbol(rank), 186, 46, 9, 1)
			}
			cityLabel(screen, rank, image.Rect(196, 45, 228, 56), gold)
			skin.Icon(screen, movement, 144, 56, 10, 1)
			cityLabel(screen, moves, image.Rect(155, 56, 228, 66), cream)
			cityLabel(screen, "Upkeep", image.Rect(142, 66, 170, 77), cream)
			xx := 171
			for j, n := range upkeep {
				if n > 0 {
					skin.Icon(screen, skin.Emblem([...]int{7, 9, 8}[j]), xx, 67, 9, 1)
					cityHeading(screen, strconv.Itoa(n), image.Rect(xx+9, 66, xx+18, 77), cream, 7.6)
					xx += 19
				}
			}
			if xx == 171 {
				cityLabel(screen, "None", image.Rect(171, 66, 206, 77), cream)
			}
			buildRule(screen, 92, 228, 81)
			buildRule(screen, 92, 228, 108)
			cityHeading(screen, "Abilities", image.Rect(92, 110, 228, 122), gold, 8.2)
			if len(abilities) == 0 {
				cityLabel(screen, "No special abilities", image.Rect(92, 128, 228, 147), cream)
			}
		},
	})

	ranged := "Ranged attack"
	if u.GetRangedAttackPower() > 0 {
		ranged = u.GetRangedAttackDamageType().String()
	}
	hints := [...]string{"Melee attack", ranged, "Defense", "Resistance", "Hits per figure"}
	for i, label := range hints {
		x := 90 + i*28
		name, pic, total := unitview.RecruitStat(u, i)
		if i == 4 {
			name = "Hits"
		}
		value := strconv.Itoa(total)
		hint := label + "  " + value
		explain := unitview.StatHelp(group, build.ImageCache, 0, u, i)
		group.AddElement(&uilib.UIElement{
			Rect:      image.Rect(x, 82, x+28, 107),
			LeftClick: explain, RightClick: explain,
			Tooltip: func(_ *uilib.UIElement) (string, *font.Font) {
				return hint, build.fonts.SmallFont
			},
			Draw: func(_ *uilib.UIElement, screen *ebiten.Image) {
				cityLabel(screen, name, image.Rect(x, 83, x+28, 93), gold)
				skin.Icon(screen, pic, x+3, 94, 11, 1)
				cityHeading(screen, value, image.Rect(x+14, 93, x+26, 106), cream, 10)
			},
		})
	}

	// Recruitable units have up to four abilities. Center incomplete rows,
	// and reduce row height if a mod adds more abilities.
	rows := (len(abilities) + 1) / 2
	for i, ability := range abilities {
		height := min(17, 38/rows)
		x, y := 92+i%2*68, 141-rows*height/2+i/2*height
		if i%2 == 0 && i+1 == len(abilities) {
			x = 126
		}
		label := unitview.AbilityLabel(ability)
		explain := func(_ *uilib.UIElement) {
			entries := unitview.AbilityHelp(&build.help, ability)
			if len(entries) == 0 {
				return
			}
			// Keep the actual rank in the heading and omit the small LBX icon.
			topic := entries[0]
			topic.Headline, topic.Lbx = label, ""
			if help := uilib.MakeHelpWithArt(group, build.LbxCache, build.ImageCache, 1, skin.Symbol(ability.Name()), topic, entries[1:]...); help != nil {
				group.AddElement(help)
			}
		}
		group.AddElement(&uilib.UIElement{
			Rect:      image.Rect(x, y, x+68, y+height).Inset(1),
			LeftClick: explain, RightClick: explain,
			Draw: func(element *uilib.UIElement, screen *ebiten.Image) {
				area := scale.ScaleRect(element.Rect)
				ink := cream
				if build.UI.GetHighestLayerValue() == 0 && image.Pt(inputmanager.MousePosition()).In(area) {
					border(screen, area, brass, 2)
					ink = gold
				}
				r := element.Rect
				side := min(14, r.Dy()-1)
				skin.Icon(screen, skin.Symbol(ability.Name()), r.Min.X+1, r.Min.Y+(r.Dy()-side)/2, side, 1)
				r.Min.X += side + 2
				cityHeading(screen, label, r, ink, min(7.5, float64(height-2)))
			},
		})
	}
}
