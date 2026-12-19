package score

import (
	"fmt"
	"image"
	"log"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
)

type Pages struct {
	Report    *Report
	Entries   Hall
	Highlight int
	Notice    string
}

func Standings() *Pages {
	h, err := Read(File)
	pages := &Pages{Entries: h, Highlight: -1}
	if err != nil {
		log.Printf("Hall of Fame: %v", err)
		pages.Notice = "Could not read local scores"
	}
	return pages
}

func Results(report Report, save bool) *Pages {
	pages := &Pages{Report: &report, Highlight: -1}
	if !save {
		pages.Entries, _ = Read(File)
		pages.Notice = "Sample games are unranked"
		return pages
	}
	var err error
	pages.Entries, pages.Highlight, err = Record(File, report.Entry)
	if err != nil {
		log.Printf("Hall of Fame: %v", err)
		pages.Notice = "Could not save this score"
	} else if report.Points <= 0 {
		pages.Notice = "Only positive scores enter the Hall of Fame."
	} else if pages.Highlight < 0 && len(pages.Entries) == 10 {
		pages.Notice = fmt.Sprintf("Beat %d points to enter the top ten.", pages.Entries[9].Points)
	}
	return pages
}

// Consume the opening click before accepting a fresh press on each page.
func (p *Pages) Run(yield coroutine.YieldFunc) {
	for yield() == nil {
		if inputmanager.LeftClick() || inputmanager.RightClick() || inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
			if p.Report == nil {
				return
			}
			p.Report = nil
		}
	}
}

func (p *Pages) Draw(dst *ebiten.Image) {
	ui.DrawHDPanel(dst, image.Rect(0, 0, 320, 200), 1)
	if p.Report != nil {
		p.Report.draw(dst)
		return
	}
	skin.Center(dst, "Hall of Fame", image.Rect(50, 4, 270, 26), 17, skin.Gold, 1)
	skin.Line(dst, 17, 27, 286, 1)
	if len(p.Entries) == 0 {
		skin.Icon(dst, skin.Badge(skin.Medal), 138, 55, 44, 1)
		message := p.Notice
		if message == "" {
			message = "Your ten highest scores will appear here."
		}
		skin.Center(dst, message, image.Rect(25, 104, 295, 125), 10, skin.Cream, 1)
	} else {
		for _, c := range []struct {
			label string
			x, w  int
		}{{"Rank", 15, 25}, {"Wizard", 58, 82}, {"People", 141, 56}, {"Difficulty", 199, 45}, {"Score", 247, 29}, {"Rating", 278, 26}} {
			skin.Text(dst, c.label, image.Rect(c.x, 28, c.x+c.w, 40), 7.4, skin.Gold, 1)
		}
		for i, e := range p.Entries {
			y := 41 + 13*i
			ink := skin.Cream
			if p.Highlight == i {
				skin.Inset(dst, image.Rect(12, y, 308, y+13), true, 1)
				ink = skin.Gold
			} else if i%2 == 0 {
				skin.Fill(dst, image.Rect(12, y, 308, y+13), skin.Field, .7)
			}
			skin.Center(dst, strconv.Itoa(i+1), image.Rect(14, y, 34, y+13), 8.6, ink, 1)
			skin.Icon(dst, skin.Wizard(e.Portrait), 39, y+1, 11, 1)
			skin.Text(dst, e.Name, image.Rect(58, y, 138, y+13), 8.5, ink, 1)
			skin.Text(dst, e.Race, image.Rect(141, y, 196, y+13), 8.2, ink, 1)
			skin.Text(dst, e.Difficulty, image.Rect(199, y, 242, y+13), 8.2, skin.Quiet, 1)
			skin.Text(dst, strconv.Itoa(e.Points), image.Rect(247, y, 274, y+13), 8.4, ink, 1)
			skin.Text(dst, fmt.Sprintf("%d%%", e.Percent()), image.Rect(278, y, 305, y+13), 8.4, skin.Gold, 1)
		}
	}
	skin.Line(dst, 17, 172, 286, 1)
	label := "8,000 points earn a 100% rating"
	if p.Notice != "" && len(p.Entries) > 0 {
		label = p.Notice
	}
	skin.Text(dst, label, image.Rect(18, 175, 206, 191), 8, skin.Quiet, 1)
	ui.DrawHDButton(dst, image.Rect(220, 176, 302, 191), "Main Menu", false, 1)
}

