package summon

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/cinema"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/music"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

const (
	RiseTicks  = 128
	ShortStart = 300
	FinalTick  = 400
)

// Classic selects one of four consecutive cues by the spell's book tier.
// Hero, champion and artifact arrivals always request the strongest one.
func Score(tier spellbook.SpellRarity) music.Song {
	return music.SongCommonSummoningSpell + music.Song(max(spellbook.SpellRarityCommon, min(tier, spellbook.SpellRarityVeryRare)))
}

// Prepare opens the same shot in play, during a foreign spell report
// and when the viewer scrubs an arrival in the studio.
func (s *Summon) Prepare() error {
	if !s.hd || s.caster != nil {
		return nil
	}
	actor, err := cinema.Open(cinema.Summon, s.Wizard)
	s.caster = actor
	return err
}

func (s *Summon) Close() {
	if s != nil {
		s.caster.Close()
		s.caster = nil
	}
}

// Studio and the HD game share these constructors. Pick the rendering
// path once, including when a preview starts outside the game launcher.
func UnitArrival(unit units.Unit, wizard data.WizardBase, short bool) *Summon {
	return arrival(unit.Name+" Summoned", wizard, unit.Realm, short, unit.Index)
}

func ArtifactArrival(wizard data.WizardBase, short bool) *Summon {
	return arrival("Artifact Summoned", wizard, data.ArcaneMagic, short, skin.UnknownArtifact)
}

func HeroArrival(wizard data.WizardBase, champion, short, female bool) *Summon {
	title, kind := "Hero Summoned", skin.UnknownHero
	if female {
		kind = skin.UnknownHeroine
	}
	if champion {
		title, kind = "Champion Summoned", skin.UnknownChampion
	}
	return arrival(title, wizard, data.ArcaneMagic, short, kind)
}

// HD has its own animation clock. No frame in this path needs a monster
// or spell sheet from the classic installation.
func arrival(title string, wizard data.WizardBase, realm data.MagicType, short bool, slot int) *Summon {
	s := &Summon{hd: true, Wizard: wizard, Title: title, realm: realm, State: SummonStateRunning, visitor: skin.Arrival(slot)}
	if short {
		s.Counter = ShortStart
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
	// The short announcement starts with the guest in place.
	skin.Fill(dst, image.Rect(0, 0, 320, 200), skin.Field, .62)
	rect := image.Rect(38, 6, 282, 169)
	skin.DrawChamber(dst, scale.ScaleRect(rect), int(s.Counter))
	skin.Outline(dst, rect, skin.Gold, 1)
	cx, cy := scale.Scale(176), scale.Scale(121)
	radius := scale.Scale(68.0)
	skin.SummoningRing(dst, cx, cy, radius, t, tint)
	// Reveal from the circle upwards without stretching the figure.
	subject := s.Subject
	if subject == nil {
		subject = s.visitor
	}
	if subject == nil {
		subject = skin.Badge(skin.Charter)
	}
	k := 1 - math.Pow(1-min(1, t/RiseTicks), 2)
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
	if s.caster != nil {
		s.drawWizard(dst.SubImage(scale.ScaleRect(rect.Inset(1))).(*ebiten.Image), t)
	}
	skin.Inset(dst, image.Rect(38, 169, 282, 194), false, 1)
	if s.ReportedBy != "" {
		skin.Center(dst, "Detect Magic  ·  "+s.ReportedBy, image.Rect(44, 170, 276, 183), 10.5, skin.Gold, 1)
		skin.Center(dst, s.Title, image.Rect(44, 183, 276, 193), 8, skin.Cream, 1)
	} else if s.Location == "" {
		skin.Center(dst, s.Title, image.Rect(48, 169, 272, 193), 12.5, skin.Gold, 1)
	} else {
		skin.Center(dst, s.Title, image.Rect(48, 170, 272, 183), 11, skin.Gold, 1)
		skin.Center(dst, s.Location, image.Rect(48, 183, 272, 193), 8, skin.Cream, 1)
	}
}

// The torch and cold light from the circle are in the Blender pass.
// The visitor's own magic follows the projected fingers to the floor.
func (s *Summon) drawWizard(dst *ebiten.Image, t float64) {
	figure, u, v := s.caster.At(int(s.Counter))
	const x, y, size = 33, 49, 112
	tint := skin.SpellLight(s.realm)
	shadow := color.NRGBA{5, 3, 12, 255}
	skin.Mist(dst, 84, 155.2, 49, 8, shadow, .92)
	skin.Mist(dst, 87, 156.1, 28, 3.2, shadow, .97)
	cinema.Contact(dst, figure, x, y, size, size, .7)
	skin.Image(dst, figure, image.Rect(x, y, x+size, y+size), 1)
	px, py := x+size*u, y+size*v
	lift := math.Sin(math.Pi * min(1, t/RiseTicks))
	lit := (.26 + .74*lift) * min(1, t/12) * min(1, max(0, (300-t)/86))
	skin.Glow(dst, px, py, 12, 10, tint, lit*(.9+.11*math.Cos(t*.18)))
	skin.Spark(dst, px, py, 2.3, tint, lit)
	// The stream thins to nothing as the last of the figure emerges.
	for i := range 32 {
		d := math.Mod(t/44+float64(i)*.381966, 1)
		a := float64(i)*2.4 + t*.13
		r := math.Sin(math.Pi * d)
		x := px + (161-px)*d + 2.3*r*math.Sin(a)
		y := py + (122-py)*d*d - 18*r + 3*r*math.Cos(a)
		skin.Spark(dst, x, y, .37+.33*d, tint, r*lift)
	}
}
