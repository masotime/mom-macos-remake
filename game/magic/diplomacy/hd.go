package diplomacy

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/help"
	playerlib "github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/util"
)

// Spell exchange and tribute include at most five spells plus a way back.
func choiceBox(index int) image.Rectangle {
	x, y := 15+147*(index%2), 136+19*(index/2)
	return image.Rect(x, y, x+143, y+16)
}

func hasOffer(from, to *playerlib.Player) bool {
	return len(offers(from, to, 0, 1)) > 0
}

func (talk *Talk) describe(sp spellbook.Spell) func(*uilib.UIElement) {
	return func(*uilib.UIElement) {
		u := talk.UI
		book, err := help.ReadHelpFromCache(u.Cache)
		if err != nil {
			return
		}
		entries := sp.HelpEntries(&book)
		if len(entries) == 0 {
			return
		}
		images := util.MakeImageCache(u.Cache)
		u.AddElement(uilib.MakeHelpWithArt(u, u.Cache, &images, 1, skin.Symbol(sp.Name), entries[0], entries[1:]...))
	}
}

func (talk *Talk) addSpell(sp spellbook.Spell, action func()) {
	if !scale.HD {
		talk.AddItem(sp.Name, true, action)
		return
	}
	talk.AddItem(sp.DisplayName(), true, action)
	talk.Elements[len(talk.Elements)-1].RightClick = talk.describe(sp)
}

// Put the exact two spells the action will transfer side by side. Reading
// either help entry must leave the other wizard's random offer unchanged.
func (talk *Talk) showOffer(give, receive spellbook.Spell) {
	talk.offer = true
	for i, s := range []spellbook.Spell{give, receive} {
		x := choiceBox(i).Min.X
		r := image.Rect(x, 124, x+143, 155)
		e := &uilib.UIElement{
			Rect: r, RightClick: talk.describe(s),
			Draw: func(_ *uilib.UIElement, dst *ebiten.Image) {
				skin.Inset(dst, r, false, 1)
				skin.Icon(dst, skin.Symbol(s.Name), x+4, 127, 25, 1)
				skin.Text(dst, []string{"You give", "You receive"}[i], image.Rect(x+32, 126, x+139, 137), 7.8, skin.Quiet, 1)
				skin.Text(dst, s.DisplayName(), image.Rect(x+32, 137, x+139, 152), 10.4, skin.Gold, 1)
			},
		}
		talk.Elements = append(talk.Elements, e)
		talk.UI.AddElement(e)
	}
}

func choiceArt(title string) *ebiten.Image {
	if strings.EqualFold(title, "Exchange spells") {
		return skin.Emblem(1)
	}
	if strings.HasPrefix(title, "Break ") || strings.HasPrefix(title, "Threaten ") {
		return skin.Treaty(data.TreatyWar)
	}
	switch title {
	case "Wizard Pact", "Propose Treaty", "Peace Treaty":
		return skin.Treaty(data.TreatyPact)
	case "Threaten/Break Treaty", "Declaration of War on Another Wizard", "Break Alliance With Another Wizard":
		return skin.Treaty(data.TreatyWar)
	case "Alliance":
		return skin.Treaty(data.TreatyAlliance)
	case "Offer Tribute":
		return skin.Heirloom(10)
	case "Spells", "No spells to offer", "No spells to exchange":
		return skin.Emblem(1)
	case "Forget It", "Good Bye":
		return skin.Symbol("Page Back")
	case "Accept trade", "Accept", "Agree":
		return skin.Symbol("OK")
	case "Decline", "Reject":
		return skin.Symbol("Cancel")
	}
	if strings.HasSuffix(title, " gold") {
		return skin.Symbol("Gold")
	}
	return skin.Charm(title, nil)
}

func drawChoice(dst *ebiten.Image, box image.Rectangle, title string, enabled, hovered bool) {
	fg, a := skin.Cream, float32(1)
	if !enabled {
		fg, a = skin.Quiet, .65
	} else if hovered {
		fg = skin.Gold
	}
	skin.Inset(dst, box, hovered, a)
	label := box.Inset(3)
	if art := choiceArt(title); art != nil {
		skin.Icon(dst, art, box.Min.X+3, box.Min.Y+2, 12, a)
		label.Min.X += 13
	}
	skin.Center(dst, title, label, 8.6, fg, a)
}

