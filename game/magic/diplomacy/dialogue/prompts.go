package dialogue

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"strings"
)

// The 1.31 executable holds menu headings, offer fragments and options
// outside DIPLOMSG. The app bundles only the verified text ranges.
type Prompts struct {
	Main, Treaty, Actions, WarTarget, AllyTarget string
	Tribute, Learn, Pay, Receive                 string
	request, incentive                           [2][2]string
	spell, gold                                  string
	options                                      Options
}

// Options preserves the DOS order, including disabled treaty actions.
type Options struct {
	Main, Treaties                             [5]string
	BreakPact, BreakAlliance, Threaten, Cancel string
	Spells, Accept, Reject, Agree              string
}

func (p Prompts) Options() Options {
	if p.options.Main[0] != "" {
		return p.options
	}
	return Options{
		Main:      [5]string{"Propose Treaty", "Threaten/Break Treaty", "Offer Tribute", "Exchange spells", "Good Bye"},
		Treaties:  [5]string{"Wizard Pact", "Alliance", "Peace Treaty", "Declare war on another wizard", "Break another alliance"},
		BreakPact: "End pact", BreakAlliance: "End alliance", Threaten: "Demand tribute", Cancel: "Back",
		Spells: "Spells", Accept: "Accept", Reject: "Decline", Agree: "Accept",
	}
}

func readOptions(raw []byte) Options {
	const digest = "2c43ce32abba46bf9b2e675d5db7b1cd9abb83310e1db193a0a5605d78c50b96"
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != digest {
		return Options{}
	}
	s := strings.Split(string(raw), "\x00")
	for i := range s {
		s[i] = strings.TrimPrefix(s[i], "[ ")
	}
	return Options{
		Main: [5]string(s[:5]), Treaties: [5]string(s[5:10]),
		Cancel: s[10], BreakPact: s[11], BreakAlliance: s[12], Threaten: s[13],
		Spells: s[16], Accept: s[20], Reject: s[21], Agree: s[22],
	}
}

func ReadPrompts(base fs.FS) Prompts {
	if base != nil {
		entries, _ := fs.ReadDir(base, ".")
		for _, entry := range entries {
			name := strings.ToUpper(entry.Name())
			if name != "DIPLO131.DAT" && name != "WIZARDS.EXE" {
				continue
			}
			buf, err := fs.ReadFile(base, entry.Name())
			if err != nil {
				continue
			}
			var options Options
			if name == "WIZARDS.EXE" {
				if len(buf) < 0x2e47c {
					continue
				}
				options = readOptions(bytes.Join([][]byte{buf[0x2e146:0x2e256], buf[0x2e3bc:0x2e3fc]}, nil))
				buf = bytes.Join([][]byte{buf[0x2e256:0x2e339], buf[0x2e360:0x2e3bc], buf[0x2e3fc:0x2e47c]}, nil)
			} else if len(buf) > 447 {
				// The first version of the local file ended after the prompts.
				options = readOptions(buf[447:])
				buf = buf[:447]
			}
			const digest = "ebd50c9fc7da1354d71b00b6147811ede0ceca37fc427ee31dfd88ff5bbea190"
			if fmt.Sprintf("%x", sha256.Sum256(buf)) != digest {
				continue
			}
			s := strings.Split(string(buf), "\x00")
			return Prompts{
				options: options,
				Main:    s[0], Treaty: strings.TrimSpace(s[1]), Actions: strings.TrimSpace(s[2]),
				spell: s[3], gold: s[4], WarTarget: s[6], AllyTarget: s[7],
				request: [2][2]string{{s[8], s[9]}, {s[10], s[11]}},
				Tribute: s[12], Learn: s[13], Pay: s[14], Receive: s[15],
				incentive: [2][2]string{{s[16], s[18] + "?"}, {s[17], "?"}},
			}
		}
	}
	// LBX-only installations still have the complete archive dialogue.
	return Prompts{
		Main: "How may I serve you?", Treaty: "Which treaty do you propose?", Actions: "What do you intend to do?",
		WarTarget: "Which wizard?", AllyTarget: "Which wizard?", Tribute: "What do you offer as tribute?",
		Learn: "Which spell do you wish to learn?", Pay: "What will you teach me?", Receive: "Choose a spell to receive.",
	}
}

func (p Prompts) Request(gold int, spell string, roll func(int) int) string {
	return p.RequestLine(gold, spell, roll).Text
}

func (p Prompts) RequestLine(gold int, spell string, roll func(int) int) Line {
	if p.request[0][0] == "" {
		if spell != "" {
			return Line{Text: "I will agree if you teach me " + spell + "."}
		}
		return Line{Text: fmt.Sprintf("I will agree for %d gold.", gold)}
	}
	return p.offer("request", p.request, gold, spell, roll(2))
}

func (p Prompts) Incentive(gold int, spell string, roll func(int) int) string {
	return p.IncentiveLine(gold, spell, roll).Text
}

func (p Prompts) IncentiveLine(gold int, spell string, roll func(int) int) Line {
	if p.incentive[0][0] == "" {
		if spell != "" {
			return Line{Text: "I will also teach you " + spell + "."}
		}
		return Line{Text: fmt.Sprintf("What if I include %d gold?", gold)}
	}
	return p.offer("incentive", p.incentive, gold, spell, roll(2))
}

func (p Prompts) offer(kind string, variants [2][2]string, gold int, spell string, index int) Line {
	parts := variants[index]
	what := "gold"
	item := fmt.Sprint(gold) + p.gold
	if spell != "" {
		what = "spell"
		item = spell + p.spell
	}
	return Line{Text: parts[0] + item + parts[1], Cue: fmt.Sprintf("%s-%d-%s", kind, index+1, what)}
}

// Only headings from the verified executable have matching voice takes.
// Player choices and remaster confirmation dialogs never reach this method.
func (p Prompts) Heading(text string) Line {
	line := Line{Text: text}
	if p.spell == "" {
		return line
	}
	switch text {
	case p.Main:
		line.Cue = "main"
	case p.Treaty:
		line.Cue = "treaty"
	case p.Actions:
		line.Cue = "actions"
	case p.WarTarget:
		line.Cue = "war-target"
	case p.AllyTarget:
		line.Cue = "ally-target"
	case p.Tribute:
		line.Cue = "tribute"
	case p.Learn:
		line.Cue = "learn"
	case p.Pay:
		line.Cue = "pay"
	case p.Receive:
		line.Cue = "receive"
	}
	return line
}
