package main

import (
	"os"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/music"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestWizardLookup(t *testing.T) {
	e := engine{cast: setup.DefaultWizardSlots()}
	for _, i := range []string{"SSS'RA", "Sss’ra"} {
		if n := e.lookup(i); n < 0 || e.cast[n].Base != data.WizardSssra {
			t.Fatalf("unknown stock name %s", i)
		}
	}
	if e.lookup("Traveller") >= 0 {
		t.Fatal("recognized a custom name")
	}
}

// Exercise the real scene constructor without opening windows or playing music.
func TestLocalAudiences(t *testing.T) {
	path := os.Getenv("MOM_DATA")
	if path == "" {
		t.Skip("set MOM_DATA to a Classic installation")
	}
	old := scale.HD
	scale.HD = true
	defer func() { scale.HD = old }()
	e, err := newEngine(lbx.CacheFromPath(path), "Freya", "Traveller")
	if err != nil {
		t.Fatal(err)
	}
	defer e.score.Stop()
	if len(e.cast) != 14 || e.cast[e.index].Base != data.WizardFreya || e.lookup(e.alternate) < 0 {
		t.Fatal("wrong cast, selection or alternate name")
	}
	for _, name := range []string{e.name, e.alternate} {
		e.name = name
		songs := map[music.Song]bool{}
		for i, actor := range e.cast {
			e.index = i
			logic, song := e.audience()
			if logic == nil || e.draw == nil || song == music.SongNone || songs[song] {
				t.Fatalf("invalid audience for %s with %s", name, actor.Name)
			}
			songs[song] = true
		}
	}
}
