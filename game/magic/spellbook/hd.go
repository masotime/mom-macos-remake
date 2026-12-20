package spellbook

import (
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/help"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/lib/set"
)

var (
	burgundy      = color.NRGBA{108, 28, 18, 255}
	secondaryInk  = color.NRGBA{95, 62, 35, 255}
	pageHighlight = color.NRGBA{203, 136, 42, 87}
)

// DisplayName corrects the spelling on screen without changing keys
// used by saves, spell costs, unit enchantments and scripted events.
func (s Spell) DisplayName() string {
	if s.Name == "Invisiblity" {
		return "Invisibility"
	}
	return s.Name
}

func (s Spell) HelpEntries(h *help.Help) []help.HelpEntry {
	if scale.HD {
		entries := h.SpellEntries(s.Index, s.Name)
		if len(entries) > 0 {
			entries[0].Rarity = s.Rarity.String()
			entries[0].RarityGems = int(s.Rarity) + 1
		}
		return entries
	}
	return h.GetEntriesByName(s.Name)
}

func spellTurns(cost, rate int) int {
	if rate <= 0 {
		return 0
	}
	return max(1, (max(0, cost)+rate-1)/rate)
}
func duration(n int) string {
	if n == 0 {
		return "Paused"
	}
	if n == 1 {
		return "1 turn"
	}
	return fmt.Sprintf("%d turns", n)
}

func parchment(dst *ebiten.Image, r image.Rectangle, a float32) {
	src := skin.Codex()
	box := scale.ScaleRect(r)
	op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(float64(box.Dx())/float64(src.Bounds().Dx()), float64(box.Dy())/float64(src.Bounds().Dy()))
	op.GeoM.Translate(float64(box.Min.X), float64(box.Min.Y))
	op.ColorScale.ScaleAlpha(a)
	dst.DrawImage(src, &op)
}

// StudyPages lays out the actual reference book for both live discoveries
// and the preview. Never reorder the player's research options in place.
func StudyPages(pool, candidates Spells, learned Spell, choose bool, rate float64, caster SpellCaster) []Page {
	var pages []Page
	if !choose || learned.Valid() {
		pool = pool.Copy()
		// A treasure can be outside this wizard's research pool.
		pool.AddSpell(learned)
		slices.SortFunc(pool.Spells, func(a, b Spell) int {
			if a.Magic != b.Magic {
				return cmp.Compare(magicToOrder(a.Magic), magicToOrder(b.Magic))
			}
			return cmp.Compare(caster.ComputeEffectiveSpellCost(a, true), caster.ComputeEffectiveSpellCost(b, true))
		})
		pages = computeHalfPages(pool, 4)
		if len(pages)%2 != 0 {
			pages = append(pages, Page{})
		}
	}
	candidates = candidates.Copy()
	turns := func(sp Spell) int {
		return sp.ResearchCost / max(1, caster.ComputeEffectiveResearchPerTurn(max(1, rate), sp))
	}
	slices.SortFunc(candidates.Spells, func(a, b Spell) int { return cmp.Compare(turns(a), turns(b)) })
	return append(pages,
		Page{Title: "Research", Spells: candidates.Sub(0, 4), ForceRender: true, IsResearch: true},
		Page{Title: "Spells", Spells: candidates.Sub(4, 8), ForceRender: true, IsResearch: true})
}

func studyBox(side, row int) image.Rectangle {
	x, y := 19+side*147, 35+row*35
	return image.Rect(x, y, x+135, y+34)
}

func studyIndex(pt image.Point) int {
	for i := range 8 {
		if pt.In(studyBox(i/4, i%4)) {
			return i
		}
	}
	return -1
}

// Read the spread that is actually open, with the same discovery rules
// used for the visible text. No hidden research keys are exposed by help.
func studySpell(pages []Page, left, right, index int, known Spells, learned Spell) Spell {
	if index < 0 || index >= 8 {
		return Spell{}
	}
	page := []int{left, right}[index/4]
	if page < 0 || page >= len(pages) || index%4 >= len(pages[page].Spells.Spells) {
		return Spell{}
	}
	sp := pages[page].Spells.Spells[index%4]
	if pages[page].IsResearch || sp.Name == learned.Name || known.Contains(sp) {
		return sp
	}
	return Spell{}
}

