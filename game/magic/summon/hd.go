package summon

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
)

// HD has its own animation clock. No frame in this path needs a monster
// or spell sheet from the classic installation.
func arrival(title string, wizard data.WizardBase, realm data.MagicType, short bool, slot int) *Summon {
	s := &Summon{Wizard: wizard, Title: title, realm: realm, State: SummonStateRunning, visitor: skin.Arrival(slot)}
	if short {
		s.Counter = 300
	}
	return s
}

// Draw the same face on arrival and in the following recruitment offer.
func (s *Summon) ShowHero(h interface {
	GetLbxFile() string
	GetLbxIndex() int
	GetName() string
}) {
	s.Subject = skin.UnitPortrait(h)
	s.heroPortrait = s.Subject != nil
	s.Title = h.GetName() + "  ·  " + s.Title
}

func (s *Summon) drawHD(dst *ebiten.Image) {
	t := float64(s.Counter)
	tint := color.NRGBA{136, 201, 252, 255}
	switch s.realm {
	case data.LifeMagic:
		tint = skin.Gold
	case data.NatureMagic:
		tint = skin.Positive
	case data.ChaosMagic:
		tint = skin.Negative
	case data.DeathMagic:
		tint = color.NRGBA{194, 126, 252, 255}
	}
	// Original short announcements start on tick 300, fully materialized.
	skin.Fill(dst, image.Rect(0, 0, 320, 200), skin.Field, .62)
	rect := image.Rect(38, 6, 282, 169)
	skin.Image(dst, skin.Chamber(), rect, 1)
	skin.Outline(dst, rect, skin.Gold, 1)
	cx, cy := scale.Scale(176), scale.Scale(121)
	radius := scale.Scale(68.0)
	for i := range 48 {
		theta := math.Pi*float64(i)/24 + t*.032
		size := float32(1 + math.Pow(math.Cos(theta*4+t*.02), 4)*4)
		x, y := float32(float64(cx)+math.Cos(theta)*radius), float32(float64(cy)+math.Sin(theta)*radius*.259)
		vector.FillCircle(dst, x, y, size, tint, true)
	}
	// Reveal from the circle upwards without stretching the figure.
	subject := s.Subject
	if subject == nil {
		subject = s.visitor
	}
	if subject == nil {
		subject = skin.Badge(skin.Charter)
	}
	k := 1 - math.Pow(1-min(1, t/128), 2)
	dy := int(math.Round(85 * (1 - k)))
	arrival := image.Rect(126, 32+dy, 226, 132+dy)
	if s.Subject != nil {
		arrival = arrival.Inset(14)
	}
	view := dst.SubImage(scale.ScaleRect(image.Rect(123, 30, 230, 133))).(*ebiten.Image)
	if s.heroPortrait {
		skin.Orb(view, subject, arrival.Min.Add(arrival.Size().Div(2)), 35, uint64(s.Counter), float32(min(1, k*1.4)))
	} else {
		skin.Image(view, subject, arrival, float32(min(1, k*1.4)))
	}
	skin.Motes(dst, image.Pt(cx, cy), scale.Scale(151), scale.Scale(92), t, tint, .9)
	skin.Inset(dst, image.Rect(38, 169, 282, 194), false, 1)
	skin.Icon(dst, skin.Wizard(int(s.Wizard)), 46, 171, 21, 1)
	if s.Location == "" {
		skin.Center(dst, s.Title, image.Rect(73, 169, 270, 193), 12.5, skin.Gold, 1)
	} else {
		skin.Center(dst, s.Title, image.Rect(73, 170, 270, 183), 11, skin.Gold, 1)
		skin.Center(dst, s.Location, image.Rect(73, 183, 270, 193), 8, skin.Cream, 1)
	}
}
