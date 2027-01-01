package studio

import (
	"fmt"
	"strings"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy/dialogue"
	"github.com/kazzmir/master-of-magic/game/magic/player"
)

// These are browsing filters. They never decide what happens in a campaign.
const (
	greetings = iota
	introductions
	incidents
	incoming
	responses
	pressure
	tribute
	questions
	bargaining
	legacy
	addressed
	allLines
)

var situations = [...]string{
	"Greetings", "First meetings", "Complaints", "Rival offers",
	"Treaty replies", "Threats & war", "Tribute & trade", "Menu prompts",
	"Counteroffers", "Archive only", "Addresses by name", "All lines",
}

type speechPage struct {
	dialogue.Line
	category int
	title    string
}

// Prefer whole words ("war" before "warm"). While typing, fall back to
// prefixes. Keep internal punctuation in numbers and names such as Sss'ra.
func searchLines(items []item, words []string) []int {
	var exact, partial []int
	for i, x := range items {
		tokens := strings.Fields(strings.ToLower(strings.ReplaceAll(x.title+" "+x.detail, "’", "'")))
		complete, valid := true, true
		for _, word := range words {
			word = strings.Trim(word, ".,!?;:\"()")
			full, prefix := false, false
			for _, token := range tokens {
				token = strings.Trim(token, ".,!?;:\"()")
				if token == word {
					full = true
					break
				}
				prefix = prefix || strings.HasPrefix(token, word)
			}
			if !full && !prefix {
				valid = false
				break
			}
			complete = complete && full
		}
		if valid && complete {
			exact = append(exact, i)
		} else if valid {
			partial = append(partial, i)
		}
	}
	if len(exact) > 0 {
		return exact
	}
	return partial
}

func (p speechPage) matches(category int) bool {
	return category == allLines || category == p.category || (category == addressed && p.AddressesPlayer)
}

type speechScript struct {
	archive dialogue.Archive
	prompts dialogue.Prompts
}

// Render the same ordered catalogue for every cast. Only the text and the
// recording change when the user switches who is speaking or addressed.
func (s speechScript) pages(speaker, listener string) []speechPage {
	ctx := dialogue.Context{Speaker: speaker, Player: listener, Year: 1458, Treaty: data.TreatyPact, BrokenTreaty: data.TreatyAlliance}
	// The original has a single subject per page. Choose a third party
	// distinct from the two wizards on stage, even when their roles swap.
	third := ""
	for _, name := range []string{"Raven", "Kali", "Horus"} {
		if name != speaker && !strings.EqualFold(name, listener) {
			third = name
			break
		}
	}
	var pages []speechPage
	for g := dialogue.Group(1); g <= dialogue.NearCity; g++ {
		m := dialogue.Message{Group: g, Subject: third, City: "Haven", CitySize: "Town", Gold: 150}
		switch g {
		case 11, 26, 35, 63:
			m.Subject = "Great Drake"
		case 12, 27, 36, 64:
			m.Subject = "Eternal Night"
		case 13, 28, 37, 65:
			m.Subject = "Famine"
		case 3, dialogue.OfferTrade, dialogue.RememberGift, dialogue.TeachSpell:
			m.Subject = "Flight"
		}
		category, label := groupName(g)
		for i, line := range s.archive.Variants(m, ctx) {
			if line.Text != "" {
				pages = append(pages, speechPage{line, category, fmt.Sprintf("%02d.%02d   %s", g, i+1, label)})
			}
		}
	}
	p := s.prompts
	for _, heading := range []struct{ label, text string }{
		{"Main menu", p.Main}, {"Treaties", p.Treaty}, {"Threats", p.Actions},
		{"War target", p.WarTarget}, {"Alliance target", p.AllyTarget}, {"Tribute", p.Tribute},
		{"Learn a spell", p.Learn}, {"Offer a spell", p.Pay}, {"Receive a spell", p.Receive},
	} {
		if line := p.Heading(heading.text); line.Cue != "" {
			pages = append(pages, speechPage{line, questions, heading.label})
		}
	}
	for i := range 2 {
		roll := func(int) int { return i }
		for _, spell := range []string{"", "Flight"} {
			what := "gold"
			if spell != "" {
				what = "spell"
			}
			if line := p.RequestLine(150, spell, roll); line.Cue != "" {
				pages = append(pages, speechPage{line, bargaining, fmt.Sprintf("Request %d   ·   %s", i+1, what)})
			}
			if line := p.IncentiveLine(150, spell, roll); line.Cue != "" {
				pages = append(pages, speechPage{line, bargaining, fmt.Sprintf("Incentive %d   ·   %s", i+1, what)})
			}
		}
	}
	return pages
}

