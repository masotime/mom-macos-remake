package magicview

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	playerlib "github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
)

func lockBox(cx int) image.Rectangle { return image.Rect(cx-18, 81, cx+18, 99) }
func rateBox(cx int) image.Rectangle { return image.Rect(cx-12, 102, cx+12, 155) }
func amountAt(offset, span int) float64 {
	return float64(max(0, min(span-1, offset))) / float64(max(1, span-1))
}
func staffAmount(y, height int) float64 { return 1 - amountAt(y, height) }

// Percentages are always visible on the gauges. A hint should explain
// whether a bar can move, including when its two peers fix its value.
func staffHint(locked, otherLocked, lastLocked, dragging bool) string {
	switch {
	case locked:
		return "Unlock this share first"
	case otherLocked && lastLocked:
		return "Unlock another share first"
	case dragging:
		return ""
	default:
		return "Click or drag to adjust"
	}
}

// Round the display as a group. Independent rounding made real positions
// on the 53-pixel staffs read as 99% or 101%. Do not change the allocation.
func shares(d playerlib.PowerDistribution) [3]int {
	total := d.Mana + d.Research + d.Skill
	var whole [3]int
	if total <= 0 {
		return whole
	}
	var rem [3]float64
	left := 100
	for i, v := range [...]float64{d.Mana, d.Research, d.Skill} {
		exact := v * 100 / total
		whole[i] = int(exact)
		left -= whole[i]
		rem[i] = exact - float64(whole[i])
	}
	for range left {
		best := 0
		for i := range rem {
			if rem[i] > rem[best] {
				best = i
			}
		}
		whole[best]++
		rem[best] = -1
	}
	return whole
}

// Hostility includes neutral raiders. The mirror row only represents rival
// wizards. Keep known fallen wizards in the row even after GetEnemies drops them.
func rivalCount(known, enemies []*playerlib.Player) int {
	n := len(known)
	for _, enemy := range enemies {
		if !enemy.IsNeutral() && !slices.Contains(known, enemy) {
			n++
		}
	}
	return min(4, n)
}

func researchRate(p *playerlib.Player, power int) string {
	if !p.ResearchingSpell.Valid() {
		return "No spell"
	}
	return fmt.Sprintf("%d RP", p.ComputeEffectiveResearchPerTurn(p.SpellResearchPerTurn(power), p.ResearchingSpell))
}

