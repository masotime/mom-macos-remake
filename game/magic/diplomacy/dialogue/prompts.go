package dialogue

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"strings"
)

// Prompts are the menu headings and offer fragments outside DIPLOMSG.
// macos/build.py copies only these three verified ranges into the app.
type Prompts struct {
	Main, Treaty, Actions, WarTarget, AllyTarget string
	Tribute, Learn, Pay, Receive                 string
	request, incentive                           [2][2]string
	spell, gold                                  string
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
			if name == "WIZARDS.EXE" {
				if len(buf) < 0x2e47c {
					continue
				}
				buf = bytes.Join([][]byte{buf[0x2e256:0x2e339], buf[0x2e360:0x2e3bc], buf[0x2e3fc:0x2e47c]}, nil)
			}
			const digest = "ebd50c9fc7da1354d71b00b6147811ede0ceca37fc427ee31dfd88ff5bbea190"
			if fmt.Sprintf("%x", sha256.Sum256(buf)) != digest {
				continue
			}
			s := strings.Split(string(buf), "\x00")
			return Prompts{
				Main: s[0], Treaty: strings.TrimSpace(s[1]), Actions: strings.TrimSpace(s[2]),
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
	if p.request[0][0] == "" {
		if spell != "" {
			return "I will agree if you teach me this spell."
		}
		return "I will agree on one condition."
	}
	return p.offer(p.request[roll(2)], gold, spell)
}

func (p Prompts) Incentive(gold int, spell string, roll func(int) int) string {
	if p.incentive[0][0] == "" {
		if spell != "" {
			return "I will also teach you " + spell + "."
		}
		return fmt.Sprintf("What if I include %d gold?", gold)
	}
	return p.offer(p.incentive[roll(2)], gold, spell)
}

func (p Prompts) offer(parts [2]string, gold int, spell string) string {
	item := fmt.Sprint(gold) + p.gold
	if spell != "" {
		item = spell + p.spell
	}
	return parts[0] + item + parts[1]
}