func groupName(g dialogue.Group) (int, string) {
	if g >= dialogue.Introduction && g < dialogue.Introduction+6 {
		return introductions, (player.Maniacal + player.Personality(g-dialogue.Introduction)).String()
	}
	// Three sets of unused responses follow the original incident order.
	reasons := [...]string{"troops", "attack", "city", "mastery", "summon", "magic", "curse", "expansion"}
	switch {
	case g >= 22 && g <= 29:
		return legacy, "Warning · " + reasons[g-22]
	case g >= 31 && g <= 38:
		return legacy, "Break · " + reasons[g-31]
	case g >= 59 && g <= 66:
		return legacy, "Refusal · " + reasons[g-59]
	}
	return groupLabels[g].category, groupLabels[g].label
}

var groupLabels = [...]struct {
	category int
	label    string
}{
	dialogue.Thanks:         {tribute, "Thanks"},
	dialogue.Bounty:         {legacy, "War bounty"},
	3:                       {legacy, "Spell gift"},
	4:                       {legacy, "War response"},
	dialogue.Broken:         {pressure, "Broken treaty"},
	6:                       {legacy, "Common enemy"},
	dialogue.Army:           {incidents, "Military pressure"},
	dialogue.Attack:         {incidents, "Attack on troops"},
	dialogue.CityAttack:     {incidents, "Attack on a town"},
	dialogue.Mastery:        {incidents, "Spell of Mastery"},
	11:                      {legacy, "Summoned unit"},
	dialogue.Enchantment:    {incidents, "Enchantment"},
	dialogue.CitySpell:      {incidents, "City spell"},
	dialogue.Expansion:      {incidents, "Expansion"},
	21:                      {legacy, "Treaty ended"},
	dialogue.Withdraw:       {pressure, "Withdrawal"},
	dialogue.War:            {pressure, "War declared"},
	dialogue.Whim:           {pressure, "Sudden war"},
	dialogue.EndOfPeace:     {pressure, "Peace ends"},
	dialogue.Warm:           {greetings, "Warm welcome"},
	dialogue.Grudging:       {greetings, "Grudging welcome"},
	dialogue.Refused:        {greetings, "Audience refused"},
	dialogue.OfferPact:      {incoming, "Pact offer"},
	dialogue.OfferAlliance:  {incoming, "Alliance offer"},
	dialogue.DemandBreak:    {incoming, "Drop an ally"},
	dialogue.OfferTrade:     {incoming, "Spell exchange"},
	dialogue.OfferPeace:     {incoming, "Peace offer"},
	50:                      {legacy, "Plea for peace"},
	dialogue.AcceptPact:     {responses, "Pact accepted"},
	dialogue.AcceptAlliance: {responses, "Alliance accepted"},
	dialogue.AcceptPeace:    {responses, "Peace accepted"},
	dialogue.RememberGift:   {responses, "Gift recalled"},
	dialogue.DropAlly:       {responses, "Ally dropped"},
	dialogue.JoinWar:        {responses, "Join a war"},
	dialogue.Reject:         {responses, "Proposal rejected"},
	dialogue.Distrust:       {responses, "Distrust"},
	dialogue.Defy:           {pressure, "Defiance"},
	68:                      {legacy, "Recall troops"},
	dialogue.PayGold:        {pressure, "Pay gold"},
	dialogue.TeachSpell:     {pressure, "Teach a spell"},
	dialogue.Dismiss:        {tribute, "Dismissal"},
	dialogue.NoTrade:        {tribute, "No exchange"},
	dialogue.NearCity:       {incidents, "Border warning"},
}
