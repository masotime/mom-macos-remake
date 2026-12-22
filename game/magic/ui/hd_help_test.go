package ui

import (
	"image"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/help"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestEffectCardRules(t *testing.T) {
	dir := os.Getenv("MOM_DATA")
	if dir == "" {
		t.Skip("set MOM_DATA to check card headings against local help")
	}
	book, err := help.ReadHelpFromCache(lbx.MakeLbxCache(os.DirFS(dir)))
	if err != nil {
		t.Fatal(err)
	}
	for _, effect := range []data.UnitEnchantment{
		data.UnitEnchantmentHolyWeapon, data.UnitEnchantmentHeroism,
		data.UnitEnchantmentBlackChannels, data.UnitCurseWeb,
	} {
		topics := book.GetEntriesByName(effect.Name())
		if len(topics) == 0 {
			t.Errorf("no help for %s", effect.Name())
			continue
		}
		card := topics[0]
		want := hdInstructions(card)
		card.Headline = effect.Name()
		if got := hdInstructions(card); got.Text == card.Text || got.Text != want.Text || got.Headline != card.Headline {
			t.Errorf("card lost rule text or display title for %s", card.Headline)
		}
		card.Text = "Alternate campaign rules"
		if hdInstructions(card) != card {
			t.Errorf("replaced a custom rule for %s", card.Headline)
		}
	}
}

func TestHelpArtworkAndBounds(t *testing.T) {
	dir := os.Getenv("MOM_DATA")
	if dir == "" {
		t.Skip("set MOM_DATA to the game archives")
	}
	table, err := help.ReadHelpFromCache(lbx.MakeLbxCache(os.DirFS(dir)))
	if err != nil {
		t.Fatal(err)
	}
	old := scale.ScaleAmount
	scale.ScaleAmount = 7
	defer func() { scale.ScaleAmount = old }()
	total, requested, painted := 0, 0, 0
	// The English retail table ends with Raze City, followed in the
	// GOG archive by 807 records of padding and fragmentary duplicates.
	const topicCount = 807
	if len(table.Entries) < topicCount || !strings.EqualFold(table.Entries[topicCount-1].Headline, "Raze City") {
		t.Fatal("unexpected English HELP table")
	}
	var updated []int
	for i, h := range table.Entries[:topicCount] {
		display := hdInstructions(h)
		if i == 33 || i == 632 {
			if !strings.Contains(display.Text, "Immediately") || (i == 33 && !strings.Contains(display.Text, "Target: all enemy units")) {
				t.Errorf("Entangle topic %d lost its timing or target", i)
			}
		}
		if display != h {
			updated = append(updated, i)
			if display.Lbx != h.Lbx || display.LbxIndex != h.LbxIndex || display.AppendHelpIndex != h.AppendHelpIndex || strings.Count(display.Text, "\x14") < strings.Count(h.Text, "\x14") {
				t.Errorf("%d %s lost links or spell metadata", i, h.Headline)
			}
		}
		custom := h
		custom.Text = "Instructions for a custom map"
		if hdInstructions(custom) != custom {
			t.Errorf("%d %s overwrote custom instructions", i, h.Headline)
		}
		file := strings.ToLower(strings.TrimSpace(h.Lbx))
		total++
		art := HelpPicture(h)
		if art != nil && art != skin.Badge(skin.Staff) {
			painted++
		} else {
			t.Errorf("no help art at %d %s", i, h.Headline)
		}
		if file != "" {
			requested++
			if art == nil || art == skin.Badge(skin.Staff) {
				t.Errorf("%d %s no illustration for %s / %d", i, h.Headline, file, h.LbxIndex)
			}
		}
		p := layoutHelp(table.GetEntries(i), nil)
		if p.overflow > 0 || !p.box.In(image.Rect(0, 0, 320, 200)) {
			t.Errorf("%d %s page %v overflow %d", i, h.Headline, p.box, p.overflow)
		}
		content := image.Rectangle{Max: p.box.Inset(16).Size()}
		for _, row := range p.lines {
			if !row.box.In(content) || strings.Contains(row.label, "\x14") {
				t.Errorf("%d %s outside page %v", i, h.Headline, row.box)
			}
		}
	}
	if want := []int{5, 33, 124, 130, 175, 206, 230, 237, 249, 262, 263, 264, 270, 271, 295, 296, 297, 298, 299, 300, 301, 302, 350, 352, 355, 359, 361, 372, 383, 387, 393, 394, 395, 453, 472, 473, 493, 510, 553, 631, 632, 638, 639, 693, 694, 695, 696, 697, 698, 699, 700, 701, 702, 703, 704, 705, 706, 707, 708, 709, 710, 756}; !slices.Equal(updated, want) {
		t.Errorf("HD instructions for %v, want %v", updated, want)
	}
	t.Logf("%d topics, %d with archive references, %d illustrated", total, requested, painted)
	if total < 807 || requested < 437 {
		t.Fatal("incomplete help table")
	}
}

func TestHelpScrollAndDismiss(t *testing.T) {
	first := help.HelpEntry{Headline: "Custom topic", Text: strings.Repeat("A line of text\n", 80)}
	if layoutHelp([]help.HelpEntry{first}, nil).overflow <= 0 {
		t.Fatal("long topic cannot be scrolled")
	}
	group := MakeGroup()
	e := makeHDHelp(group, 3, nil, first)
	group.AddElement(e)
	if e.Layer != 3 || e.Scroll == nil || e.LeftClick == nil || e.RightClick == nil {
		t.Fatal("missing help controls")
	}
	e.Scroll(e, 0, -200)
	e.RightClick(e)
	e.LeftClick(e)
	if len(group.Delays) != 1 {
		t.Fatalf("duplicate close %d", len(group.Delays))
	}
}