// The spare page gives context without disclosing hidden spells.
var schoolOrder = [...]data.MagicType{data.NatureMagic, data.SorceryMagic, data.ChaosMagic, data.LifeMagic, data.DeathMagic, data.ArcaneMagic}

func schoolCounts(known Spells) map[data.MagicType]int {
	count := make(map[data.MagicType]int)
	for _, s := range known.Spells {
		if s.Valid() {
			count[s.Magic]++
		}
	}
	return count
}

func knownSchools(dst *ebiten.Image, known Spells, x int, a float32) {
	count := schoolCounts(known)
	skin.Center(dst, "Known spells", image.Rect(x+17, 9, x+117, 29), 12, burgundy, a)
	skin.Icon(dst, skin.Emblem(1), x+48, 32, 39, a)
	y := 78
	for _, m := range schoolOrder {
		if count[m] == 0 {
			continue
		}
		skin.Icon(dst, skin.School(m), x+24, y, 12, a)
		skin.Text(dst, m.String(), image.Rect(x+41, y, x+88, y+12), 8.5, skin.Ink, a)
		skin.Center(dst, fmt.Sprint(count[m]), image.Rect(x+89, y, x+108, y+12), 8.5, burgundy, a)
		y += 15
	}
	if y == 78 {
		skin.Center(dst, "None learned yet", image.Rect(x+4, 80, x+131, 95), 8.6, secondaryInk, a)
	}
}

func researchNote(dst *ebiten.Image, x int, current Spell, progress, rate int, picking, available, review bool, a float32) {
	text := func(label string, y int, size float64, ink color.NRGBA) {
		skin.Center(dst, label, image.Rect(x+5, y, x+130, y+14), size, ink, a)
	}
	if current.Valid() {
		skin.Icon(dst, skin.Symbol(current.Name), x+46, 33, 41, a)
		skin.SpellGems(dst, image.Rect(x+54, 74, x+81, 81), int(current.Rarity)+1, a)
		text(current.DisplayName(), 82, 10, burgundy)
		cost := max(1, current.ResearchCost)
		done := min(cost, max(0, progress))
		bar := image.Rect(x+19, 102, x+116, 107)
		skin.Fill(dst, bar, skin.Ink, a*.18)
		skin.Fill(dst, image.Rect(bar.Min.X, bar.Min.Y, bar.Min.X+bar.Dx()*done/cost, bar.Max.Y), burgundy, a)
		text(fmt.Sprintf("%d of %d RP", done, cost), 111, 8, skin.Ink)
		if rate > 0 {
			text(fmt.Sprintf("%d RP per turn", rate), 125, 8, secondaryInk)
		} else {
			text("Research paused", 125, 8.7, burgundy)
			text("Allocate power in Magic.", 140, 7.5, secondaryInk)
		}
		return
	}
	if picking || available {
		skin.Icon(dst, skin.Emblem(1), x+45, 50, 45, a)
		if picking {
			text("Choose a spell on the left.", 102, 8.3, skin.Ink)
		} else {
			text("No spell selected", 102, 8.3, skin.Ink)
		}
		text("Right-click for details.", 117, 7.8, secondaryInk)
		return
	}
	if review {
		skin.Icon(dst, skin.Symbol("Page Back"), x+54, 57, 26, a)
		text("Use the left arrow to review", 88, 7.8, secondaryInk)
		text("the spells in your book.", 102, 7.8, secondaryInk)
	} else {
		text("Your spellbook is empty.", 79, 7.8, secondaryInk)
	}
}

func itemSpell(s Spell) bool {
	return s.Name == "Create Artifact" || s.Name == "Enchant Item"
}

func manaQuote(s Spell, cost int) string {
	if s.IsVariableCost() && s.OverrideCost == 0 {
		return fmt.Sprintf("%d+ MP", cost)
	}
	return fmt.Sprintf("%d MP", cost)
}

