package studio

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/audio"
	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/game"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func classic(t *testing.T) *lbx.LbxCache {
	t.Helper()
	path := os.Getenv("MOM_DATA")
	if path == "" {
		t.Skip("set MOM_DATA to exercise local spells and audio")
	}
	c := lbx.CacheFromPath(path)
	if c == nil {
		t.Fatal("missing classic data")
	}
	return c
}

func TestAllDiscoveries(t *testing.T) {
	s, e := newStage(classic(t), Discovery)
	if e != nil {
		t.Fatal(e)
	}
	defer s.closeScene()
	if len(s.wizards) != 14 || len(s.spells.Spells) != 214 {
		t.Fatal("incomplete cast or spell list")
	}
	if s.book.Turns() != 2 || s.take.Spell.Name != "Summoning Circle" || s.familiar != data.LifeMagic {
		t.Fatal("opening take")
	}
	pool, _, choices := sampleBook(s.spells, s.take.Spell)
	pages := spellbook.StudyPages(pool, choices, s.take.Spell, true, researchRate, &reader{&player.Player{Wizard: s.wizard}})
	if len(pages) < 4 || len(pages[3].Spells.Spells) != 4 || pages[3].Spells.Spells[3].Name != "Summoning Circle" {
		t.Fatal("reference discovery must be on the lower right")
	}
	for i, x := range s.spells.Spells {
		a := s.take
		a.Wizard = s.wizards[i%len(s.wizards)].Base
		a.Familiar = data.MagicType(i % 6)
		a.Spell = x
		for _, a.Treasure = range []bool{true, false} {
			if err := s.SetTake(a); err != nil {
				t.Fatal(err)
			}
			if s.book.Duration() == 0 || a.Treasure != (s.book.Turns() == 0) || s.Duration() < game.DiscoveryTicks+100 {
				t.Fatalf("%s (%d), turns %d", x.Name, i, s.book.Turns())
			}
			if a.Treasure == (s.phase(s.Duration()-1) == "Research") {
				t.Fatal("wrong destination")
			}
		}
	}
	for r := data.LifeMagic; r <= data.ArcaneMagic; r++ {
		for rank := spellbook.SpellRarityCommon; rank <= spellbook.SpellRarityVeryRare; rank++ {
			if len(s.spellsFor(r, rank)) == 0 {
				t.Fatal(r, rank)
			}
		}
	}
}

func TestSurvivorsAndActions(t *testing.T) {
	s := &Stage{}
	a := Take{Scene: Combat, Actor: units.Longbowmen, Target: units.GuardianSpirit}
	defer s.closeScene()
	for _, u := range units.AllUnits {
		a.View.Motion = combat.Shoot
		chooseActor(&a, u)
		if a.View.Figures != u.GetVisibleCount() || (a.View.Motion == combat.Shoot) != (u.RangedAttackPower > 0) {
			t.Fatal(u.Name)
		}
		if err := s.SetTake(a); err != nil {
			t.Fatal(err)
		}
		fields := s.fields()
		for _, f := range fields {
			if f.selected < 0 || f.selected >= len(f.items) {
				t.Fatal(f.label)
			}
			if f.label == "Action" && f.items[f.selected].title != a.View.Motion.String() {
				t.Fatal(f.label)
			}
		}
	}
}

func TestSoundtrack(t *testing.T) {
	c := classic(t)
	for _, kind := range []Scene{Discovery, Outpost, Combat} {
		s, e := newStage(c, kind)
		if e != nil {
			t.Fatal(e)
		}
		buf, e := s.Soundtrack()
		if e != nil || len(buf) != s.Duration()*frameBytes {
			t.Fatal(kind, e, len(buf))
		}
		start := 0
		if kind == Combat {
			start = 19 * frameBytes
		}
		if !silent(buf[:start]) || silent(buf[start:start+6*frameBytes]) {
			t.Fatalf("cue timing %d", kind)
		}
		s.closeScene()
	}
}
func silent(buf []byte) bool {
	for _, b := range buf {
		if b != 0 {
			return false
		}
	}
	return true
}

func TestRangedSoundtracks(t *testing.T) {
	s, err := newStage(classic(t), Combat)
	if err != nil {
		t.Fatal(err)
	}
	defer s.closeScene()
	sounds, err := s.cache.GetLbxFile(audio.SoundLbxPath)
	if err != nil {
		t.Fatal(err)
	}
	tracks := map[units.Missile][]byte{}
	for _, u := range units.AllUnits {
		if u.RangedAttackPower <= 0 {
			continue
		}
		take := s.take
		take.View.Motion = combat.Shoot
		chooseActor(&take, u)
		if err := s.SetTake(take); err != nil {
			t.Fatal(u.Name, err)
		}
		sound, err := s.Soundtrack()
		release := 19 * frameBytes
		if err != nil || len(sound) != s.Duration()*frameBytes || !silent(sound[:release]) || silent(sound[release:]) {
			t.Fatalf("%s release timing or sound: %d bytes, %v", u.Name, len(sound), err)
		}
		if _, checked := tracks[u.Missile]; !checked {
			pcm, err := audio.SoundPCM(sounds, u.Missile.SoundIndex())
			if err != nil {
				t.Fatal(err)
			}
			end := release + 2*len(pcm) // s16 converted to f32
			if end > len(sound) || !silent(sound[end:]) {
				t.Fatalf("%s cue ends at byte %d in %d bytes", u.Name, end, len(sound))
			}
			for i := 0; i < len(pcm); i += 2 {
				want := float32(int16(binary.LittleEndian.Uint16(pcm[i:]))) / 32768
				got := math.Float32frombits(binary.LittleEndian.Uint32(sound[release+2*i:]))
				if want != got {
					t.Fatalf("%s changed its release sample at byte %d", u.Name, i)
				}
			}
		}
		for shot, prev := range tracks {
			if bytes.Equal(prev, sound) != (shot == u.Missile) {
				t.Fatalf("%s: inconsistent sounds for %v and %v", u.Name, u.Missile, shot)
			}
		}
		tracks[u.Missile] = sound
	}
	if len(tracks) != 11 {
		t.Fatalf("%d distinct cues", len(tracks))
	}
}