// Original controls use two targets per staff. The lock and the bar both
// get a full-width pointer target. Do not change the share of a locked staff.
func (m *MagicScreen) drawHD(dst *ebiten.Image, p *playerlib.Player, known []*playerlib.Player) {
	uilib.DrawHDPanel(dst, image.Rect(0, 0, 320, 200), 1)
	skin.Line(dst, 10, 60, 300, .8)
	d := p.PowerDistribution
	percent := shares(d)
	research := researchRate(p, m.Power)
	mana := p.ManaFromPower(m.Power)
	skill := p.CastingSkillPerTurn(m.Power)
	for i, v := range []struct {
		caption string
		value   float64
		locked  bool
		icon    *ebiten.Image
		color   color.NRGBA
		rate    string
	}{
		{"Mana", d.Mana, m.ManaLocked, skin.Emblem(8), color.NRGBA{42, 161, 200, 255}, fmt.Sprintf("%d MP", mana)},
		{"Research", d.Research, m.ResearchLocked, skin.Emblem(1), color.NRGBA{50, 172, 124, 255}, research},
		{"Skill", d.Skill, m.SkillLocked, skin.Badge(skin.Staff), color.NRGBA{188, 79, 76, 255}, fmt.Sprintf("%d SP", skill)},
	} {
		cx := 35 + i*47
		skin.Inset(dst, image.Rect(cx-22, 64, cx+22, 171), false, 1)
		skin.Center(dst, v.caption, image.Rect(cx-21, 65, cx+21, 80), 8.4, skin.Gold, 1)
		lock := lockBox(cx)
		skin.Inset(dst, lock, v.locked, 1)
		skin.Icon(dst, v.icon, cx-16, 84, 12, 1)
		label := "Lock"
		if v.locked {
			label = "Unlock"
		}
		skin.Center(dst, label, image.Rect(cx-3, 81, cx+16, 99), 5.8, skin.Cream, 1)
		bar := rateBox(cx)
		skin.Fill(dst, bar, color.NRGBA{12, 48, 54, 255}, 1)
		filled := bar
		filled.Min.Y = bar.Max.Y - int(math.Round(float64(bar.Dy())*v.value))
		skin.Fill(dst, filled, v.color, 1)
		skin.Outline(dst, bar, skin.Brass, 1)
		for j := range 5 {
			y := bar.Min.Y + j*(bar.Dy()-1)/4
			skin.Line(dst, bar.Min.X-4, y, 3, .8)
			skin.Line(dst, bar.Max.X+1, y, 3, .8)
		}
		skin.Center(dst, fmt.Sprintf("%d%%", percent[i]), bar, 7.1, skin.Cream, 1)
		skin.Center(dst, v.rate, image.Rect(cx-20, 155, cx+20, 170), 8, skin.Cream, 1)
	}
	skin.Inset(dst, image.Rect(163, 64, 310, 171), false, 1)
	skin.Center(dst, "Overland enchantments", image.Rect(165, 65, 308, 79), 8.4, skin.Gold, 1)
	skin.Line(dst, 170, 79, 133, .7)
	n := p.GlobalEnchantments.Size()
	for _, e := range known {
		n += e.GlobalEnchantments.Size()
	}
	if n == 0 {
		skin.Icon(dst, skin.Emblem(4), 218, 96, 37, .85)
		skin.Center(dst, "No active enchantments", image.Rect(169, 136, 305, 147), 7.3, skin.Quiet, 1)
	}
	casting, researching, summon := "None", "None", "None"
	if p.CastingSpell.Valid() {
		casting = p.CastingSpell.DisplayName()
	}
	if p.ResearchingSpell.Valid() {
		researching = p.ResearchingSpell.DisplayName()
	} else if len(p.ResearchCandidateSpells.Spells) == 0 && p.KnownSpells.FindByName("Spell of Mastery").Valid() {
		researching = "Complete"
		if d.Research > 0 {
			researching = "Complete · Reassign power"
		}
	}
	if c := p.FindSummoningCity(); c != nil {
		summon = c.Name
	}
	for i, row := range [][4]string{
		{"Casting skill", fmt.Sprintf("%d (%d)", p.ComputeOverworldCastingSkill(), p.ComputeCastingSkill()), "Casting", casting},
		{"Mana reserve", strconv.Itoa(p.Mana), "Research", researching},
		{"Power base", strconv.Itoa(m.Power), "Summon to", summon},
	} {
		top := 173 + i*7
		for j, x := range []int{13, 65, 108, 151} {
			col := skin.Cream
			if j%2 == 0 {
				col = skin.Gold
			}
			skin.Text(dst, row[j], image.Rect(x, top, []int{63, 103, 149, 230}[j], top+7), 6.2, col, 1)
		}
	}
	skin.Center(dst, fmt.Sprintf("Skill left  %d", p.RemainingCastingSkill), image.Rect(233, 171, 310, 178), 6.2, skin.Cream, 1)
	uilib.DrawHDButton(dst, alchemyButton, "Alchemy", false, 1)
	uilib.DrawHDButton(dst, returnButton, "OK", false, 1)
}

var alchemyButton = image.Rect(233, 178, 279, 193)
var returnButton = image.Rect(282, 178, 310, 193)

// Keep relations in the same order each time the book is opened. The
// player's own treaty comes first, then the other portraits from the left.
// Never reveal a treaty with a wizard the player has not met.
type pact struct {
	other *playerlib.Player
	kind  data.TreatyType
}

func rivalPacts(self, enemy *playerlib.Player, known []*playerlib.Player) []pact {
	if enemy.Defeated {
		return nil
	}
	var out []pact
	for _, other := range append([]*playerlib.Player{self}, known...) {
		if other == enemy || other.Defeated {
			continue
		}
		if rel := enemy.PlayerRelations[other]; rel != nil && rel.Treaty != data.TreatyNone {
			out = append(out, pact{other, rel.Treaty})
		}
	}
	return out
}

func rivalRect(i int) image.Rectangle {
	x := 40 + 77*i
	return image.Rect(x-22, 4, x+22, 58)
}
func pactRect(rival image.Rectangle, i int) image.Rectangle {
	x, y := rival.Max.X+1, 5+13*i
	return image.Rect(x, y, x+12, y+12)
}

func (p pact) caption() string {
	return map[data.TreatyType]string{data.TreatyWar: "War", data.TreatyAlliance: "Alliance", data.TreatyPact: "Pact"}[p.kind] + " · " + p.other.Wizard.Name
}