// The reference book may contain purely tactical spells as well as
// overland spells. Combat uses a different cost and cannot span turns.
func referencePrice(s Spell, caster SpellCaster, skill int) (string, string) {
	if itemSpell(s) {
		return "Variable", "Depends on powers"
	}
	if !s.Eligibility.CanCastInOverland() {
		return manaQuote(s, caster.ComputeEffectiveSpellCost(s, false)), "Combat only"
	}
	cost := caster.ComputeEffectiveSpellCost(s, true)
	price := manaQuote(s, cost)
	if s.Eligibility.CanCastInCombat(true) {
		when := "Combat"
		if s.Eligibility == EligibilityBothFriendlyCity {
			when = "City defense"
		}
		return "Map  " + price, when + "  " + manaQuote(s, caster.ComputeEffectiveSpellCost(s, false))
	}
	// The reference book knows the skill cap. Only the casting menu
	// has the treasury and net income for a funded estimate.
	turns := spellTurns(cost, skill)
	if turns == 0 {
		return price, "Needs skill"
	}
	return price, duration(turns) + " at current skill"
}

// The short book entries come from a different catalog than right-click
// help. Preserve translations and modded rules just as the help panel does.
func studyDescription(name, original string) string {
	switch name {
	case "Holy Weapon":
		if key := sha256.Sum256([]byte(original)); binary.BigEndian.Uint64(key[:]) == 0x2a36e4598307de07 {
			return "Bypasses Weapon Immunity. Adds 10 points to hit in melee and with ordinary ranged attacks."
		}
	case "Heroism":
		if key := sha256.Sum256([]byte(original)); binary.BigEndian.Uint64(key[:]) == 0x7243b098f78d780d {
			return "Raises a unit to at least Elite or a hero to Commander. Warlord and Crusade each add one rank."
		}
	}
	return original
}

func drawStudy(dst *ebiten.Image, pages []Page, left, right int, known Spells, researching, learned Spell, progress int, points float64, skill int, descs []string, caster SpellCaster, picking bool, hover int, a float32) {
	parchment(dst, image.Rect(0, 0, 320, 200), a)
	for side, index := range []int{left, right} {
		if index < 0 || index >= len(pages) {
			continue
		}
		page := pages[index]
		x := 19 + side*147
		if !page.IsResearch && page.Title == "" && len(page.Spells.Spells) == 0 {
			knownSchools(dst, known, x, a)
			continue
		}
		title := page.Title
		if page.IsResearch && side == 1 && len(page.Spells.Spells) == 0 && researching.Valid() {
			title = "Current study"
		}
		skin.Center(dst, title, image.Rect(x+17, 9, x+117, 29), 12, burgundy, a)
		if page.IsResearch && len(page.Spells.Spells) == 0 {
			if side == 0 {
				skin.Icon(dst, skin.Emblem(1), x+42, 60, 51, a)
				skin.Center(dst, "No research available", image.Rect(x, 114, x+135, 132), 9.6, burgundy, a)
			} else {
				rate := 0
				if researching.Valid() {
					rate = caster.ComputeEffectiveResearchPerTurn(points, researching)
				}
				researchNote(dst, x, researching, progress, rate, picking, left >= 0 && left < len(pages) && len(pages[left].Spells.Spells) > 0, left > 0, a)
			}
		}
		for i, sp := range page.Spells.Spells {
			row := studyBox(side, i)
			y := row.Min.Y
			if sp.Name == researching.Name || picking && i+side*4 == hover {
				skin.Fill(dst, row, pageHighlight, a)
				skin.Outline(dst, row, skin.Brass, a)
			}
			if !page.IsResearch && !known.Contains(sp) && sp.Name != learned.Name {
				if learned.Valid() {
					drawRunes(dst, row, sp.Index, secondaryInk, a*.78)
					continue
				}
				skin.Icon(dst, skin.Symbol("Gray Gem"), x+29, y+12, 10, a*.74)
				skin.Center(dst, "Undiscovered", image.Rect(x+41, y, x+103, row.Max.Y), 7.4, secondaryInk, a*.8)
				continue
			}
			skin.Icon(dst, skin.Charm(sp.Name, skin.School(sp.Magic)), x+2, y+1, 9, a)
			nameEnd := x + 87
			if !page.IsResearch {
				nameEnd -= 17
				skin.SpellGems(dst, image.Rect(nameEnd+1, y+3, x+87, y+8), int(sp.Rarity)+1, a)
			}
			skin.Text(dst, sp.DisplayName(), image.Rect(x+13, y, nameEnd, y+11), 8.5, burgundy, a)
			if page.IsResearch {
				cost := sp.ResearchCost
				if sp.Name == researching.Name {
					cost -= progress
				}
				amount := fmt.Sprintf("%d RP", max(0, cost))
				turns := spellTurns(cost, caster.ComputeEffectiveResearchPerTurn(points, sp))
				skin.SpellGems(dst, image.Rect(x+88, y, x+106, y+6), int(sp.Rarity)+1, a)
				skin.Center(dst, sp.Rarity.String(), image.Rect(x+107, y, x+133, y+6), 5.6, burgundy, a)
				skin.Center(dst, amount+"  ·  "+duration(turns), image.Rect(x+88, y+6, x+133, y+12), 5.6, secondaryInk, a)
			} else {
				amount, eta := referencePrice(sp, caster, skill)
				skin.Center(dst, amount, image.Rect(x+88, y, x+133, y+6), 5.6, secondaryInk, a)
				skin.Center(dst, eta, image.Rect(x+88, y+5, x+133, y+11), 5.3, secondaryInk, a)
			}
			if sp.Index >= 0 && sp.Index < len(descs) {
				size := 6.1
				description := studyDescription(sp.Name, descs[sp.Index])
				lines := skin.Lines(description, 129, size)
				for len(lines) > 3 && size > 4.6 {
					size -= .35
					lines = skin.Lines(description, 129, size)
				}
				for j, s := range lines {
					y0 := y + 11 + 22*j/len(lines)
					y1 := y + 11 + 22*(j+1)/len(lines)
					skin.Text(dst, s, image.Rect(x+3, y0, x+132, y1), min(size, float64(y1-y0)), skin.Ink, a)
				}
			}
		}
	}
}

