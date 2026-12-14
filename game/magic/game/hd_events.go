package game

import (
	"image"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
)

type eventIllustration struct {
	title         string
	panel, ending skin.NewsScene
}

var eventIllustrations = map[RandomEventType]eventIllustration{
	RandomEventBadMoon:            {"Bad Moon", skin.NewsBadMoon, skin.NewsBadMoonEnds},
	RandomEventGoodMoon:           {"Good Moon", skin.NewsGoodMoon, skin.NewsGoodMoonEnds},
	RandomEventConjunctionChaos:   {"Conjunction of Chaos", skin.NewsChaos, skin.NewsChaosEnds},
	RandomEventConjunctionNature:  {"Conjunction of Nature", skin.NewsNature, skin.NewsNatureEnds},
	RandomEventConjunctionSorcery: {"Conjunction of Sorcery", skin.NewsSorcery, skin.NewsSorceryEnds},
	RandomEventDisjunction:        {"Disjunction", skin.NewsDisjunction, skin.NewsNone},
	RandomEventManaShort:          {"Mana Short", skin.NewsShort, skin.NewsManaRestored},
	RandomEventDonation:           {"Donation", skin.NewsDonation, skin.NewsNone},
	RandomEventGift:               {"The Gift", skin.NewsGift, skin.NewsNone},
	RandomEventPiracy:             {"Pirates", skin.NewsPirates, skin.NewsNone},
	RandomEventNewMinerals:        {"New Mine", skin.NewsMine, skin.NewsNone},
	RandomEventDepletion:          {"Depletion", skin.NewsDepleted, skin.NewsNone},
	RandomEventDiplomaticMarriage: {"Diplomatic Marriage", skin.NewsMarriage, skin.NewsNone},
	RandomEventPopulationBoom:     {"Population Boom", skin.NewsBoom, skin.NewsBoomEnds},
	RandomEventGreatMeteor:        {"Great Meteor", skin.NewsMeteor, skin.NewsNone},
	RandomEventPlague:             {"Plague", skin.NewsPlague, skin.NewsPlagueEnds},
	RandomEventEarthquake:         {"Earthquake", skin.NewsEarthquake, skin.NewsNone},
	RandomEventRebellion:          {"Rebellion", skin.NewsRebellion, skin.NewsNone},
}

// Only trim the event heading duplicated by the panel. Third-party
// reports have an attribution before it, and names may contain punctuation.
func eventBody(heading, message string) string {
	prefix := ""
	if strings.HasPrefix(message, "News from ") {
		if from, rest, ok := strings.Cut(message, "\n"); ok {
			prefix, message = from+"\n", rest
		}
	}
	if title, body, found := strings.Cut(message, "! "); found && len(body) > 0 && strings.EqualFold(heading, title) {
		message = body
	}
	return prefix + message
}

// A single presentation for event starts and ends. Retain the actual names,
// amounts and effects from the engine, including an AI wizard's notices.
func drawEventNews(dst *ebiten.Image, event RandomEventType, message string, start bool, a float32) {
	ill, ok := eventIllustrations[event]
	if !ok {
		ill = eventIllustration{"News from the realm", skin.NewsCourier, skin.NewsNone}
	}
	message = eventBody(ill.title, message)
	if !start {
		ill.title += "  ·  Ended"
		if ill.ending != skin.NewsNone {
			ill.panel = ill.ending
		}
	}
	size := 8.
	lines := skin.Lines(message, 143, size)
	for len(lines) > 5 && size > 5.5 {
		size -= .5
		lines = skin.Lines(message, 143, size)
	}
	// Leave a line of breathing room between the last descender and
	// the dismissal hint, even with a long city name or loss report.
	top := 98 - max(47, 27+len(lines)*5)
	uilib.DrawHDPanel(dst, image.Rect(34, top, 286, 196-top), a)
	panel := image.Rect(43, 60, 119, 136)
	skin.Image(dst, skin.NewsArt(ill.panel), panel, a)
	skin.Outline(dst, panel, skin.Brass, a)
	skin.Text(dst, ill.title, image.Rect(129, top+8, 277, top+25), 11, skin.Gold, a)
	skin.Line(dst, 129, top+27, 146, a)
	for i, line := range lines {
		y := top + 31 + 10*i
		skin.Text(dst, line, image.Rect(129, y, 275, y+10), size, skin.Cream, a)
	}
	skin.Text(dst, "Click or Esc to continue", image.Rect(129, 181-top, 275, 190-top), 6, skin.Quiet, a)
}

// In classic mode the color alone distinguishes the three conjunctions.
// The world HUD also names the realm and keeps the two moons legible.
func (game *Game) drawActiveEvent(dst *ebiten.Image, x, y int) {
	for _, e := range game.Model.RandomEvents {
		var ink color.RGBA
		switch e.Type {
		case RandomEventConjunctionChaos:
			ink = color.RGBA{255, 151, 129, 255}
		case RandomEventConjunctionNature:
			ink = color.RGBA{137, 239, 163, 255}
		case RandomEventConjunctionSorcery:
			ink = color.RGBA{143, 201, 255, 255}
		case RandomEventManaShort, RandomEventBadMoon:
			ink = color.RGBA{212, 187, 251, 255}
		case RandomEventGoodMoon:
			ink = color.RGBA{254, 221, 134, 255}
		default:
			continue
		}
		ill := eventIllustrations[e.Type]
		paint(dst, skin.NewsArt(ill.panel), bounds(x-181, y-27, 54, 54))
		label(dst, ill.title, x+32, y, 31, 298, false, ink)
		return
	}
}
