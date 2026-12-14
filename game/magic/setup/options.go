package setup

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
)

func defaultGameSettings() NewGameSettings {
	return NewGameSettings{Difficulty: data.DifficultyIntro, Opponents: 3, LandSize: 1, Magic: data.MagicSettingNormal}
}

// Keep the display, keyboard order and preference validation in agreement.
// In particular, opponents are one-based and Impossible follows Extreme.
type gameOption struct {
	key, caption string
	choices      []string
	index        func(*NewGameSettings) int
	selectIndex  func(*NewGameSettings, int)
}

var campaignOptions = [...]gameOption{
	{"difficulty", "Difficulty", []string{"Intro", "Easy", "Average", "Hard", "Extreme", "Impossible"},
		func(s *NewGameSettings) int { return int(s.Difficulty) },
		func(s *NewGameSettings, i int) { s.Difficulty = data.DifficultySetting(i) }},
	{"opponents", "Opponents", []string{"One", "Two", "Three", "Four"},
		func(s *NewGameSettings) int { return s.Opponents - 1 },
		func(s *NewGameSettings, i int) { s.Opponents = i + 1 }},
	{"landSize", "Land size", []string{"Small", "Medium", "Large"},
		func(s *NewGameSettings) int { return s.LandSize },
		func(s *NewGameSettings, i int) { s.LandSize = i }},
	{"magic", "Magic", []string{"Weak", "Normal", "Powerful"},
		func(s *NewGameSettings) int { return int(s.Magic) },
		func(s *NewGameSettings, i int) { s.Magic = data.MagicSetting(i) }},
}

func (o gameOption) name(s *NewGameSettings) string {
	i := o.index(s)
	if i < 0 || i >= len(o.choices) {
		return ""
	}
	return o.choices[i]
}

func (o gameOption) next(s *NewGameSettings) {
	o.selectIndex(s, (o.index(s)+1)%len(o.choices))
}

// Only Game Options are preferences. Do not serialize the wizard, the raider
// override or the settings of a loaded game. Unknown choices keep their defaults.
func ReadGameOptions(dir string) (NewGameSettings, error) {
	s := defaultGameSettings()
	b, err := os.ReadFile(filepath.Join(dir, "NewGame.json"))
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	var saved map[string]any
	if err := json.Unmarshal(b, &saved); err != nil {
		return s, err
	}
	for _, o := range campaignOptions {
		value, _ := saved[o.key].(string)
		if i := slices.Index(o.choices, value); i >= 0 {
			o.selectIndex(&s, i)
		}
	}
	return s, nil
}

func WriteGameOptions(dir string, s NewGameSettings) error {
	saved := make(map[string]string, len(campaignOptions))
	for _, o := range campaignOptions {
		name := o.name(&s)
		if name == "" {
			return fmt.Errorf("invalid %s choice", o.caption)
		}
		saved[o.key] = name
	}
	return writeSetupJSON(dir, "NewGame.json", saved)
}

func writeSetupJSON(dir, name string, saved any) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	// A quit during setup must leave either the old or the new complete file.
	f, err := os.CreateTemp(dir, "."+name+"-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	encoder := json.NewEncoder(f)
	encoder.SetIndent("", "  ")
	err = encoder.Encode(saved)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(dir, name))
}