// Keep the prompt on the glass above the leaves. A moving page should
// never carry half of a button, or ask for input before it has landed.
func studyFooter(dst *ebiten.Image, pages []Page, left int, picking bool, a float32) {
	if !picking && len(pages) > 2 {
		skin.Center(dst, fmt.Sprintf("%d / %d", left/2+1, (len(pages)+1)/2), image.Rect(26, 174, 96, 188), 7, secondaryInk, a)
		skin.Center(dst, "Right-click for help", image.Rect(224, 174, 292, 188), 6.8, secondaryInk, a)
	}
	footer := "Click or Esc to close"
	if picking {
		footer = "Choose a spell to research"
	}
	box := image.Rect(99, 175, 221, 189)
	skin.Inset(dst, box, false, a)
	skin.Center(dst, footer, box.Inset(1), 7.9, skin.Cream, a)
}

func castBox(side, i int) image.Rectangle {
	x, y := 24+side*135, 29+i*21
	return image.Rect(x, y, x+122, y+20)
}
func castDuration(caster SpellCaster, cost int, active bool) string {
	var turns int
	limited := false
	if c, ok := caster.(interface{ CastEstimate(int, bool) (int, bool) }); ok {
		turns, limited = c.CastEstimate(cost, active)
	} else {
		turns = caster.ComputeTurnsToCast(cost)
	}
	switch {
	case turns < 0 && limited:
		return "Mana short at current income"
	case turns < 0:
		return "Needs skill"
	case turns == 0:
		return "Immediate"
	case limited:
		return duration(turns) + " at current income"
	default:
		return duration(turns)
	}
}

// The training armies have no magic. An empty list is different from a
// full book of unaffordable spells, which still need their cost and tooltip.
func drawEmptyCastBook(dst *ebiten.Image, overland bool, a float32) {
	title, hint := "Combat spells", "Close to return to battle."
	if overland {
		title, hint = "Overland spells", "Close to return to the map."
	}
	skin.Icon(dst, skin.Emblem(1), 64, 56, 42, a)
	skin.Center(dst, title, image.Rect(29, 101, 141, 119), 12, burgundy, a)
	skin.Center(dst, "No spells available", image.Rect(165, 71, 275, 87), 11, burgundy, a)
	skin.Line(dst, 184, 91, 72, a)
	skin.Center(dst, hint, image.Rect(165, 96, 275, 111), 8, secondaryInk, a)
}

