package ui

import (
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/cityview/hdart"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	land "github.com/kazzmir/master-of-magic/game/magic/maplib/hdart"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
)

// The HELP order differs from WizardBase (notably Tauron and Rjak).
var topicWizards = map[string]data.WizardBase{
	"merlin": data.WizardMerlin, "raven": data.WizardRaven, "sharee": data.WizardSharee,
	"lo pan": data.WizardLoPan, "jafar": data.WizardJafar, "oberic": data.WizardOberic,
	"tauron": data.WizardTauron, "sss'ra": data.WizardSssra, "rjak": data.WizardRjak,
	"freya": data.WizardFreya, "horus": data.WizardHorus, "ariel": data.WizardAriel,
	"tlaloc": data.WizardTlaloc, "kali": data.WizardKali,
}

// The remaining topics are textual records in the English reference book.
// Give these the same cues as the related order, resource, menu or choice.
var topicArt = map[string]string{
	"next turn": "year", "total gold": "gold", "total mana": "mana", "unit name": "armies", "unit enchantments": "enchantments",
	"upkeep": "gold maintenance", "empty hero slot": "hero", "city enchantments": "magic", "wizard statistics": "statistics",
	"summon to": "summoning circle", "city view": "cities", "city scape": "cities", "producing": "construction",
	"portrait": "guise", "name": "change", "spell ranks": "spells", "special abilities": "legendary", "heroes": "hero",
	"map": "map key", "close": "cancel", "change planes": "plane shift", "status": "statistics", "army strength": "armies",
	"alchemy gold": "gold", "alchemy power": "mana", "building options": "construction", "unit options": "armies",
	"building description": "information", "allows": "page forward", "maintenance": "gold maintenance", "cost": "gold",
	"unit moves": "moves", "range": "bow", "dismiss": "quit", "city garrisons": "patrol", "unit list": "armies",
	"outpost scape": "create outpost", "survey": "scouting", "skill": "caster", "attacker": "first strike", "defender": "large shield",
	"damage": "armor piercing", "continue": "page forward", "new game": "game", "quit to dos": "quit", "saved games": "save",
	"difficulty level": "settings", "intro": "recruit", "easy": "regular", "normal": "veteran", "hard": "elite", "impossible": "ultra elite",
	"opponents": "armies", "land size": "plane", "small": "create outpost", "medium": "housing", "large": "cities",
	"magic intensity": "magic", "weak": "weakness", "powerful": "arcane power", "select a banner": "leadership",
	"custom": "artificer", "select wizard picture": "guise", "city spell events": "cities", "overland spell events": "earth lore",
	"summoning events": "conjurer", "end of turn wait": "wait", "strategic combat only": "auto",
	"auto unit information": "information", "enemy moves": "moves", "enemy spells": "caster", "spell book ordering": "spells",
	"magic picks": "spells", "treaties": "diplomacy", "extra mana cost": "mana", "none": "cancel", "advisors": "automatic advice",
	"death spells": "death", "chaos spells": "chaos", "life spells": "life", "nature spells": "nature", "sorcery spells": "sorcery",
	"alliance": "diplomacy", "no report": "cancel", "hall of fame": "legendary", "banished wizards": "banish", "final score": "statistics",
}

func topicPicture(heading string) *ebiten.Image {
	key := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(heading)), " delete")
	if wiz, ok := topicWizards[key]; ok {
		return skin.Wizard(int(wiz))
	}
	if name, ok := topicArt[key]; ok {
		key = name
	}
	switch key {
	case "population", "townsfolk":
		return hdart.Townsfolk()[0]
	case "nightshade":
		return land.Bonus(data.BonusNightshade)
	case "housing":
		return hdart.Scene(42).Art
	case "fame":
		return skin.Emblem(11)
	case "end of turn summary":
		return skin.NewsArt(skin.NewsReport)
	case "bad moon":
		return skin.NewsArt(skin.NewsBadMoon)
	case "good moon":
		return skin.NewsArt(skin.NewsGoodMoon)
	case "population boom":
		return skin.NewsArt(skin.NewsBoom)
	case "plague":
		return skin.NewsArt(skin.NewsPlague)
	case "red conjunction":
		return skin.NewsArt(skin.NewsChaos)
	case "green conjunction":
		return skin.NewsArt(skin.NewsNature)
	case "blue conjunction":
		return skin.NewsArt(skin.NewsSorcery)
	case "mana short":
		return skin.NewsArt(skin.NewsShort)
	}
	if race, ok := strings.CutSuffix(key, " townsfolk"); ok {
		for _, people := range append(data.ArcanianRaces(), data.MyrranRaces()...) {
			if strings.EqualFold(people.String(), race) {
				return hdart.Citizen(people, 0)
			}
		}
	}
	if pic := skin.Symbol(key); pic != skin.Badge(skin.Staff) {
		return pic
	}
	return nil
}
