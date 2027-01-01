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

func TestClassicActionMenu(t *testing.T) {
	cache := retailAudience(t)
	options := dialogue.ReadPrompts(cache.Base).Options()
	for _, row := range [][5]string{options.Main, options.Treaties, {options.BreakAlliance, options.BreakPact, options.Threaten, options.Cancel, options.Spells}} {
		for _, label := range row {
			if choiceArt(label) == nil {
				t.Fatal("missing icon for", label)
			}
		}
	}
	for _, tc := range []struct {
		kind   data.TreatyType
		active int
	}{
		{data.TreatyNone, -1}, {data.TreatyPact, 0}, {data.TreatyAlliance, 1},
	} {
		n := bargaining()
		n.opinion.Treaty, n.mirror.Treaty = tc.kind, tc.kind
		m := testAudience(t, n)
		m.open(cache, nil, 1405, nil)
		m.UI.LeftClick()
		for i, label := range options.Main {
			if m.Items[i].Text != label {
				t.Fatal("wrong main menu item", i)
			}
		}
		click := func(i int) { e := m.Elements[i]; e.LeftClick(e) }
		click(1)
		for i, label := range []string{options.BreakPact, options.BreakAlliance, options.Threaten, options.Cancel} {
			if m.Items[i].Text != label {
				t.Fatal("wrong action", i)
			}
			if i < 2 && i != tc.active {
				click(i)
				if len(m.Items) != 4 {
					t.Fatal("inactive treaty action opened confirmation", tc)
				}
			}
		}
		click(2)
		click(1)
		if n.opinion.Threats != 0 || n.opinion.Treaty != tc.kind || len(m.Items) != 4 {
			t.Fatal("cancelled threat took effect")
		}
		if tc.active >= 0 {
			click(tc.active)
			if len(m.Items) != 2 || n.opinion.Treaty != tc.kind {
				t.Fatal("premature treaty break")
			}
			click(0)
			if m.UI.LeftClick == nil || n.opinion.Treaty != data.TreatyNone || n.opinion.Dialogue.BrokenTreaty != tc.kind {
				t.Fatal("no reply to treaty break")
			}
		}
	}
}

func TestLeavingPressureCanEndAudience(t *testing.T) {
	for _, start := range []int{-1, 0} {
		for _, escape := range []bool{false, true} {
			n := bargaining()
			r := n.opinion
			r.Treaty, n.mirror.Treaty = data.TreatyPact, data.TreatyPact
			r.TreatyInterest, r.TradeInterest, r.PeaceInterest = 20, start, 10
			m := testAudience(t, n)
			m.prompts = dialogue.ReadPrompts(nil)
			m.pressure()
			m.Items[2].Action() // inspect the demand
			m.Items[1].Action() // back to the pressure menu
			if r.TradeInterest != start || r.Threats != 0 || len(m.Items) != 4 {
				t.Fatal("going back from confirmation spent interest")
			}
			if escape {
				button := m.Elements[3]
				button.Escape(button)
			} else {
				m.Items[3].Action()
			}
			if r.TreatyInterest != -80 || r.TradeInterest != start-100 || r.PeaceInterest != -90 || r.Threats != 0 || r.Treaty != data.TreatyPact {
				t.Fatalf("wrong cancellation cost, escape=%t: %+v", escape, r)
			}
			if start == 0 {
				if m.Title != m.prompts.Main || len(m.Items) != 5 {
					t.Fatal("dismissed at exactly -100")
				}
			} else if m.Title != m.line(dialogue.Message{Group: dialogue.Dismiss}).Text || m.UI.LeftClick == nil || len(m.Items) != 0 {
				t.Fatal("missing dismissal below -100")
			}
		}
	}
}
