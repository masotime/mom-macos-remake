package unitview

import (
	"fmt"
	"image"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// Health is shared across the company. The model's integer average per
// figure can be zero even while several figures are still on the field.
func companyHealth(maximum, damage int) string {
	return fmt.Sprintf("%d/%d", max(0, maximum-damage), maximum)
}

// Movement distinguishes ships from swimmers, even though both can cross water.
func Movement(flying, sailing, swimming bool) (string, *ebiten.Image) {
	switch {
	case flying:
		return "Flight", skin.Badge(skin.Wings)
	case sailing:
		return "Sail", skin.Symbol("Sailing")
	case swimming:
		return "Swim", skin.Symbol("Swimming")
	}
	return "Moves", skin.Emblem(10)
}

// Header also serves tactical inspection, which uses combat movement and
// has no upkeep row. Keep the two movement rules distinct.
func DrawHDHeader(dst *ebiten.Image, x, y int, name, title string, moves float64, flying, sailing, swimming bool, damage, maximum int, upkeep []int, a float32) {
	right := x + 155
	if title != "" {
		name += "  ·  " + title
	}
	skin.Text(dst, name, image.Rect(x, y, right, y+15), 12, skin.Gold, a)
	label, pic := Movement(flying, sailing, swimming)
	skin.Text(dst, label, image.Rect(x, y+15, x+32, y+26), 8, skin.Cream, a)
	skin.Icon(dst, pic, x+33, y+15, 10, a)
	skin.Text(dst, strconv.FormatFloat(moves, 'f', -1, 64), image.Rect(x+45, y+15, x+75, y+26), 8, skin.Cream, a)
	c := skin.Cream
	if damage > 0 {
		c = skin.Negative
	}
	skin.Icon(dst, skin.Badge(skin.Heart), x+79, y+16, 9, a)
	skin.Text(dst, fmt.Sprintf("HP %s   Damage %d", companyHealth(maximum, damage), damage), image.Rect(x+90, y+15, right, y+26), 7.5, c, a)
	if upkeep == nil {
		return
	}
	skin.Text(dst, "Upkeep", image.Rect(x, y+26, x+32, y+37), 8, skin.Cream, a)
	left := x + 33
	for i, cost := range upkeep {
		if cost <= 0 {
			continue
		}
		skin.Icon(dst, skin.Emblem([]int{7, 9, 8}[i]), left, y+26, 10, a)
		skin.Text(dst, strconv.Itoa(cost), image.Rect(left+12, y+26, left+34, y+37), 8, skin.Cream, a)
		left += 32
	}
	if left == x+33 {
		skin.Text(dst, "None", image.Rect(left, y+26, right, y+37), 7.5, skin.Quiet, a)
	}
}

func unitUpkeep(u UnitView) []int {
	mana := u.GetUpkeepMana()
	for _, enchantment := range u.GetUpkeepEnchantments() {
		mana += enchantment.UpkeepMana()
	}
	return []int{u.GetUpkeepGold(), u.GetUpkeepFood(), mana}
}

type hdStat struct {
	name                 string
	image                *ebiten.Image
	base, total, current int
}

func readStat(u UnitStats, row int) hdStat {
	var s hdStat
	switch row {
	case 0:
		s = hdStat{"Melee", skin.Badge(skin.Blade), u.GetBaseMeleeAttackPower(), u.GetMeleeAttackPower(), 0}
		switch u.GetWeaponBonus() {
		case data.WeaponMagic:
			s.image = skin.Symbol("Magic Weapon")
		case data.WeaponMythril:
			s.image = skin.Symbol("Mithril Weapon")
		case data.WeaponAdamantium:
			s.image = skin.Symbol("Adamantium Weapon")
		}
	case 1:
		s = hdStat{"Ranged", skin.Badge(skin.Bow), u.GetBaseRangedAttackPower(), u.GetRangedAttackPower(), 0}
		switch u.GetRangedAttackDamageType() {
		case units.DamageRangedMagical:
			s.image = skin.Symbol("Magical Attack")
			s.name = "Magic"
		case units.DamageRangedBoulder:
			s.name = "Boulder"
			s.image = skin.Symbol("Rock")
		}
	case 2:
		s = hdStat{"Armor", skin.Badge(skin.Armor), u.GetBaseDefense(), u.GetDefense(), 0}
	case 3:
		s = hdStat{"Resist", skin.Badge(skin.Ward), u.GetBaseResistance(), u.GetResistance(), 0}
	case 4:
		s = hdStat{"Hits / fig.", skin.Badge(skin.Heart), u.GetBaseHitPoints(), u.GetFullHitPoints(), 0}
	}
	s.current = s.total
	return s
}

// RecruitStat keeps the equipment and attack icons consistent with inspection.
func RecruitStat(u UnitStats, row int) (string, *ebiten.Image, int) {
	stat := readStat(u, row)
	return stat.name, stat.image, stat.total
}

func (s hdStat) value() string {
	if s.current != s.total {
		return fmt.Sprintf("%d/%d", s.current, s.total)
	}
	return strconv.Itoa(s.total)
}
func drawHDStat(dst *ebiten.Image, r image.Rectangle, s hdStat, a float32) {
	x, y := r.Min.X, r.Min.Y
	color := skin.Cream
	if s.total == 0 {
		color = skin.Quiet
	}
	skin.Text(dst, s.name, image.Rect(x, y, x+35, r.Max.Y), 8.8, color, a)
	skin.Center(dst, s.value(), image.Rect(x+36, y, x+56, r.Max.Y), 8.5, skin.Gold, a)
	// Exact counts stay visible even with long rows, fatigue or large buffs.
	// Preserve the five-icon grouping and show base changes as signed values.
	delta := s.total - s.base
	right := r.Max.X - 2
	if delta != 0 {
		c := skin.Positive
		if delta < 0 {
			c = skin.Negative
		}
		skin.Center(dst, fmt.Sprintf("%+d", delta), image.Rect(right-19, y, right, r.Max.Y), 7, c, a)
		right -= 20
	}
	x += 59
	n := min(s.total, 15)
	width := right - x
	if n <= 0 || width < 1 {
		return
	}
	stride := min(r.Dy(), (width-2*((n-1)/5))/n)
	size := min(9, stride)
	for i := range n {
		alpha := a
		if i >= s.current {
			alpha *= .25
		}
		xx := x + i*stride + (i/5)*2
		skin.Icon(dst, s.image, xx, y+(r.Dy()-size)/2, size, alpha)
	}
}

func drawHDAbility(dst *ebiten.Image, r image.Rectangle, name string, pic *ebiten.Image, a float32) {
	x, y := r.Min.X, r.Min.Y
	skin.Icon(dst, pic, x+1, y+1, 14, a)
	skin.Text(dst, name, image.Rect(x+19, y, r.Max.X, y+16), 8.5, skin.Cream, a)
}
