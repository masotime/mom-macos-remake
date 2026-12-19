// Package studio lets artists and players inspect the live HD renderers
// without creating a game, opening a save or advancing a simulation.
package studio

import (
	"fmt"
	"image"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/banish"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/cityview"
	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/game"
	"github.com/kazzmir/master-of-magic/game/magic/mastery"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/summon"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/game/magic/unitview"
	"github.com/kazzmir/master-of-magic/game/magic/util"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

type Scene int

const (
	Discovery Scene = iota
	Outpost
	Combat
	Banishment
	Mastery
	Summoning
	TownMagic
)

type Sequence int

const (
	Invocation Sequence = iota
	Victory
	Defeat
)

// Take is a reproducible set of inputs. The UI and the local frame checker
// both use SetTake. A zero Familiar follows the chosen wizard's spellbooks.
type Take struct {
	Scene     Scene
	Wizard    data.WizardBase
	Familiar  data.MagicType
	Spell     spellbook.Spell
	Treasure  bool
	FullMusic bool
	Duel      banish.Encounter
	Sequence  Sequence
	Rival     data.WizardBase
	Guest     int  // skin.Arrival index. Zero selects a Fire Giant.
	Report    bool // Detect Magic names the caster throughout the full arrival.
	Short     bool // Studio shortcut to the last 101 ticks.

	TownSpell  string // independent of the discovery spell
	TownCaster string // empty for the player's own cast
	TownLayout int

	Race    data.Race
	Plane   data.Plane
	Banner  data.BannerType
	Terrain terrain.TerrainType // Outpost square, independent of the combat board.

	Actor, Target units.Unit
	Other         data.BannerType
	View          combat.RehearsalView
	Preview       combat.Preview

	// A spell may require its own subject. Keep a user's casting
	// choices separate from these temporary defaults during a tour.
	base *cast
}

func (t Take) rangedAttack() bool {
	return t.Scene == Combat && t.Preview.Name == "" && t.View.Motion == combat.Shoot
}

type Stage struct {
	take         Take
	revision     uint64
	cache        *lbx.LbxCache
	spells       spellbook.Spells
	descriptions []string
	wizards      []setup.WizardSlot
	wizard       setup.WizardCustom
	familiar     data.MagicType
	lab          *game.Laboratory
	book         *spellbook.Inscription
	images       util.ImageCache
	town         *city.City
	townCast     *townPreview
	battle       *combat.Rehearsal
	chamber      banish.Scene
	ceremony     *mastery.Ceremony
	finale       *mastery.Finale
	arrival      *summon.Summon
	marks        []mark
	length       int
	sound        score
}

func newStage(cache *lbx.LbxCache, scene Scene) (*Stage, error) {
	if cache == nil {
		return nil, fmt.Errorf("could not find Classic data (use -data or MOM_DATA)")
	}
	s := &Stage{cache: cache, images: util.MakeImageCache(cache)}
	t := Take{Scene: scene, Banner: data.BannerBlue, Other: data.BannerRed, Race: data.RaceHighElf,
		Actor: units.Longbowmen, Target: units.GuardianSpirit,
		View: combat.RehearsalView{Facing: units.FacingRight, Motion: combat.Shoot, Framing: combat.Pair, Terrain: "meadow", Zoom: 3, Figures: units.Longbowmen.GetVisibleCount()}}
	if cache.Base != nil || scene != Combat {
		var err error
		s.spells, err = spellbook.ReadSpellsFromCache(cache)
		if err != nil {
			return nil, err
		}
	}
	if scene != Combat {
		var err error
		s.descriptions, err = spellbook.ReadSpellDescriptionsFromCache(cache)
		if err != nil {
			return nil, err
		}
		for _, slot := range setup.DefaultWizardSlots() {
			if len(slot.Books) > 0 {
				s.wizards = append(s.wizards, slot)
			}
		}
		t.Spell = s.spells.FindByName("Summoning Circle")
		t.Wizard = data.WizardMerlin
		t.Rival = data.WizardRaven
		t.Duel = banish.Encounter{Attacker: data.WizardMerlin, Defender: data.WizardFreya}
		t.Familiar = data.LifeMagic
	}
	if err := s.SetTake(t); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Stage) Take() Take                { return s.take }
func (s *Stage) Spells() []spellbook.Spell { return slices.Clone(s.spells.Spells) }
func (s *Stage) Duration() int             { return s.length }

func (s *Stage) closeScene() {
	s.chamber.Close()
	s.arrival.Close()
	s.arrival = nil
	s.ceremony.Close()
	s.ceremony = nil
	s.finale.Close()
	s.finale = nil
	s.lab.Close()
	s.lab = nil
	if s.book != nil {
		s.book.Close()
		s.book = nil
	}
	if s.battle != nil {
		s.battle.Close()
		s.battle = nil
	}
	s.town = nil
	s.townCast = nil
	s.images.Clear()
}

// The reference wizard knows part of the book. Keep the same neighboring
// spells across takes and let the live sorter, costs, pagination and reveal
// decide where a new spell belongs. Three city spells precede Summoning
// Circle, putting it in the last row on the right for the opening example.
func sampleBook(all spellbook.Spells, learned spellbook.Spell) (pool, known, choices spellbook.Spells) {
	limits := map[spellbook.Section]int{
		spellbook.SectionSummoning: 4, spellbook.SectionSpecial: 7, spellbook.SectionCitySpell: 3,
		spellbook.SectionEnchantment: 6, spellbook.SectionUnitSpell: 8, spellbook.SectionCombatSpell: 8,
	}
	for _, sp := range all.Spells {
		if !sp.Valid() || sp.Index == learned.Index || limits[sp.Section] == 0 {
			continue
		}
		limits[sp.Section]--
		pool.AddSpell(sp)
		if limits[sp.Section]%3 == 0 {
			known.AddSpell(sp)
		} else if len(choices.Spells) < 8 {
			choices.AddSpell(sp)
		}
	}
	known.AddSpell(learned)
	return
}

type reader struct{ *player.Player }

const researchRate = 32

func (*reader) ComputeTurnsToCast(cost int) int { return (cost + researchRate - 1) / researchRate }

func (s *Stage) study(t Take) error {
	i := slices.IndexFunc(s.wizards, func(w setup.WizardSlot) bool { return w.Base == t.Wizard })
	if i < 0 || !t.Spell.Valid() {
		return fmt.Errorf("unknown wizard or spell")
	}
	w := s.wizards[i]
	s.wizard = setup.WizardCustom{Name: w.Name, Base: w.Base, Books: w.Books, Retorts: []data.Retort{w.ExtraRetort}}
	s.familiar = t.Familiar
	if s.familiar == data.MagicNone {
		s.familiar = s.wizard.FamiliarRealm()
	}
	caster := &reader{&player.Player{Wizard: s.wizard}}
	pool, known, choices := sampleBook(s.spells, t.Spell)
	pages := spellbook.StudyPages(pool, choices, t.Spell, !t.Treasure, researchRate, caster)
	s.book = spellbook.NewInscription(pages, known, t.Spell, !t.Treasure, researchRate, researchRate, s.descriptions, caster)
	if s.book.Duration() == 0 {
		return fmt.Errorf("no spellbook row for %s", t.Spell.Name)
	}
	s.length = game.DiscoveryTicks + s.book.Duration()
	if s.book.Turns() > 0 {
		s.length += 90
	} // hold the final, normally interactive research spread
	lab, err := game.PrepareDiscovery(t.Wizard, s.familiar)
	if err != nil {
		s.book.Close()
		s.book = nil
		return err
	}
	s.lab = lab
	return nil
}

// SetTake only rebinds combat textures when either unit or banner changes.
// Timeline scrubbing is independent of resource loading and audio playback.
func (s *Stage) SetTake(t Take) error {
	if t.Scene == Combat && t.Preview.Name != "" {
		if t.Preview.Variant < 0 || t.Preview.Variant >= len(t.Preview.Variants()) || t.Preview.Frames < 1 {
			return fmt.Errorf("invalid combat preview %q", t.Preview.Name)
		}
		if u, ok := t.Preview.Summon(); ok && !u.Equals(t.Actor) {
			chooseActor(&t, u)
		}
	}
	prev := s.take
	if s.battle != nil && t.Scene == Combat && prev.Actor.Equals(t.Actor) && prev.Target.Equals(t.Target) &&
		t.Banner == prev.Banner && t.Other == prev.Other {
		s.length = t.View.Motion.Ticks()
	} else {
		if t.Scene != Banishment || prev.Scene != Banishment {
			s.closeScene()
		}
		switch t.Scene {
		case Summoning:
			if t.Guest == 0 {
				t.Guest = units.FireGiant.Index
			}
			scene, err := openArrival(t)
			if err != nil {
				return err
			}
			if t.Short || t.Report {
				for _, w := range s.wizards {
					if w.Base == t.Wizard {
						scene.ReportedBy = w.Name
						break
					}
				}
			}
			s.arrival = scene
			s.length = summon.FinalTick - int(scene.Counter) + 1
		case Mastery:
			if t.Sequence == Invocation {
				stage, err := mastery.NewCeremony(t.Wizard, []data.WizardBase{t.Rival})
				if err != nil {
					return err
				}
				s.ceremony = stage
				s.length = stage.Duration()
			} else {
				if t.Sequence != Victory && t.Sequence != Defeat {
					return fmt.Errorf("unknown ending %d", t.Sequence)
				}
				r := &mastery.Reign{Human: t.Sequence == Victory}
				for _, w := range s.wizards {
					if w.Base == t.Wizard {
						r.Name = w.Name
					}
				}
				finale, err := mastery.NewFinale(t.Wizard, r)
				if err != nil {
					return err
				}
				s.finale = finale
				s.length = mastery.ReignTicks + mastery.FadeTicks
			}
		case Banishment:
			if t.Duel.Raiders {
				t.Duel.HumanLoss = true
			}
			for _, w := range s.wizards {
				if w.Base == t.Duel.Attacker {
					t.Duel.Winner = w.Name
				}
				if w.Base == t.Duel.Defender {
					t.Duel.Loser = w.Name
				}
			}
			if err := s.chamber.Prepare(t.Duel); err != nil {
				return err
			}
			s.length = banish.Duration
		case Discovery:
			if err := s.study(t); err != nil {
				return err
			}
		case TownMagic:
			if t.TownSpell == "" {
				t.TownSpell = "Wall of Fire"
			}
			preview, err := s.prepareTown(t)
			if err != nil {
				return err
			}
			s.townCast = preview
			s.length = max(cityview.TownSpellSettled+48, s.effectEnd(preview.spell.Sound, cityview.TownSpellCue))
		case Outpost:
			if t.Terrain == terrain.Unknown {
				t.Terrain = terrain.Grass
			}
			s.town = &city.City{Population: 300, Race: t.Race, Plane: t.Plane, ReignProvider: &player.Player{Wizard: setup.WizardCustom{Banner: t.Banner}}}
			game.PrepareFounding(&s.images, s.town)
			s.length = game.FoundingTicks
		case Combat:
			s.battle = combat.NewRehearsal(t.Actor, t.Target, t.Banner, t.Other)
			s.length = t.View.Motion.Ticks()
		default:
			return fmt.Errorf("unknown scene %d", t.Scene)
		}
	}
	if t.Scene == Combat && t.Preview.Name != "" {
		s.length = t.Preview.Duration()
	} else if t.rangedAttack() {
		s.length = max(s.length, s.effectEnd(t.Actor.Missile.SoundIndex(), combat.RangedRelease))
	}
	s.take = t
	s.revision++
	if t.FullMusic && t.Scene != Combat {
		// Soundtrack reports any audio error in the player. A missing
		// score should still leave a working visual preview.
		if buf, err := s.cue(); err == nil {
			s.length = max(s.length, len(buf)/frameBytes)
		}
	}
	s.marks = s.chapters()
	return nil
}

// Research naturally rests on a choice page. In a full treasure preview
// keep the deciphered entry visible and move just its fade to the end.
func (s *Stage) bookTick(tick int) int {
	frame := tick - game.DiscoveryTicks
	if s.take.Treasure && s.take.FullMusic {
		last := s.book.Duration()
		hold := last - 18
		if frame > hold {
			return max(hold, last-(s.length-tick))
		}
	}
	return frame
}

func (s *Stage) DrawFrame(dst *ebiten.Image, tick int) error {
	return s.drawFrame(dst, tick, game.DiscoverySkip{})
}

func (s *Stage) drawFrame(dst *ebiten.Image, tick int, skip game.DiscoverySkip) error {
	if dst.Bounds() != image.Rect(0, 0, 2240, 1400) {
		return fmt.Errorf("expected a 2240 by 1400 HD panel")
	}
	tick = max(0, min(tick, s.length-1))
	dst.Clear()
	t := s.take
	switch t.Scene {
	case Discovery:
		if tick < game.DiscoveryTicks {
			s.lab.Draw(dst, skip, t.Spell, tick)
		} else {
			s.book.Draw(dst, s.bookTick(tick))
		}
	case Summoning:
		if t.Short {
			tick += summon.ShortStart
		}
		s.arrival.Counter = uint64(tick)
		s.arrival.Draw(dst)
	case Mastery:
		left := s.length - tick
		if s.ceremony != nil {
			end := s.ceremony.Duration()
			if tick > end-54 {
				tick = max(end-54, end-left)
			}
			s.ceremony.Draw(dst, tick)
		} else {
			s.finale.Draw(dst, tick, min(1, float32(left)/mastery.FadeTicks))
		}
	case Banishment:
		// Hold the final title through the coda in full music mode.
		if tick > banish.Duration-18 {
			tick = max(banish.Duration-18, banish.Duration-(s.length-tick))
		}
		s.chamber.Draw(dst, tick)
	case TownMagic:
		s.townCast.draw(dst, tick)
	case Outpost:
		game.DrawFounding(dst, &s.images, s.town, t.Terrain, tick)
	case Combat:
		if t.Preview.Name != "" {
			if !s.battle.DrawPreview(dst, t.View, t.Preview, tick) {
				return fmt.Errorf("missing effect or company for %q at %d", t.Preview.Name, tick)
			}
		} else if !s.battle.Draw(dst, t.View, tick) {
			return fmt.Errorf("missing formation for %s or %s", t.Actor.Name, t.Target.Name)
		}
	}
	return nil
}

// Each chapter starts at "start". Its button jumps to a representative
// frame inside the movement, past the blackout or empty first pose.
type mark struct {
	start, tick int
	name        string
}

func (s *Stage) chapters() []mark {
	switch s.take.Scene {
	case Summoning:
		if s.take.Short {
			return []mark{{0, 0, "Arrival"}, {32, 52, "Release"}, {80, 98, "Rest"}}
		}
		return []mark{{0, 14, "Call"}, {26, 58, "Rising"}, {summon.RiseTicks, 145, "Arrival"}, {239, 300, "Release"}, {340, 390, "Rest"}}
	case Mastery:
		if s.ceremony != nil {
			const begin = mastery.FirstRival
			return []mark{{0, 57, "Vortex"}, {begin, begin + 54, "Reach"}, {begin + 90, begin + 137, "Rival"}, {begin + 200, begin + 302, "Descent"}, {begin + 450, begin + 489, "Release"}, {s.length - 54, s.length - 27, "Close"}}
		}
		return []mark{{0, 10, "Arrival"}, {42, 75, "Turn"}, {84, 144, "Reign"}, {s.length - mastery.FadeTicks, s.length - 5, "Fade"}}
	case Banishment:
		m := []mark{{0, 28, "Laboratory"}, {banish.Approach, 109, "Guards"}}
		if s.take.Duel.Raiders {
			m = append(m, mark{banish.Charge, 172, "Shield"}, mark{banish.Strike + 1, 237, "Look up"}, mark{banish.Strike + 80, 327, "Yield"})
		} else {
			m = append(m, mark{banish.Charge, 172, "Charge"}, mark{banish.Strike, 221, "Strike"}, mark{banish.Ascend, 310, "Ascent"})
		}
		return append(m, mark{banish.Aftermath, 388, "Outcome"})
	case TownMagic:
		return []mark{{0, 15, "Before"}, {cityview.TownSpellCue, 41, "Cast"}, {53, 78, "Crest"}, {110, 127, "Spread"}, {151, 183, "Settle"}, {cityview.TownSpellSettled, 226, "After"}}
	case Outpost:
		return []mark{{0, 36, "Arrival"}, {50, 92, "Construction"}, {122, 140, "Disembark"}, {150, 162, "Walk"}, {170, 182, "Plant flag"}, {191, 213, "Outpost"}}
	case Discovery:
		const book = game.DiscoveryTicks
		a := []mark{
			{0, 69, "Laboratory"},
			{game.DiscoveryClimb, game.DiscoveryPeak, "Crescendo"},
			{book, book + 18, "Runes"},
			{book + spellbook.SpiralStart, book + 43, "Revelation"},
			{book + spellbook.SpiralEnd, book + 82, "Inscription"},
		}
		if s.book.Turns() == 0 {
			return a
		}
		for i := spellbook.SpiralEnd; i < s.book.Duration(); i++ {
			if s.book.Phase(i) != "Page turn" {
				continue
			}
			span := (s.book.Duration() - i) / s.book.Turns()
			for j := range s.book.Turns() {
				start := book + i + j*span
				a = append(a, mark{start, start + span*(2+j)/5, fmt.Sprintf("Page turn %d", j+1)})
			}
			break
		}
		return append(a, mark{book + s.book.Duration(), book + s.book.Duration(), "Research"})
	}
	if s.take.Preview.Name != "" {
		var marks []mark
		for _, m := range s.take.Preview.Moments() {
			marks = append(marks, mark{m.Start, m.Frame, m.Label})
		}
		return marks
	}
	switch s.take.View.Motion {
	case combat.Strike:
		return []mark{{0, 0, "Ready"}, {15, 21, "Wind-up"}, {29, 30, "Strike"}, {36, 39, "Recovery"}}
	case combat.Guard:
		return []mark{{0, 0, "Ready"}, {9, 16, "Defend"}, {30, 30, "Impact"}, {45, 46, "Recovery"}}
	case combat.Shoot:
		return []mark{{0, 0, "Ready"}, {10, 14, "Aim"}, {combat.RangedRelease, 22, "Release"}, {29, 32, s.take.Actor.Missile.String()}, {42, 44, "Impact"}, {52, 54, "Recovery"}}
	case combat.Rotate:
		var marks []mark
		for i := range 8 {
			marks = append(marks, mark{i * 24, i * 24, directions[(i+int(s.take.View.Facing))%8]})
		}
		return marks
	case combat.Walk:
		var marks []mark
		for i := range 6 {
			marks = append(marks, mark{i * 4, i * 4, fmt.Sprintf("Pose %d", i+1)})
		}
		return marks
	case combat.Emerge:
		return []mark{{0, 0, "Hidden"}, {3, 24, "Rising"}, {3 * unitview.MergeDepth, 50, "On ground"}}
	}
	return []mark{{0, 0, s.take.View.Motion.String()}}
}

func (s *Stage) phase(tick int) string {
	if s.take.Scene == Combat && s.take.Preview.Name == "" && s.take.View.Motion == combat.Walk {
		tick %= 24
	}
	for _, m := range slices.Backward(s.marks) {
		if tick >= m.start {
			return m.name
		}
	}
	return ""
}