func drawCastPage(dst *ebiten.Image, p Page, side int, hover, current Spell, spent int, overland bool, charges map[Spell]int, caster SpellCaster, canCast func(Spell) bool, a float32) {
	x := castBox(side, 0).Min.X
	skin.Center(dst, p.Title, image.Rect(x+17, 15, x+104, 29), 10.6, burgundy, a)
	for i, sp := range p.Spells.Spells {
		box := castBox(side, i)
		y := box.Min.Y
		cost := caster.ComputeEffectiveSpellCost(sp, overland)
		if overland && sp.Name == current.Name {
			cost = max(0, caster.ComputeEffectiveSpellCost(current, true)-spent)
		}
		ink, detailInk, priceInk := skin.Ink, secondaryInk, burgundy
		iconAlpha := a
		blocked := ""
		detail := sp.Magic.String()
		price := manaQuote(sp, cost)
		if overland {
			when := castDuration(caster, cost, sp.Name == current.Name)
			detail += "  ·  " + when
			if sp.Name == current.Name {
				detail += "  ·  Casting"
			}
		} else if n := charges[sp]; n > 0 {
			detail += fmt.Sprintf("  ·  %d available", n)
			price = "1 charge"
		} else {
			available := canCast(sp)
			if book, ok := caster.(BattleBook); ok {
				var skill string
				price, skill = book.quote(sp, cost)
				detail += "  ·  " + skill
				if gap := book.upkeepShortfall(cost); available && gap > 0 {
					detail = fmt.Sprintf("%s  ·  Upkeep short %d MP", skill, gap)
					detailInk = burgundy
				}
			}
			if !available {
				blocked = "Unavailable"
				if book, ok := caster.(BattleBook); ok {
					blocked = book.blockedBy(sp)
				}
				ink = color.NRGBA{113, 96, 81, 255}
				priceInk = ink
				iconAlpha *= .46
			}
		}
		if sp.Name == hover.Name || sp.Name == current.Name {
			if blocked == "" {
				skin.Fill(dst, box, pageHighlight, a)
			}
			skin.Outline(dst, box, skin.Brass, a)
		} else if i > 0 {
			skin.Line(dst, x+3, y-1, 116, a*.63)
		}
		skin.Icon(dst, skin.Charm(sp.Name, skin.School(sp.Magic)), x+2, y+3, 13, iconAlpha)
		skin.Text(dst, sp.DisplayName(), image.Rect(x+18, y, x+92, y+11), 8.5, ink, a)
		if overland && current.Name == sp.Name {
			price = fmt.Sprintf("%d MP", cost)
		}
		if overland && itemSpell(sp) && current.Name != sp.Name {
			detail = "Cost depends on selected powers"
			price = "Variable"
		}
		const detailSize = 6.1
		line := image.Rect(x+18, y+10, x+99, y+19)
		if blocked == "" {
			skin.Text(dst, detail, line, detailSize, detailInk, a)
		} else {
			// Underline only the hard limit. An upkeep warning still permits a cast.
			reason := line
			reason.Max.X = min(line.Max.X, line.Min.X+skin.LabelWidth(blocked, detailSize))
			skin.Text(dst, blocked, reason, detailSize, burgundy, a)
			rule := burgundy
			rule.A = uint8(180 * a)
			r := scale.ScaleRect(reason)
			vector.FillRect(dst, float32(r.Min.X), float32(r.Max.Y-scale.Scale(1)),
				float32(r.Dx()), max(1, scale.Scale(float32(.3))), rule, true)

			line.Min.X = reason.Max.X + 2
			school := "·  " + sp.Magic.String()
			if line.Dx() >= skin.LabelWidth(school, detailSize) {
				skin.Text(dst, school, line, detailSize, secondaryInk, a)
			}
		}
		skin.SpellGems(dst, image.Rect(x+101, y+11, x+121, y+18), int(sp.Rarity)+1, a)
		skin.Center(dst, price, image.Rect(x+93, y, x+121, y+11), 7, priceInk, a)
	}
}

