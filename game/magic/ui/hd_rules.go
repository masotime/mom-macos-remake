package ui

import (
	"crypto/sha256"
	"encoding/binary"
	"strings"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/help"
)

// Match the stock English topics by heading and a truncated checksum.
// Several topics share a title. Modded and translated content stays intact.
var retortDescriptions = [data.RetortNone]uint64{
	data.RetortAlchemy:        0xbf63c2b79ef18db3,
	data.RetortWarlord:        0x597ba7c0aa887fd1,
	data.RetortChanneler:      0x57360f740d2267c1,
	data.RetortArchmage:       0xfbab36628c8e28b7,
	data.RetortArtificer:      0xb92ad3b1da1e5402,
	data.RetortConjurer:       0x597d6323dc144607,
	data.RetortSageMaster:     0x778d072a1e61b2b9,
	data.RetortMyrran:         0x33c41940750e4e68,
	data.RetortDivinePower:    0x5ae289c1525fbfae,
	data.RetortFamous:         0xf2ce52ed600db4f8,
	data.RetortRunemaster:     0xb768428ccced9f82,
	data.RetortCharismatic:    0x220270ea6f0e7823,
	data.RetortChaosMastery:   0x5201378861520543,
	data.RetortNatureMastery:  0x3e5de7b5b9fdc46a,
	data.RetortSorceryMastery: 0x8d5c8b1323ac3550,
	data.RetortInfernalPower:  0x5ae289c1525fbfae,
	data.RetortManaFocusing:   0xf52c9b184b7518fc,
	data.RetortNodeMastery:    0xcece98b482246446,
}

func ruleDescription(e help.HelpEntry) string {
	hash := sha256.Sum256([]byte(e.Text))
	key := binary.BigEndian.Uint64(hash[:])
	for id, expected := range retortDescriptions {
		r := data.Retort(id)
		if key == expected && strings.EqualFold(e.Headline, r.String()) {
			text := creationCost(r) + "\x14" + retortEffect(r)
			switch r {
			case data.RetortWarlord:
				text += " Warlord adds one rank after Heroism promotes a unit, including during battle. It stacks with Crusade."
			case data.RetortFamous:
				text += " Each point of fame covers one gold of army wages per turn. The discount ends when wages reach zero."
			case data.RetortConjurer:
				text += " The casting and research bonuses exclude Summon Hero, Summon Champion, Incarnation and Animate Dead. Upkeep includes Torin but excludes enchantments. Apply Channeler last."
			case data.RetortMyrran:
				text += " Your fortress starts on Myrror even if you choose an Arcanian race."
			case data.RetortRunemaster:
				text += " The discount also applies to casting the Spell of Mastery."
			}
			return text
		}
	}
	// Keep the catalog metadata except for Entangle's incorrect target.
	var title, body string
	switch key {
	case 0xcfc17c3cfdc34afe, 0xe21bde91d4833f63:
		title = "ENTANGLE"
		body = "Immediately reduces each enemy unit’s movement allowance by 1, including flying units. The penalty applies each round and to new summons. Units with no movement left can still strike back when attacked."
	case 0xa91b00bb0b3ca2b7, 0x7690d88b73c46f49:
		title = "WEB"
		body = "A web has 12 strength. A trapped unit tries to break free once per round. It can move next round after breaking free, but stays grounded. Dispelling Web restores flight from magic or Demon Wings. Natural flyers stay grounded for this battle."
	case 0x904c29353c52d2f1, 0x847e855733188368:
		title = "HOLY WEAPON"
		body = "Bypasses Weapon Immunity and adds 10 percentage points to hit in melee and with ordinary ranged attacks. A combat cast lasts for this battle. Holy Arms grants the same effect and the bonuses do not stack."
	case 0x582a05745b11c1dc, 0xd7d72bff0af34eab:
		title = "HEROISM"
		body = "Raise a unit to at least Elite or a hero to Commander. Warlord and Crusade each add one rank after promotion, even in battle. Earned experience stays the same. The lasting spell ends at 120 earned experience."
	case 0xab7d7ac22a4aaf78, 0xbfeb4b4cf8c4d81f:
		title = "BLACK CHANNELS"
		body = "Make the unit permanently undead. Add 2 to existing melee, 1 to existing ranged attacks, 1 defense, 1 resistance and 1 hit per figure. Cold, poison and illusion immunity come from the spell. If dispelled in battle, these protections last until the fight ends."
	case 0x1c6e9f199a1fd024:
		title = "UNDEAD"
		body = "Undead units are immune to Death magic. They keep their rank from training and Warlord but gain no experience or natural healing. Only Black Channels or other sources give them cold, poison or illusion immunity."
	default:
		return e.Text
	}
	// Inspection cards use the effect's display name (for example,
	// "Holy Weapon"). The spellbook keeps the catalog's uppercase title.
	if !strings.EqualFold(e.Headline, title) {
		return e.Text
	}
	header := e.Text[:strings.LastIndexByte(e.Text, '\x14')+1]
	if title == "ENTANGLE" {
		header = strings.Replace(header, "flying units", "all enemy units", 1)
	}
	return header + body
}
