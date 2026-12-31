package diplomacy

import (
	"os"
	"strings"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy/dialogue"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func retailAudience(t *testing.T) *lbx.LbxCache {
	t.Helper()
	path := os.Getenv("MOM_DATA")
	if path == "" {
		t.Skip("set MOM_DATA for archive audience checks")
	}
	return lbx.CacheFromPath(path)
}

func TestSpeechFit(t *testing.T) {
	db, err := dialogue.Read(retailAudience(t))
	if err != nil {
		t.Fatal(err)
	}
	c := dialogue.Context{Player: "Alexander", Speaker: "Hieronymus", Year: 1463, Wizards: 5, Treaty: data.TreatyPact, BrokenTreaty: data.TreatyPact}
	for g := dialogue.Thanks; g <= dialogue.NearCity; g++ {
		msg := dialogue.Message{Group: g, Subject: "Extraordinary Magic", City: "Queen's Harbor", CitySize: "Village", Gold: 30250}
		count := 1
		for i := 0; i < count; i++ {
			text := db.Text(msg, c, func(n int) int { count = n; return i })
			if text == "" {
				continue
			}
			lines, size, step := speechLines(text)
			if step*len(lines) > 50 || size < 7 || strings.Join(strings.Fields(strings.Join(lines, " ")), " ") != strings.Join(strings.Fields(text), " ") {
				t.Fatalf("group %d, line %d: %d rows at %.1f", g, i, len(lines), size)
			}
		}
	}
}

func TestRetailAudience(t *testing.T) {
	cache := retailAudience(t)
	n := bargaining()
	n.you.Wizard.Name, n.rival.Wizard.Name = "Ada", "Rival"
	m := testAudience(t, n)
	exits := 0
	m.exit = func() { exits++ }
	check := func(expected dialogue.Message) {
		t.Helper()
		c := m.context
		c.Treaty, c.BrokenTreaty = n.opinion.Treaty, n.opinion.Dialogue.BrokenTreaty
		count := 1
		for i := 0; i < count; i++ {
			line := m.archive.Text(expected, c, func(n int) int { count = n; return i })
			if m.Title != "" && m.Title == line {
				return
			}
		}
		t.Fatalf("audience did not show group %d", expected.Group)
	}
	next := func() {
		t.Helper()
		if m.UI.LeftClick == nil {
			t.Fatal("no acknowledgement")
		}
		m.UI.LeftClick()
	}
	if !m.open(cache, nil, 1405, nil) {
		t.Fatal("no greeting")
	}
	check(dialogue.Message{Group: dialogue.Warm})
	next()
	if m.Title != m.prompts.Main || m.UI.LeftClick != nil || len(m.Items) != 5 {
		t.Fatal("invalid menu")
	}
	m.Elements[3].LeftClick(m.Elements[3])
	check(dialogue.Message{Group: dialogue.NoTrade})
	next()
	m.treaties()
	m.Items[0].Action()
	check(dialogue.Message{Group: dialogue.Reject})
	next()
	n.you.Gold, n.rival.Gold = 25, 25
	m.main()
	m.Items[2].Action()
	m.Items[0].Action()
	check(dialogue.Message{Group: dialogue.Thanks})
	next()
	if n.you.Gold != 0 || n.rival.Gold != 50 {
		t.Fatal("tribute")
	}
	n.you.Gold = 25
	m.tribute()
	m.Items[2].Action() // two gold amounts, then spells
	check(dialogue.Message{Group: dialogue.Dismiss})
	next()
	if exits != 1 {
		t.Fatal("failed to dismiss after empty spell tribute")
	}
	msg := dialogue.Message{Group: dialogue.CitySpell, City: "Harbor", Subject: "Curse"}
	n.opinion.Dialogue.Pending = msg
	m.open(cache, nil, 1405, nil)
	check(msg)
	next()
	if exits != 2 || n.opinion.Dialogue.Pending != msg {
		t.Fatal("overwrote the incident")
	}
	n.opinion.Dialogue = player.DialogueState{}
	offer := &Envoy{Rival: n.rival, treaty: data.TreatyPact, gold: 25}
	m.open(cache, nil, 1405, offer)
	check(dialogue.Message{Group: dialogue.Warm})
	next()
	check(dialogue.Message{Group: dialogue.OfferPact})
	if !m.prose || len(m.Items) != 2 || m.Elements[0].Rect.Min.Y < 173 {
		t.Fatal("answers obscure the offer")
	}
	m.Items[1].Action()
	if !strings.Contains(m.Title, "25") || n.opinion.Treaty != data.TreatyNone {
		t.Fatal("wrong counteroffer")
	}
	m.Items[0].Action()
	if exits != 3 || n.opinion.Treaty != data.TreatyPact || n.you.Gold != 50 || n.rival.Gold != 50 {
		t.Fatal("wrong incentive payment")
	}
	offer = &Envoy{Rival: n.rival, wanted: spellbook.Spell{Name: "A", Magic: data.ArcaneMagic}, payments: []spellbook.Spell{{Name: "B", Magic: data.ArcaneMagic}}}
	m.open(cache, nil, 1405, offer)
	next()
	check(dialogue.Message{Group: dialogue.OfferTrade, Subject: "A"})
	next()
	if m.Title != m.prompts.Receive || len(m.Items) != 2 {
		t.Fatal("skipped a one-spell offer")
	}
	m.Items[1].Action()
	if exits != 4 {
		t.Fatal("declining did not exit")
	}
}
