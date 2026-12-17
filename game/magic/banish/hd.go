package banish

import (
	"fmt"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/audio"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/music"
	playerlib "github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

// Outcome must be determined before the loser's surviving towns change hands.
type Outcome int

const (
	Exiled Outcome = iota
	FinalCity
	RealmDissolved
)

func (s Encounter) report() (string, string) {
	name := s.Loser
	switch s.Result {
	case FinalCity:
		if s.HumanLoss {
			return "Defeat", "Your last city has fallen."
		}
		return name + " has fallen", "The last city of this realm has fallen."
	case RealmDissolved:
		return name + " cannot return", "The remaining settlements are now independent."
	}
	if s.HumanLoss {
		return "Banished", "Cast the Spell of Return to establish a new fortress."
	}
	return name + " is banished", "A new fortress may yet rise through the Spell of Return."
}

// Encounter is a snapshot. The cinematic and the studio need no live
// player state while towns, banners and spell ownership are changing.
type Encounter struct {
	Winner, Loser      string
	Attacker, Defender data.WizardBase
	Raiders, HumanLoss bool
	Result             Outcome
}

func (s Encounter) headline() string {
	if s.Raiders {
		if s.Result == FinalCity {
			return "Raiders destroy " + s.Loser
		}
		return "Raiders destroy " + s.Loser + "’s fortress"
	}
	verb := "defeats"
	if s.Result == Exiled {
		verb = "banishes"
	}
	return fmt.Sprintf("%s %s %s", s.Winner, verb, s.Loser)
}

func Score(humanLoss bool) music.Song {
	if humanLoss {
		return music.SongYouLose
	}
	return music.SongYouWin
}

func (s Encounter) Scream() int {
	if s.Raiders {
		return -1
	}
	switch s.Defender {
	case data.WizardSharee, data.WizardFreya, data.WizardAriel, data.WizardKali:
		return 34
	}
	return 35
}

// Three lead-in frames followed by stages 0..30 of CONQUEST.
// Release_Time(5) is capped to four 18.2 Hz timer ticks in the original.
const (
	Approach  = 53  // stage 1
	Charge    = 132 // stage 7
	Strike    = 185 // stage 11
	Ascend    = 290 // stage 19
	Aftermath = 343 // stage 23
	Duration  = 448
	// Leave headroom when the high notes coincide with the voice.
	VoiceGain = .82
)

func showExile(cache *lbx.LbxCache, attacker, defender *playerlib.Player, outcome Outcome) (func(coroutine.YieldFunc) error, func(*ebiten.Image)) {
	e := Encounter{
		Winner: attacker.Wizard.Name, Loser: defender.Wizard.Name,
		Attacker: attacker.Wizard.Base, Defender: defender.Wizard.Base,
		Raiders: attacker.IsNeutral(), HumanLoss: defender.IsHuman(), Result: outcome,
	}
	var scene Scene
	if err := scene.Prepare(e); err != nil {
		log.Print(err)
	}
	tick := 0
	return func(yield coroutine.YieldFunc) error {
		defer scene.Close()
		var shout func()
		if sound := e.Scream(); sound >= 0 && cache != nil {
			if voice, err := audio.LoadSound(cache, sound); err == nil && voice != nil {
				voice.SetVolume(VoiceGain)
				shout = voice.Play
				defer voice.Close()
			}
		}
		for tick = 0; tick < Duration; tick++ {
			if tick == Strike && shout != nil {
				shout()
			}
			if err := yield(); err != nil {
				return err
			}
			if inputmanager.DismissNotice() {
				break
			}
		}
		return nil
	}, func(dst *ebiten.Image) { scene.Draw(dst, tick) }
}