func drawChamber(dst *ebiten.Image, actor *speaker, base data.WizardBase, name string, tick, age uint64) {
	skin.Image(dst, skin.Audience(), image.Rect(0, -7, 320, 127), 1)
	skin.OrbMotes(dst, 160, 47, 37, float64(tick), max(.15, 1-float32(age)/60))
	skin.Orb(dst, actor.portrait(base, tick), image.Pt(160, 47), 37, tick, min(1, float32(tick)/14))
	skin.Center(dst, name, image.Rect(92, 87, 228, 103), 13, skin.Gold, 1)
}

func drawSpeech(dst *ebiten.Image, title, hint string) {
	lines, size, dy := speechLines(title)
	for i, line := range lines {
		y := 147 - dy*len(lines)/2 + i*dy
		skin.Center(dst, line, image.Rect(15, y, 305, y+dy), size, skin.Cream, 1)
	}
	if hint != "" {
		skin.Center(dst, hint, image.Rect(50, 174, 270, 190), 8, skin.Gold, 1)
	}
}

func drawAudience(dst *ebiten.Image, talk *Talk, enemy *playerlib.Player, rel *playerlib.Relationship, greeting bool, tick, age uint64, fade float64) {
	// The game may still draw the last, fully faded frame after the
	// dialogue has closed its movie.
	if fade >= 1 {
		skin.Fill(dst, image.Rect(0, 0, 320, 200), color.NRGBA{A: 255}, 1)
		return
	}
	drawChamber(dst, &talk.speaker, enemy.Wizard.Base, enemy.Wizard.Name, tick, age)
	if enemy.Personality.String() != "" {
		skin.Center(dst, enemy.Personality.String(), image.Rect(12, 88, 90, 102), 8.2, skin.Cream, 1)
		skin.Center(dst, enemy.Objective.String(), image.Rect(230, 88, 308, 102), 8.2, skin.Cream, 1)
	}
	if rel != nil {
		tone := skin.Cream
		if rel.VisibleRelation >= 20 {
			tone = skin.Positive
		} else if rel.VisibleRelation < 0 {
			tone = skin.Negative
		}
		detail := rel.Description()
		switch rel.Treaty {
		case data.TreatyPact:
			detail += "  ·  Wizard Pact"
		case data.TreatyAlliance:
			detail += "  ·  Alliance"
		case data.TreatyWar:
			detail += "  ·  War"
		}
		if rel.PeaceCounter > 0 {
			detail += fmt.Sprintf("  ·  Peace for %d turns", rel.PeaceCounter)
		}
		skin.Center(dst, detail, image.Rect(62, 102, 258, 115), 8.2, tone, 1)
	}
	uilib.DrawHDPanel(dst, image.Rect(0, 116, 320, 200), 1)
	if talk.offer {
		skin.Center(dst, "Right-click a spell for details", image.Rect(20, 176, 300, 192), 8, skin.Quiet, 1)
	} else if talk.prose || len(talk.Items) == 0 {
		hint := ""
		if len(talk.Items) == 0 {
			hint = "Click to continue"
			if greeting {
				hint += "   ·   Esc to leave"
			}
		}
		drawSpeech(dst, talk.Title, hint)
	} else {
		skin.Center(dst, talk.Title, image.Rect(15, 118, 305, 135), 10, skin.Gold, 1)
	}
	talk.UI.Draw(talk.UI, dst)
	if fade > 0 {
		skin.Fill(dst, image.Rect(0, 0, 320, 200), color.NRGBA{0, 0, 0, 255}, float32(fade))
	}
}

// Reserve the last row for a continuation hint or two responses. Rewrap
// long speeches at each size before reducing the type further.
func speechLines(title string) ([]string, float64, int) {
	for size := 10.5; ; size -= 0.5 {
		lines := skin.Lines(title, 278, size)
		dy := min(15, 50/max(1, len(lines)))
		if float64(dy) >= size+1 || size <= 7.5 {
			return lines, min(size, float64(dy)*.86), dy
		}
	}
}
