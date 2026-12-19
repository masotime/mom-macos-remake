// Package score keeps local standings separate from campaign saves.
package score

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
)

const File = "hall-of-fame.json"

type Entry struct {
	Name, Race string
	Portrait   int
	Difficulty string
	Points     int
}

func (e Entry) Percent() int { return e.Points / 80 }

type Report struct {
	Entry
	Won, Mastery                           bool
	RivalMaster                            string
	Turn, Spells, Citizens, Banished, Fame int
	TimeBonus, MasteryBonus, Factor        int
}

func (r Report) Subtotal() int {
	return r.Spells + r.Citizens/2 + r.Banished*50 + 2*r.Fame + r.TimeBonus + r.MasteryBonus
}

func (r *Report) Calculate(d data.DifficultySetting, fortress bool) {
	r.TimeBonus, r.MasteryBonus = 0, 0
	if r.Won && fortress {
		r.TimeBonus = 2000 - 2*r.Turn
	}
	if r.Mastery {
		r.MasteryBonus = 250
	}
	r.Factor = 100
	switch d {
	case data.DifficultyIntro:
		r.Factor = 50
	case data.DifficultyEasy:
		r.Factor = 75
	case data.DifficultyHard:
		r.Factor = 200
	case data.DifficultyExtreme:
		r.Factor = 250 // HD's extra level
	case data.DifficultyImpossible:
		r.Factor = 300
	}
	r.Points = r.Subtotal() * r.Factor / 100
}

type Hall []Entry

func Read(path string) (Hall, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var h Hall
	if err = json.Unmarshal(raw, &h); err != nil {
		return nil, err
	}
	if len(h) > 10 || !slices.IsSortedFunc(h, func(a, b Entry) int { return b.Points - a.Points }) || (len(h) > 0 && h[len(h)-1].Points <= 0) {
		return nil, errors.New("invalid Hall of Fame standings")
	}
	return h, nil
}

// Only a strictly lower entry can be displaced. Persist with a rename,
// leaving a malformed or unwritable table intact.
func Record(path string, e Entry) (Hall, int, error) {
	h, err := Read(path)
	if err != nil || e.Points <= 0 {
		return h, -1, err
	}
	pos := 0
	for pos < len(h) && h[pos].Points >= e.Points {
		pos++
	}
	if pos == 10 {
		return h, -1, nil
	}
	next := slices.Insert(slices.Clone(h), pos, e)
	next = next[:min(len(next), 10)]
	raw, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return h, -1, err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".hall-of-fame-*")
	if err != nil {
		return h, -1, err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(raw)
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		return h, -1, err
	}
	return next, pos, nil
}