func (r Report) draw(dst *ebiten.Image) {
	title := "Defeat"
	if r.Mastery {
		title = "Master of Magic"
	} else if r.Won {
		title = "Victory by conquest"
	}
	if r.RivalMaster != "" {
		skin.Center(dst, title, image.Rect(15, 3, 305, 18), 13, skin.Gold, 1)
		skin.Center(dst, r.RivalMaster+" cast the Spell of Mastery", image.Rect(15, 17, 305, 28), 8, skin.Cream, 1)
	} else {
		skin.Center(dst, title, image.Rect(15, 4, 305, 28), 16, skin.Gold, 1)
	}
	skin.Line(dst, 15, 29, 290, 1)
	skin.Inset(dst, image.Rect(15, 37, 106, 128), false, 1)
	skin.Image(dst, skin.Wizard(r.Portrait), image.Rect(17, 39, 104, 126), 1)
	skin.Center(dst, r.Name, image.Rect(12, 129, 109, 145), 12, skin.Gold, 1)
	skin.Center(dst, r.Race, image.Rect(13, 145, 108, 157), 8.5, skin.Cream, 1)
	skin.Center(dst, fmt.Sprintf("Year %d", 1400+r.Turn/12), image.Rect(13, 157, 108, 169), 8.5, skin.Quiet, 1)
	for i, row := range []struct {
		icon          skin.Insignia
		label         string
		count, points int
	}{
		{skin.Staff, "Spells known", r.Spells, r.Spells},
		{skin.Heart, "Townsfolk", r.Citizens, r.Citizens / 2},
		{skin.Blade, "Wizards banished", r.Banished, 50 * r.Banished},
		{skin.Medal, "Fame", r.Fame, 2 * r.Fame},
		{skin.Wings, "Turns elapsed", r.Turn, r.TimeBonus},
		{skin.Ward, "Spell of Mastery", -1, r.MasteryBonus},
	} {
		y := 35 + 16*i
		skin.Icon(dst, skin.Badge(row.icon), 117, y+1, 13, 1)
		skin.Text(dst, row.label, image.Rect(134, y, 222, y+15), 9.2, skin.Cream, 1)
		if row.count >= 0 {
			skin.Center(dst, strconv.Itoa(row.count), image.Rect(225, y, 252, y+15), 9.2, skin.Quiet, 1)
		}
		ink := skin.Gold
		if row.points < 0 {
			ink = skin.Negative
		}
		skin.Center(dst, fmt.Sprintf("%+d", row.points), image.Rect(256, y, 304, y+15), 10, ink, 1)
	}
	skin.Line(dst, 116, 132, 187, 1)
	skin.Text(dst, fmt.Sprintf("%s  ·  %d × %d%%", r.Difficulty, r.Subtotal(), r.Factor), image.Rect(117, 135, 239, 155), 9, skin.Cream, 1)
	skin.Center(dst, fmt.Sprintf("%d pts", r.Points), image.Rect(241, 135, 305, 155), 12, skin.Gold, 1)
	skin.Inset(dst, image.Rect(117, 158, 303, 165), false, 1)
	skin.Fill(dst, image.Rect(118, 159, 118+min(184, max(0, r.Points)*184/8000), 164), skin.Gold, 1)
	skin.Line(dst, 15, 172, 290, 1)
	skin.Text(dst, fmt.Sprintf("Rating   %d%%", r.Percent()), image.Rect(17, 174, 176, 193), 10, skin.Gold, 1)
	ui.DrawHDButton(dst, image.Rect(205, 176, 302, 191), "Hall of Fame", false, 1)
}
