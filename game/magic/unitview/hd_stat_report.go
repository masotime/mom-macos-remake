package unitview

import (
	"fmt"
	"image"
	"image/color"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

type statLine struct {
	source           string
	points, accuracy int
}

type statReport struct {
	rows   []statLine
	hasAim bool
	aim    int
}

func statSources(u UnitStats, row int, s hdStat) statReport {
	var power, aim units.StatTrace
	if source, ok := u.(interface {
		StatValue(units.Stat, *units.StatTrace) int
	}); ok {
		source.StatValue(units.Stat(row), &power)
	}
	report := statReport{}
	if row < 2 && (s.total > 0 || s.base > 0) {
		attack := artifact.Melee
		if row == 1 {
			switch u.GetRangedAttackDamageType() {
			case units.DamageRangedPhysical:
				attack = artifact.Missile
			case units.DamageRangedMagical:
				attack = artifact.MagicShot
			default:
				attack = artifact.OtherRanged
			}
		}
		switch a := u.(type) {
		case interface {
			Accuracy(artifact.Attack, *units.StatTrace) int
		}:
			report.aim = a.Accuracy(attack, &aim)
			report.hasAim = true
		case units.StackUnit:
			report.aim = units.AttackAccuracy(a, attack, &aim)
			report.hasAim = true
		}
	}
	trained := s.base
	base := statLine{source: "Base", points: trained}
	if report.hasAim {
		base.accuracy = 30
	}
	rank := "Rank"
	var training units.StatTrace
	if unit, ok := u.(interface {
		GetRawUnit() units.Unit
		GetExperienceData() units.ExperienceData
	}); ok {
		raw := unit.GetRawUnit()
		base.points = [...]int{raw.GetMeleeAttackPower(), raw.GetRangedAttackPower(), raw.GetDefense(), raw.GetResistance(), raw.GetHitPoints()}[row]
		if level := unit.GetExperienceData(); level != nil {
			rank = level.Name()
		}
		// The trained resistance value includes Lucky even on a recruit.
		if lucky, ok := u.(interface{ HasAbility(data.AbilityType) bool }); ok && row == 3 && lucky.HasAbility(data.AbilityLucky) && trained > base.points {
			training.Add("Lucky", 1)
			trained--
		}
		training.Add("Rank", trained-base.points)
	}
	report.rows = []statLine{base}
	for i, trace := range []units.StatTrace{training, power, aim} {
		for _, item := range trace {
			if item.Amount == 0 {
				continue
			}
			label := item.Source
			if label == "Rank" {
				label = rank
			}
			at := 1
			for at < len(report.rows) && report.rows[at].source != label {
				at++
			}
			if at == len(report.rows) {
				report.rows = append(report.rows, statLine{source: label})
			}
			if i == 2 {
				report.rows[at].accuracy += item.Amount
			} else {
				report.rows[at].points += item.Amount
			}
		}
	}
	return report
}

// Target-dependent bonuses are applied when a unit is attacked. Explain
// them below the ordinary total so they never inflate the base stat.
func situationalProtection(u UnitStats, row int) []string {
	target, ok := u.(interface {
		HasEnchantment(data.UnitEnchantment) bool
	})
	if !ok || (row != int(units.Armor) && row != int(units.Resist)) {
		return nil
	}
	has := target.HasEnchantment
	var text []string
	if has(data.UnitEnchantmentBless) {
		text = append(text, "Bless adds 3 against Chaos and Death.")
	}
	if row == int(units.Resist) && has(data.UnitEnchantmentResistMagic) {
		text = append(text, "Resist Magic adds 5 against magic.")
	}
	if row == int(units.Armor) && has(data.UnitEnchantmentBerserk) {
		return nil
	}
	if has(data.UnitEnchantmentElementalArmor) {
		text = append(text, "Elemental Armor adds 10 against Nature and Chaos magic.")
	} else if has(data.UnitEnchantmentResistElements) {
		text = append(text, "Resist Elements adds 3 against Nature and Chaos magic.")
	}
	return text
}

func statPanel(group *ui.UIElementGroup, layer ui.UILayer, u UnitStats, row int, s hdStat, detail string) *ui.UIElement {
	r := statSources(u, row, s)
	title := s.name
	if row <= 2 && !(row == 1 && u.GetRangedAttackDamageType() == units.DamageRangedMagical) {
		if w := u.GetWeaponBonus(); w != data.WeaponNone {
			title += "   ·   " + units.WeaponName(w)
		}
	}
	text := skin.Lines(detail, 218, 7.3)
	if r.hasAim {
		text = append(text, "To hit is per die, before range, counterattack and target modifiers.")
	}
	for _, extra := range situationalProtection(u, row) {
		text = append(text, skin.Lines(extra, 218, 7.3)...)
	}
	pageSize := max(1, min(7, (112-8*len(text))/11))
	pages := (len(r.rows) + pageSize - 1) / pageSize
	page := 0
	n := min(pageSize, len(r.rows))
	top := 100 - (80+n*11+8*len(text))/2
	bottom := 200 - top
	prev := image.Rect(52, bottom-23, 91, bottom-10)
	next := image.Rect(133, bottom-23, 172, bottom-10)
	fade := group.MakeFadeIn(5)
	closing := false
	close := func(e *ui.UIElement) {
		if closing {
			return
		}
		closing = true
		fade = group.MakeFadeOut(5)
		group.AddDelay(5, func() { group.RemoveElement(e) })
	}
	cursor := image.Pt(-1, -1)
	return &ui.UIElement{
		Layer: layer, Rect: image.Rect(0, 0, 320, 200),
		Escape: close, RightClick: close,
		Inside: func(_ *ui.UIElement, x, y int) { cursor = image.Pt(x, y) },
		Scroll: func(_ *ui.UIElement, _, dy float64) {
			if dy > 0 {
				page = max(0, page-1)
			} else if dy < 0 {
				page = min(pages-1, page+1)
			}
		},
		LeftClick: func(e *ui.UIElement) {
			switch {
			case pages > 1 && cursor.In(prev):
				page = max(0, page-1)
			case pages > 1 && cursor.In(next):
				page = min(pages-1, page+1)
			default:
				close(e)
			}
		},
		Draw: func(_ *ui.UIElement, dst *ebiten.Image) {
			a := fade()
			skin.Fill(dst, image.Rect(-23, -3, 343, 203), skin.Field, .54*a)
			ui.DrawHDPanel(dst, image.Rect(36, top, 284, bottom), a)
			skin.Icon(dst, s.image, 51, top+6, 18, a)
			skin.Text(dst, title, image.Rect(75, top+5, 269, top+24), 12, skin.Gold, a)
			cell := func(label string, y, col int, c color.NRGBA) {
				x := 169 + col*50
				if !r.hasAim {
					x = 219
				}
				skin.Center(dst, label, image.Rect(x, y, x+49, y+11), 8, c, a)
			}
			y := top + 25
			skin.Text(dst, "Source", image.Rect(53, y, 167, y+11), 8, skin.Gold, a)
			cell(s.name, y, 0, skin.Gold)
			if r.hasAim {
				cell("To hit", y, 1, skin.Gold)
			}
			y += 12
			skin.Line(dst, 50, y, 220, a)
			y += 2
			origin := page * pageSize
			for i, line := range r.rows[origin:min(origin+pageSize, len(r.rows))] {
				if i%2 == 0 {
					skin.Fill(dst, image.Rect(50, y, 270, y+11), skin.Field, .66*a)
				}
				end := 166
				if !r.hasAim {
					end = 216
				}
				skin.Text(dst, line.source, image.Rect(54, y, end, y+11), 8, skin.Cream, a)
				signed := func(value, index int, unit string) {
					c := skin.Cream
					label := strconv.Itoa(value) + unit
					if i+origin > 0 {
						label = fmt.Sprintf("%+d%s", value, unit)
						if value == 0 {
							label = "–"
							c = skin.Quiet
						} else if value > 0 {
							c = skin.Positive
						} else {
							c = skin.Negative
						}
					}
					cell(label, y, index, c)
				}
				signed(line.points, 0, "")
				if r.hasAim {
					signed(line.accuracy, 1, "%")
				}
				y += 11
			}
			y = top + 40 + 11*n
			skin.Line(dst, 50, y, 220, a)
			y++
			skin.Text(dst, "Total", image.Rect(54, y, 161, y+11), 8.5, skin.Gold, a)
			cell(strconv.Itoa(s.total), y, 0, skin.Gold)
			if r.hasAim {
				cell(strconv.Itoa(r.aim)+"%", y, 1, skin.Gold)
			}
			y += 13
			for _, line := range text {
				skin.Text(dst, line, image.Rect(51, y, 269, y+8), 7.3, skin.Cream, a)
				y += 8
			}
			if pages > 1 {
				ui.DrawHDButton(dst, prev, "Prev", false, a)
				skin.Center(dst, fmt.Sprintf("%d / %d", page+1, pages), image.Rect(92, prev.Min.Y, 132, prev.Max.Y), 7.5, skin.Cream, a)
				ui.DrawHDButton(dst, next, "Next", false, a)
			}
			ui.DrawHDButton(dst, image.Rect(217, bottom-23, 269, bottom-10), "Close", false, a)
		}}
}