func rivalCaption(self, rival *playerlib.Player, hovered *pact) string {
	if rival.Defeated {
		return ""
	}
	if hovered != nil {
		return hovered.caption()
	}
	if self.GlobalEnchantments.Contains(data.EnchantmentDetectMagic) {
		if name := rival.CastingSpell.DisplayName(); name != "" {
			return name
		}
		return "None"
	}
	if rel := rival.PlayerRelations[self]; rel != nil {
		return rel.Description()
	}
	return ""
}

func drawRival(dst *ebiten.Image, box image.Rectangle, self *playerlib.Player, known []*playerlib.Player, i int, hovered *pact) {
	cx := box.Min.X + box.Dx()/2
	name := "Unknown"
	art := skin.Wizard(-1)
	alpha := float32(.55)
	if i < len(known) {
		enemy := known[i]
		name = enemy.Wizard.Name
		art = skin.Wizard(int(enemy.Wizard.Base))
		alpha = 1
		if enemy.Defeated {
			name += "  ·  Defeated"
			alpha = .35
		}
		banner := enemy.GetBanner().Color()
		skin.Fill(dst, image.Rect(cx-18, 45, cx+18, 47), color.NRGBA{banner.R, banner.G, banner.B, 255}, 1)
		if caption := rivalCaption(self, enemy, hovered); caption != "" {
			left, tone := cx-22, skin.Cream
			if hovered != nil {
				left, tone = cx-31, skin.Gold
			}
			skin.Center(dst, caption, image.Rect(left, 35, cx+21, 44), 6.8, tone, 1)
		}
	}
	skin.Icon(dst, art, cx-14, 7, 28, alpha)
	skin.Center(dst, name, image.Rect(cx-22, 47, cx+22, 58), 7.6, skin.Gold, 1)
}
func drawPact(dst *ebiten.Image, r image.Rectangle, p pact, active bool) {
	b := p.other.GetBanner().Color()
	skin.Fill(dst, r, color.NRGBA{b.R, b.G, b.B, 148}, 1)
	skin.Image(dst, skin.Treaty(p.kind), r.Inset(1), 1)
	if active {
		skin.Outline(dst, r, skin.Gold, 1)
	}
}

const alchemyLimit = 999

// Preview and application consume the same integer pair, including the
// Alchemy retort's 1:1 rate. The source is always negative.
// Classic uses a 50-step slider, a maximum input of 999 per
// transaction, and truncates the input before computing the output.
func exchange(toGold bool, gold, mana int, part, rate float64) (int, int) {
	source, destination := gold, mana
	if toGold {
		source, destination = mana, gold
	}
	if source <= 1 {
		return 0, 0
	}
	tick := max(0, min(50, int(math.Round(part*50))))
	divisor := max(50, 50*source/alchemyLimit)
	spent := min(alchemyLimit, source*tick/divisor)
	received := min(max(0, playerlib.ReserveLimit-destination), int(float64(spent)*rate))
	if toGold {
		return received, -spent
	}
	return -spent, received
}

// The middle tick can spend 503 of 1,048 gold. Label the input
// and per-trade limit rather than promising a fraction of the treasury.
func alchemyLabels(toGold bool, gold, mana, dg, dm int, rate float64) (price, amount, warning string) {
	source, spent, received := gold, -dg, dm
	from, to := "gold", "mana"
	if toGold {
		source, spent, received = mana, -dm, dg
		from, to = to, from
	}
	cost := 2
	if rate == 1 {
		cost = 1
	}
	price = fmt.Sprintf("%d %s for 1 %s", cost, from, to)
	amount = fmt.Sprintf("%d / %d", spent, min(alchemyLimit, max(0, source)))
	if source < 2 {
		return price, "—", "You need at least 2 " + from + " to convert."
	}
	if loss := spent/cost - received; loss > 0 {
		warning = fmt.Sprintf("Reserve limit would discard %d %s.", loss, to)
	} else if spent%cost != 0 {
		warning = "Rounding costs 1 extra " + from + "."
	}
	return
}

