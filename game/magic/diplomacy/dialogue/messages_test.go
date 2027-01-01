package dialogue

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func table(rows, size int) []byte {
	b := make([]byte, 4+rows*size)
	binary.LittleEndian.PutUint16(b, uint16(rows))
	binary.LittleEndian.PutUint16(b[2:], uint16(size))
	return b
}

func TestMessageTables(t *testing.T) {
	header, lines := table(groups, 6), table(groups*variants, width)
	const index = int(Warm)
	header[4+6*index+4] = 3
	for i, s := range []string{"\x81 / \x80", "\x90", "\x8e \x8d"} {
		copy(lines[4+width*(index*variants+i):], s)
	}
	cache := lbx.MakeCacheFromLbxFiles(map[string]*lbx.LbxFile{"diplomsg.lbx": {Data: [][]byte{header, lines}}})
	db, err := Read(cache)
	if err != nil {
		t.Fatal(err)
	}
	m := Message{Group: Warm, Subject: "Archer"}
	c := Context{Player: "Λ", Speaker: "Béa", Year: 1422}
	c.Wizards = 2
	pages := db.Variants(m, c)
	if len(pages) != 3 || pages[2].Text != "an Archer" || !strings.HasPrefix(pages[2].Cue, "42.03-") ||
		!pages[0].NamesSpeaker || !pages[0].AddressesPlayer || len((Archive{}).Variants(m, c)) != 0 {
		t.Fatalf("archive order or cue lost: %+v", pages)
	}
	for n, expected := range map[int][]string{
		2: {"Béa / Λ", "Béa / Λ", "1422"},
		3: {"Béa / Λ", "1422", "an Archer"},
	} {
		c.Wizards = n
		for i, want := range expected {
			if got := db.Text(m, c, func(count int) int {
				if count != 3 {
					t.Fatal(count)
				}
				return i
			}); got != want {
				t.Fatalf("wizards %d roll %d: %q", n, i, got)
			}
		}
	}
	if (Archive{}).Text(m, c, nil) != "" || db.Text(Message{Group: 74}, c, nil) != "" {
		t.Fatal("no archive or invalid message number")
	}
	header[4+6*index+4] = 16
	if db.Text(m, c, nil) != "" {
		t.Fatal("read past last slot")
	}
	header[4+6*index+4] = 1
	line := lines[4+width*index*variants:][:width]
	for i := range line {
		line[i] = 'a'
	}
	if db.Text(m, c, func(int) int { return 0 }) != "" {
		t.Fatal("unterminated line")
	}
	line[0], line[1] = 0x86, 0
	if db.Text(m, c, func(int) int { return 0 }) != "" {
		t.Fatal("unknown control byte")
	}
	for _, entries := range [][][]byte{nil, {header}, {header[:2], lines}, {header, lines[:len(lines)-1]}, {header, table(1, 200)}} {
		_, err := Read(lbx.MakeCacheFromLbxFiles(map[string]*lbx.LbxFile{"DIPLOMSG.LBX": {Data: entries}}))
		if err == nil {
			t.Fatal("invalid table")
		}
	}
}

func TestRetailMessages(t *testing.T) {
	path := os.Getenv("MOM_DATA")
	if path == "" {
		t.Skip("set MOM_DATA to check all English 1.31 records")
	}
	db, err := Read(lbx.CacheFromPath(path))
	if err != nil {
		t.Fatal(err)
	}
	// Each digest covers all 383 rolls in group/variant order with the
	// substitutions below and one LF per line. Checked against the 1.31
	// formatter at 0x682D9, including the shifted draw in a two-wizard game.
	for wizards, digest := range map[int]string{
		5: "0a7f3f1bf569dea0fe1de0c54e01448fb8d8f5871134933fdee5bec7776f639f",
		2: "2f66ce28da5090fe9cd9683c2843bc277f8723fb6178ef155c54e11216f0003a",
	} {
		c := Context{Player: "Ada", Speaker: "Rival", Year: 1413, Wizards: wizards, Treaty: data.TreatyAlliance, BrokenTreaty: data.TreatyPact}
		h := sha256.New()
		total := 0
		for group := Group(1); group < groups; group++ {
			m := Message{Group: group, Subject: "Opal", City: "Haven", CitySize: "Town", Gold: 125}
			for i := 0; i < db.count(group); i++ {
				text := db.Text(m, c, func(int) int { return i })
				if text == "" {
					t.Fatalf("empty group %d variant %d", group, i)
				}
				fmt.Fprintln(h, text)
				total++
			}
		}
		if total != 383 || fmt.Sprintf("%x", h.Sum(nil)) != digest {
			t.Fatalf("unexpected English archive expansion (%d wizards, %d lines, %x)", wizards, total, h.Sum(nil))
		}
	}
}

