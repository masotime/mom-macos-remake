package unitview

import (
	"fmt"
	"image"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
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

type company interface {
	GetRawUnit() units.Unit
	GetMaxHealth() int
	GetDamage() int
	VisibleFigures() int
}

func survivors(u company) string {
	raw := u.GetRawUnit()
	// A hydra has one visible body, but loses attacks as heads die.
	if raw.Equals(units.Hydra) {
		total := max(1, u.GetMaxHealth())
		health := min(total, max(0, total-u.GetDamage()))
		return fmt.Sprintf("%d/%d heads", (health*raw.Count+total-1)/total, raw.Count)
	}
	return fmt.Sprintf("%d/%d alive", max(0, u.VisibleFigures()), raw.GetVisibleCount())
}

// Header also serves tactical inspection, which uses combat movement and
// has no upkeep row. Keep the two movement rules distinct.
func DrawHDHeader(dst *ebiten.Image, x, y int, name, title string, moves float64, flying, sailing, swimming bool, unit company, upkeep []int, a float32) {
	right := x + 155
	if title != "" {
		name += "  ·  " + title
	}
	damage, maximum := unit.GetDamage(), unit.GetMaxHealth()
	skin.Text(dst, name, image.Rect(x, y, right-46, y+15), 12, skin.Gold, a)
	badge := image.Rect(right-43, y+1, right, y+14)
	skin.Inset(dst, badge, false, a)
	skin.Center(dst, survivors(unit), badge.Inset(1), 8, skin.HealthColor(maximum-damage, maximum), a)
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
		left += 25
	}
	if left == x+33 {
		skin.Text(dst, "None", image.Rect(left, y+26, right, y+37), 7.5, skin.Quiet, a)
	}
	if equipment, ok := unit.(interface{ GetWeaponBonus() data.WeaponBonus }); ok {
		if w := equipment.GetWeaponBonus(); w != data.WeaponNone {
			skin.Center(dst, units.WeaponName(w), image.Rect(right-44, y+26, right, y+37), 7.7, armaments()[w].ink, a)
		}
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
	if w := u.GetWeaponBonus(); w != data.WeaponNone {
		metal := armaments()[w]
		switch row {
		case 0:
			s.image = metal.blade
		case 1:
			switch u.GetRangedAttackDamageType() {
			case units.DamageRangedPhysical:
				s.image = metal.bow
			case units.DamageRangedBoulder:
				s.image = metal.rock
			}
		case 2:
			s.image = metal.armor
		}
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
		badge := image.Rect(right-19, y, right, r.Max.Y-1)
		skin.Inset(dst, badge, false, a)
		skin.Center(dst, fmt.Sprintf("%+d", delta), badge, 7, c, a)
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

// StatHelp is shared by the city preview and the full inspection card.
func StatHelp(group *ui.UIElementGroup, layer ui.UILayer, u UnitStats, row int) ui.UIClickElementFunc {
	return func(*ui.UIElement) {
		s := readStat(u, row)
		details := [...]string{
			"Each surviving figure rolls this many dice when striking in melee. Each successful roll scores a hit before the target rolls defense.",
			"Each surviving figure rolls this many attack dice per shot. An adjacent shot still spends ammunition. If melee is possible, the unit switches to it against matching immunity or when shot strength is at most half melee strength.",
			"A defending figure rolls defense dice to block incoming hits. Each successful roll blocks one hit. Special attacks can change or bypass this defense.",
			"Higher resistance gives each figure a better chance of resisting harmful magic and special attacks. Some effects impose a penalty to the roll.",
			"This is the health of one unwounded figure. The HP at the top of the card shows the health of the whole unit.",
		}
		text := details[row]
		if row == 1 && s.total == 0 {
			text = "This unit has no regular ranged attack."
		}
		group.AddElement(statPanel(group, layer+1, u, row, s, text))
	}
}