// Assemble the list once. Charged spells can come from a different realm to
// every spell in the caster's book. A known spell that also has charges stays
// in its usual slot. Filtering must not change that slot's relative order.
func castShelf(known Spells, charges map[Spell]int, hd bool) Spells {
	result := known.Copy()
	var extra []Spell
	for s, n := range charges {
		if n > 0 {
			extra = append(extra, s)
		}
	}
	if hd {
		slices.SortFunc(extra, func(a, b Spell) int {
			if a.Index != b.Index {
				return cmp.Compare(a.Index, b.Index)
			}
			return cmp.Compare(a.Name, b.Name)
		})
	}
	for _, s := range extra {
		result.AddSpell(s)
	}
	return result
}

func filteredShelf(all Spells, filters *set.Set[data.MagicType]) Spells {
	if filters.Size() == 0 {
		return all
	}
	var result Spells
	for _, s := range all.Spells {
		if filters.Contains(s.Magic) {
			result.AddSpell(s)
		}
	}
	return result
}

func castIndex(dst *ebiten.Image, counts map[data.MagicType]int, filters *set.Set[data.MagicType], hover data.MagicType, a float32) {
	skin.Center(dst, "Realms", image.Rect(174, 15, 264, 29), 10.6, burgundy, a)
	skin.Icon(dst, skin.Emblem(1), 201, 31, 37, a)
	y := 70
	for _, m := range schoolOrder {
		if counts[m] == 0 {
			continue
		}
		alpha := a
		if filters.Size() != 0 && !filters.Contains(m) {
			alpha *= .57
		}
		if filters.Contains(m) || hover == m {
			skin.Fill(dst, image.Rect(175, y, 262, y+13), pageHighlight, a)
		}
		skin.Icon(dst, skin.School(m), 180, y, 12, alpha)
		skin.Text(dst, m.String(), image.Rect(198, y, 240, y+12), 8.3, skin.Ink, alpha)
		skin.Center(dst, fmt.Sprint(counts[m]), image.Rect(241, y, 260, y+12), 8.3, burgundy, alpha)
		y += 14
	}
}

func drawCastFooter(dst *ebiten.Image, caster SpellCaster, n, total int, counts map[data.MagicType]int, filters *set.Set[data.MagicType], hover data.MagicType, a float32) {
	status := fmt.Sprintf("%d spells", total)
	if total == 1 {
		status = "1 spell"
	}
	if filters.Size() > 0 {
		status = fmt.Sprintf("%d of %d spells", n, total)
		if filters.Size() == 1 {
			status += "  ·  " + filters.Values()[0].String()
		} else {
			status += fmt.Sprintf("  ·  %d realms", filters.Size())
		}
	}
	if hover != data.MagicNone {
		toggle := "Show"
		if filters.Contains(hover) {
			toggle = "Remove"
		}
		if filters.Size() == 1 && filters.Contains(hover) {
			toggle = "Clear"
		}
		status = fmt.Sprintf("%s %s (%d)", toggle, hover, counts[hover])
	}
	skin.Center(dst, status, image.Rect(35, 155, 133, 166), 7.2, burgundy, a)
	right := image.Rect(180, 155, 267, 166)
	if book, ok := caster.(BattleBook); ok && book.Exiled {
		skin.Center(dst, "Finish Spell of Return first", right, 7, burgundy, a)
	} else if ok && book.UpkeepReserve > 0 {
		label := fmt.Sprintf("Keep %d MP for upkeep", book.UpkeepReserve)
		if gap := book.upkeepShortfall(0); gap > 0 {
			label = fmt.Sprintf("Upkeep short %d MP", gap)
		}
		skin.Center(dst, label, right, 7, burgundy, a)
	} else if filters.Size() == 0 && len(counts) > 1 {
		skin.Center(dst, "Filter by realm above", right, 7, secondaryInk, a)
	}
}

func drawSchoolButton(dst *ebiten.Image, box image.Rectangle, m data.MagicType, on, hover bool, a float32) {
	skin.Inset(dst, box, hover, a)
	if on {
		skin.Fill(dst, box.Inset(1), burgundy, a)
		skin.Fill(dst, image.Rect(box.Min.X, box.Max.Y-1, box.Max.X, box.Max.Y+1), skin.Gold, a)
	}
	skin.Image(dst, skin.School(m), box.Inset(1), a)
	if on || hover {
		skin.Outline(dst, box, skin.Gold, a)
	}
}