func TestTakeFollowsTheDisplayedRoll(t *testing.T) {
	db := Archive{headers: make([]byte, groups*6), records: make([]byte, groups*variants*width)}
	db.headers[int(Warm)*6+4] = 2
	start := int(Warm) * variants * width
	copy(db.records[start:], "\x81 to \x80")
	copy(db.records[start+width:], "Other")
	get := func(wizards int, name string) Line {
		count := 0
		line := db.Choose(Message{Group: Warm}, Context{Wizards: wizards, Player: name, Speaker: "A"}, func(n int) int {
			count++
			return n - 1
		})
		if count != 1 {
			t.Fatalf("%d rolls for a single page", count)
		}
		return line
	}
	a, b := get(2, "Ada"), get(3, "Ada")
	if a.Text != "A to Ada" || !a.AddressesPlayer || !a.NamesSpeaker || !strings.HasPrefix(a.Cue, "42.01-") ||
		b.Text != "Other" || b.AddressesPlayer || b.NamesSpeaker || !strings.HasPrefix(b.Cue, "42.02-") {
		t.Fatalf("shifted and unshifted lines: %+v, %+v", a, b)
	}
	if get(2, "Bea").Cue != a.Cue || get(2, "") != (Line{}) {
		t.Fatal("substitution changed the recording key or left a stale key on failure")
	}
	db.records[start+1] = '!'
	if get(2, "Ada").Cue == a.Cue {
		t.Fatal("a modified script kept the old take")
	}
}

func TestSpokenOffers(t *testing.T) {
	p := Prompts{Main: "Choose", gold: " coins", spell: " charm",
		request:   [2][2]string{{"Give ", "."}, {"Send ", "!"}},
		incentive: [2][2]string{{"I add ", "."}, {"I offer ", "."}}}
	if p.Heading(p.Main).Cue != "main" || p.Heading("Confirm").Cue != "" || ReadPrompts(nil).Heading("Choose").Cue != "" {
		t.Fatal("voiced an unrelated prompt")
	}
	rolls := 0
	roll := func(int) int { rolls++; return 1 }
	a, b := p.RequestLine(10, "", roll), p.IncentiveLine(0, "Pearl", roll)
	if rolls != 2 || a.Text != "Send 10 coins!" || a.Cue != "request-2-gold" || b.Text != "I offer Pearl charm." || b.Cue != "incentive-2-spell" {
		t.Fatalf("%d rolls: %+v, %+v", rolls, a, b)
	}
}

func TestPromptSource(t *testing.T) {
	bad := fstest.MapFS{"DIPLO131.DAT": {Data: make([]byte, 447)}, "wizards.exe": {Data: []byte("short")}}
	if ReadPrompts(bad) != ReadPrompts(nil) {
		t.Fatal("unrecognized prompt edition")
	}
	path := os.Getenv("MOM_DATA")
	if path == "" {
		t.Skip("set MOM_DATA to compare packaged prompts")
	}
	p := ReadPrompts(os.DirFS(path))
	if p == ReadPrompts(nil) {
		t.Skip("LBX-only installation")
	}
	labels := p.Options()
	if labels == (Prompts{}).Options() || labels.Main[0] == labels.Treaties[0] || labels.BreakPact == labels.BreakAlliance {
		t.Fatal("missing original choices")
	}
	for _, list := range [][]string{labels.Main[:], labels.Treaties[:], {labels.Cancel, labels.BreakPact, labels.BreakAlliance, labels.Threaten, labels.Spells, labels.Accept, labels.Reject, labels.Agree}} {
		for _, option := range list {
			if option == "" || strings.HasPrefix(option, "[") {
				t.Fatal("invalid option", option)
			}
		}
	}
	for _, item := range []string{p.Main, p.Treaty, p.Actions, p.WarTarget, p.AllyTarget, p.Tribute, p.Learn, p.Pay, p.Receive} {
		if item == "" {
			t.Fatal("missing prompt")
		}
	}
	for _, fn := range []func(int, string, func(int) int) string{p.Request, p.Incentive} {
		first := func(int) int { return 0 }
		second := func(int) int { return 1 }
		a, b := fn(725, "", first), fn(725, "", second)
		if a == b || !strings.Contains(a, "725") || !strings.Contains(b, "725") || !strings.Contains(fn(0, "Opal", second), "Opal") {
			t.Fatal("counteroffer substitution")
		}
	}
}
