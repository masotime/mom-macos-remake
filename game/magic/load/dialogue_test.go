package load

import (
	"bytes"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy/dialogue"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

func TestDialogueRecord(t *testing.T) {
	var row [306]byte
	row[1], row[96+1], row[102+1] = 1, 1, 2
	row[66+1], row[72+2], row[84+1] = 13, 155, 131
	row[108+2], row[132+1] = 2, 61
	row[138+2], row[150+1] = 171, 95
	row[264], row[276+2], row[288+1] = 77, 75, 1
	row[48+2], row[96+2] = 4, 2
	d, err := loadDiplomacy(bytes.NewReader(row[:]))
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := writeDiplomacy(&buf, &d); err != nil || !bytes.Equal(row[:], buf.Bytes()) {
		t.Fatal("changed record", err)
	}
	if _, err := loadDiplomacy(bytes.NewReader(row[:305])); err == nil {
		t.Fatal("read a truncated record")
	}
	cities := make([]CityData, 132)
	cities[131] = CityData{Name: []byte("Highport\x00unused"), Size: 4}
	spells := spellbook.Spells{Spells: []spellbook.Spell{
		{Index: 171, Name: "Gift"}, {Index: 95, Name: "Incentive"}, {Index: 155, Name: "Curse"},
	}}
	players := []*player.Player{{}, {}, {}}
	players[2].Wizard.Name = "Third"
	got := d.dialogueState(1, players, cities, spells)
	if got.Greeting != player.GreetingDue || got.BrokenTreaty != data.TreatyAlliance || got.FinalWar || got.SpellGift != "Gift" ||
		got.Pending.Group != dialogue.CitySpell || got.Pending.Subject != "Curse" || got.Pending.City != "Highport" ||
		got.Reply.Group != 61 || got.Reply.CitySize != "City" || got.Bounty.Gold != 75 || got.Bounty.Subject != "Third" {
		t.Fatalf("lost diplomacy fields: %+v", got)
	}
	if next := d.dialogueState(2, players, nil, spells); next.Greeting != player.GreetingDone || !next.FinalWar {
		t.Fatal(next)
	}
}
