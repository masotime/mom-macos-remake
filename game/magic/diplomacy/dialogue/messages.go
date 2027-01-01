// Package dialogue reads Classic wizard messages. Message numbers are also
// stored in diplomacy records, so keep them independent of the audience UI.
package dialogue

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

// Group is a DIPLOMSG.LBX index. Gaps are intentional. The archive contains
// additional sets of lines for which 1.31 has no ordinary event.
type Group uint8

const (
	Thanks         Group = 1
	Bounty         Group = 2
	Broken         Group = 5
	Army           Group = 7
	Attack         Group = 8
	CityAttack     Group = 9
	Mastery        Group = 10
	Enchantment    Group = 12
	CitySpell      Group = 13
	Expansion      Group = 14
	Introduction   Group = 15 // add the zero-based DOS personality
	Withdraw       Group = 30
	War            Group = 39
	Whim           Group = 40
	EndOfPeace     Group = 41
	Warm           Group = 42
	Grudging       Group = 43
	Refused        Group = 44
	OfferPact      Group = 45
	OfferAlliance  Group = 46
	DemandBreak    Group = 47
	OfferTrade     Group = 48
	OfferPeace     Group = 49
	AcceptPact     Group = 51
	AcceptAlliance Group = 52
	AcceptPeace    Group = 53
	RememberGift   Group = 54
	DropAlly       Group = 55
	JoinWar        Group = 56
	Reject         Group = 57
	Distrust       Group = 58
	Defy           Group = 67
	PayGold        Group = 69
	TeachSpell     Group = 70
	Dismiss        Group = 71
	NoTrade        Group = 72
	NearCity       Group = 73
)

// Message keeps the event details, never the selected line. Each group
// uses at most one subject (a spell, unit or third wizard). Snapshot names
// when an incident happens, since a city or unit may already be gone by
// the time the message is delivered.
type Message struct {
	Group    Group
	Subject  string `json:",omitempty"`
	City     string `json:",omitempty"`
	CitySize string `json:",omitempty"`
	Gold     int    `json:",omitempty"`
}

type Context struct {
	Player, Speaker      string
	Year, Wizards        int
	Treaty, BrokenTreaty data.TreatyType
}

const (
	groups   = 74
	variants = 15
	width    = 200
)

// Archive borrows the two entries from the game's LBX cache.
type Archive struct {
	headers, records []byte
}

func Read(cache *lbx.LbxCache) (Archive, error) {
	file, err := cache.GetLbxFile("diplomsg.lbx")
	if err != nil {
		return Archive{}, err
	}
	table := func(entry, n, size int) ([]byte, error) {
		b, err := file.RawData(entry)
		if err != nil || len(b) < 4+n*size || int(binary.LittleEndian.Uint16(b)) != n || int(binary.LittleEndian.Uint16(b[2:])) != size {
			return nil, fmt.Errorf("invalid DIPLOMSG table %d", entry)
		}
		return b[4 : 4+n*size], nil
	}
	headers, err := table(0, groups, 6)
	if err != nil {
		return Archive{}, err
	}
	records, err := table(1, groups*variants, width)
	if err != nil {
		return Archive{}, err
	}
	return Archive{headers, records}, nil
}

func (a Archive) count(group Group) int {
	if group == 0 || group >= groups || a.headers == nil {
		return 0
	}
	// The first two words are music and portrait indices.
	count := int(binary.LittleEndian.Uint16(a.headers[int(group)*6+4:]))
	if count > variants {
		return 0
	}
	return count
}

// Line is one audience page. Cue identifies the unexpanded record so that
// changing a spell, city or player name doesn't change the take. An empty
// cue leaves the page silent (for example, a confirmation by the player).
type Line struct {
	Text            string
	Cue             string
	AddressesPlayer bool
	NamesSpeaker    bool
}

func (a Archive) Text(m Message, c Context, roll func(int) int) string {
	return a.Choose(m, c, roll).Text
}

// Choose rolls once for both the displayed words and the recording.
// Missing text or context asks the caller for its safe fallback.
func (a Archive) Choose(m Message, c Context, roll func(int) int) Line {
	count := a.count(m.Group)
	if count == 0 {
		return Line{}
	}
	index := roll(count)
	// In a two-wizard game 1.31 subtracts two from the one-based
	// die and clamps to zero. The first line gets the extra chance.
	if c.Wizards == 2 {
		index = max(0, index-1)
	}
	return a.line(m, c, index)
}

// Variants returns the pages in archive order, including choices a
// two-wizard game would skip. Empty pages keep their original positions.
func (a Archive) Variants(m Message, c Context) []Line {
	lines := make([]Line, a.count(m.Group))
	for i := range lines {
		lines[i] = a.line(m, c, i)
	}
	return lines
}

func (a Archive) line(m Message, c Context, index int) Line {
	start := (int(m.Group)*variants + index) * width
	record := a.records[start : start+width]
	end := bytes.IndexByte(record, 0)
	if end <= 0 {
		return Line{}
	}
	var out strings.Builder
	out.Grow(end)
	for _, b := range record[:end] {
		if b >= ' ' && b < 127 {
			out.WriteByte(b)
			continue
		}
		value := m.expand(b, c)
		if value == "" {
			return Line{}
		}
		out.WriteString(value)
	}
	// Do not play a stock line over a translation or a modded record
	// that happens to use the same group and variant number.
	record = record[:end]
	sum := sha256.Sum256(record)
	return Line{
		Text:            out.String(),
		Cue:             fmt.Sprintf("%02d.%02d-%x", m.Group, index+1, sum[:8]),
		AddressesPlayer: bytes.IndexByte(record, 0x80) >= 0,
		NamesSpeaker:    bytes.IndexByte(record, 0x81) >= 0,
	}
}

func treatyName(t data.TreatyType) string {
	switch t {
	case data.TreatyAlliance:
		return "Alliance"
	case data.TreatyPact:
		return "Wizard Pact"
	}
	return "treaty"
}

func (m Message) expand(code byte, c Context) string {
	switch code {
	case 0x80:
		return c.Player
	case 0x81:
		return c.Speaker
	case 0x82, 0x85, 0x87, 0x92, 0x93: // third wizard
		return m.Subject
	case 0x83:
		return m.City
	case 0x84:
		return m.CitySize
	case 0x88, 0x94:
		return strconv.Itoa(m.Gold)
	case 0x89, 0x8c, 0x91: // requested, offending or offered spell
		return m.Subject
	case 0x8a:
		return strconv.Itoa(m.Gold) + " gold"
	case 0x8b:
		return treatyName(c.BrokenTreaty)
	case 0x8d:
		return m.Subject
	case 0x8e:
		if len(m.Subject) > 0 && strings.IndexByte("aeiouAEIOU", m.Subject[0]) >= 0 {
			return "an"
		}
		return "a"
	case 0x8f:
		return treatyName(c.Treaty)
	case 0x90:
		return strconv.Itoa(c.Year)
	}
	return ""
}