func drawAlchemy(dst *ebiten.Image, toGold bool, gold, mana int, part, rate float64, ok, cancel, swap image.Rectangle, okDown, cancelDown bool, alpha float32) {
	skin.Fill(dst, image.Rect(0, 0, 320, 200), color.NRGBA{0, 8, 12, 136}, alpha)
	uilib.DrawHDPanel(dst, image.Rect(68, 39, 251, 139), alpha)
	title := "Convert gold to mana"
	if toGold {
		title = "Convert mana to gold"
	}
	skin.Center(dst, title, image.Rect(73, 43, 246, 59), 9.2, skin.Gold, alpha)
	dg, dm := exchange(toGold, gold, mana, part, rate)
	for i, v := range []int{dg, dm} {
		x := 105 + i*108
		c := skin.Positive
		if v < 0 {
			c = skin.Negative
		}
		skin.Icon(dst, skin.Emblem(7+i), x-6, 72, 12, alpha)
		skin.Center(dst, fmt.Sprintf("%+d %s", v, []string{"gold", "mana"}[i]), image.Rect(x-22, 84, x+22, 93), 6.6, c, alpha)
		skin.Center(dst, fmt.Sprintf("Balance  %d", []int{gold + dg, mana + dm}[i]), image.Rect(x-25, 115, x+25, 124), 5.5, skin.Quiet, alpha)
	}
	price, amount, warning := alchemyLabels(toGold, gold, mana, dg, dm, rate)
	skin.Center(dst, price, image.Rect(73, 59, 246, 69), 7, skin.Cream, alpha)
	skin.Center(dst, amount, image.Rect(131, 72, 187, 84), 7, skin.Cream, alpha)
	skin.Center(dst, warning, image.Rect(73, 124, 246, 135), 6.6, skin.Gold, alpha)
	bar := image.Rect(131, 85, 187, 92)
	skin.Fill(dst, bar, skin.Field, alpha)
	x := 131 + int(math.Round(55*math.Round(50*part)/50))
	skin.Fill(dst, image.Rect(131, 85, x, 92), skin.Selected, alpha)
	skin.Outline(dst, bar, skin.Brass, alpha)
	skin.Fill(dst, image.Rect(x-1, 84, x+1, 93), skin.Gold, alpha)
	uilib.DrawHDButton(dst, cancel, "Cancel", cancelDown, alpha)
	uilib.DrawHDButton(dst, swap, "Swap", false, alpha)
	uilib.DrawHDButton(dst, ok, "OK", okDown, alpha)
}

const spellsPerPage = 6

func enchantmentRow(index int) image.Rectangle {
	top := 81 + index*13
	return image.Rect(166, top, 307, top+13)
}

func showEnchantment(dst *ebiten.Image, r image.Rectangle, sp data.Enchantment, banner data.BannerType, owner string) {
	b := banner.Color()
	skin.Fill(dst, image.Rect(r.Min.X, r.Min.Y+1, r.Min.X+2, r.Max.Y-1), color.NRGBA{b.R, b.G, b.B, 255}, 1)
	skin.Circle(dst, skin.Vision(sp), image.Pt(r.Min.X+10, r.Min.Y+6), 5, 1)
	skin.Text(dst, sp.String(), image.Rect(185, r.Min.Y, 253, r.Max.Y), 7.3, skin.Cream, 1)
	skin.Center(dst, owner, image.Rect(255, r.Min.Y, 279, r.Max.Y), 6.4, skin.Quiet, 1)
	skin.Center(dst, fmt.Sprintf("%d MP", sp.UpkeepMana()), image.Rect(281, r.Min.Y, 306, r.Max.Y), 6.4, skin.Gold, 1)
	skin.Line(dst, 171, r.Max.Y-1, 131, .33)
}

func changePage(page, pages int, change func(int)) []*uilib.UIElement {
	if pages <= 1 {
		return nil
	}
	controls := []*uilib.UIElement{{Draw: func(_ *uilib.UIElement, dst *ebiten.Image) {
		skin.Center(dst, fmt.Sprintf("%d / %d", page+1, pages), image.Rect(221, 158, 252, 170), 6.4, skin.Quiet, 1)
	}}}
	for i, dir := range []int{-1, 1} {
		if page+dir < 0 || page+dir >= pages {
			continue
		}
		x := 170 + i*87
		controls = append(controls, &uilib.UIElement{Rect: image.Rect(x, 159, x+46, 170),
			LeftClick: func(*uilib.UIElement) { change(page + dir) },
			Draw: func(e *uilib.UIElement, dst *ebiten.Image) {
				uilib.DrawHDButton(dst, e.Rect, []string{"Previous", "Next"}[i], false, 1)
			},
		})
	}
	return controls
}
