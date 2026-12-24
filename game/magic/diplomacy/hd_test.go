package diplomacy

import (
	"image"
	"os"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	playerlib "github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestOfferEligibility(t *testing.T) {
	a, b := &playerlib.Player{}, &playerlib.Player{}
	if hasOffer(a, b) {
		t.Fatal("empty book offers spells")
	}
	s := spellbook.Spell{Name: "Web", Magic: data.NatureMagic, Rarity: spellbook.SpellRarityUncommon}
	a.KnownSpells.AddSpell(s)
	if hasOffer(a, b) {
		t.Fatal("trade without books")
	}
	a.Wizard.AddMagicLevel(data.NatureMagic, 1)
	b.Wizard.AddMagicLevel(data.NatureMagic, 1)
	if !hasOffer(a, b) || hasOffer(b, a) {
		t.Fatal("one-way tribute")
	}
	b.Wizard.AddMagicLevel(data.SorceryMagic, 2)
	b.KnownSpells.AddSpell(spellbook.Spell{Name: "Flight", Magic: data.SorceryMagic, Rarity: spellbook.SpellRarityRare})
	a.Wizard.AddMagicLevel(data.SorceryMagic, 1)
	if hasOffer(b, a) {
		t.Fatal("one book cannot trade for rare")
	}
	a.Wizard.AddMagicLevel(data.SorceryMagic, 1)
	if !hasOffer(a, b) || !hasOffer(b, a) {
		t.Fatal("two-way exchange")
	}
	b.KnownSpells.AddSpell(s)
	if hasOffer(a, b) || !hasOffer(b, a) {
		t.Fatal("duplicate offer")
	}
}

func TestOfferTargets(t *testing.T) {
	old := scale.HD
	scale.HD = true
	defer func() { scale.HD = old }()
	u := &uilib.UI{}
	u.SetElementsFromArray([]*uilib.UIElement{{Layer: 0}})
	talk := Talk{UI: u}
	check := func() {
		for i, e := range talk.Elements {
			if e.Rect.Empty() || !e.Rect.In(image.Rect(0, 0, 320, 200)) {
				t.Fatal("out of bounds", i, e.Rect)
			}
			for j, p := range talk.Elements[:i] {
				if e.Rect.Overlaps(p.Rect) {
					t.Fatal("overlap", j, i)
				}
			}
		}
	}
	for range 5 {
		talk.addSpell(spellbook.Spell{Name: "Invisiblity"}, func() {})
	}
	talk.AddItem("Forget It", true, func() {})
	check()
	talk.Clear()
	talk.showOffer(spellbook.Spell{Name: "Web"}, spellbook.Spell{Name: "Flight"})
	accepted := false
	talk.AddItem("Yes", true, func() { accepted = true })
	declined := false
	talk.addExit("Forget It", func() { declined = true })
	check()
	if len(talk.Elements) != 4 || !talk.offer {
		t.Fatal("missing offer")
	}
	for _, card := range talk.Elements[:2] {
		if card.LeftClick != nil || card.RightClick == nil {
			t.Fatal("reading a card must be separate from accepting")
		}
	}
	decline := talk.Elements[3]
	if talk.Elements[2].Escape != nil || decline.Escape == nil {
		t.Fatal("only declining may be mapped to Escape")
	}
	decline.Escape(decline)
	if accepted || !declined {
		t.Fatal("Escape failed to decline the trade")
	}
	talk.Elements[2].LeftClick(talk.Elements[2])
	if !accepted {
		t.Fatal("missing action")
	}
	talk.Clear()
	if talk.offer || len(talk.Elements) != 0 || len(talk.Items) != 0 {
		t.Fatal("offer leaked into next audience")
	}
}

func TestDiplomacyArt(t *testing.T) {
	for _, label := range []string{"Wizard Pact", "Propose Treaty", "Peace Treaty", "Threaten/Break Treaty", "Declaration of War on Another Wizard", "Break Alliance With Another Wizard", "Alliance", "Offer Tribute", "Spells", "No spells to offer", "No spells to exchange", "Exchange spells", "Forget It", "Good Bye", "Accept trade", "Decline", "12 gold", "Invisibility"} {
		if choiceArt(label) == nil {
			t.Error(label)
		}
	}
	path := os.Getenv("MOM_DATA")
	if path == "" {
		t.Skip("set MOM_DATA to verify the full spell list")
	}
	spells, err := spellbook.ReadSpellsFromCache(lbx.CacheFromPath(path))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range spells.Spells {
		if s.Valid() && choiceArt(s.DisplayName()) == nil {
			t.Error(s.DisplayName())
		}
	}
}
