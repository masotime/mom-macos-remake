package skin

import (
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
)

// Insignia keys correspond to display labels, independent of archive order.
// A hero and a regular company can both be champions with different benefits.
var deedPages = []iconPage{
	{"deed1", [12]string{
		"Cold Immunity", "Death Immunity", "Fire Immunity", "Illusions Immunity",
		"Missile Immunity", "Poison Immunity", "Stoning Immunity", "Weapon Immunity",
		"Resistance to All", "Holy Bonus", "Healer", "Purify",
	}},
	{"deed2", [12]string{
		"Forester", "Mountaineer", "Meld", "Construction",
		"Create Outpost", "Scouting", "Wall Crusher", "Armor Piercing",
		"First Strike", "To Hit", "Thrown", "Stoning Touch",
	}},
	{"deed3", [12]string{
		"Agility", "Arcane Power", "Armsmaster", "Blademaster",
		"Caster", "Charmed", "Constitution", "Leadership",
		"Legendary", "Might", "Prayermaster", "Sage",
	}},
	{"deed4", [12]string{
		"Nature", "Sorcery", "Chaos", "Life",
		"Death", "Arcane", "Phantasmal", "Flaming",
		"Holy Avenger", "Undead", "Life Steal", "Spell Save",
	}},
	{"deed5", [12]string{
		"Recruit", "Regular", "Veteran", "Elite",
		"Ultra Elite", "Champion", "Hero", "Myrmidon",
		"Captain", "Commander", "Lord", "Grand Lord",
	}},
	{"deed6", [12]string{
		"Super Hero", "Demigod", "Magic Weapon", "Mithril Weapon",
		"Adamantium Weapon", "Quiver", "Rock", "Stave/Sword Slot",
		"Gray Gem", "Shattered Gem", "Alchemy", "Alchemy Toggle",
	}},
	{"deed7", [12]string{
		"OK", "Cancel", "Page Back", "Page Forward",
		"Up Arrow", "Down Arrow", "Patrol", "Wait",
		"Load", "Save", "Settings", "Quit",
	}},
	{"deed8", [12]string{
		"Flee", "Auto", "Change", "Items",
		"Buy", "Gold Maintenance", "Alchemy Ratio", "Guise",
		"- To Hit", "Magical Attack", "Magic Breath", "Dispel Node",
	}},
	{"deed9", [12]string{
		"Warp Attack", "Warp Defense", "Warp Resistance", "Hero Champion",
		"Dispels Non-Sorcery", "Dispels Non-Chaos", "Dispels Non-Nature", "Anvil",
		"Sorcery Node Aura", "Chaos Node Aura", "Nature Node Aura", "Miscellaneous Slot",
	}},
	{"deed10", [12]string{
		"Warlord", "Channeler", "Archmage", "Artificer",
		"Conjurer", "Sage Master", "Myrran", "Divine Power",
		"Famous", "Runemaster", "Mana Focusing", "Node Mastery",
	}},
	{"deed11", [12]string{
		"Chaos Mastery", "Nature Mastery", "Sorcery Mastery", "Infernal Power",
		"Power Distribution", "Power Graph", "Statistics", "Map Key",
		"Mana Income", "Gold Income", "Food Reserve", "Tax per Population",
	}},
	{"deed12", [12]string{
		"Sound Effects", "Background Music", "Event Music", "Year",
		"Road Building", "Movement Animations", "Spell Animations", "Automatic Advice",
		"Random Events", "Show Node Owners", "Expanding Help", "Raze City",
	}},
	{"deed13", [12]string{
		"Maniacal", "Ruthless", "Aggressive", "Chaotic",
		"Lawful", "Peaceful", "Pragmatist", "Militarist",
		"Theurgist", "Perfectionist", "Expansionist", "Wizard Pact",
	}},
}

var insignia = func() map[string]iconSource {
	out := make(map[string]iconSource)
	registerPages(out, deedPages)
	return out
}()

func School(m data.MagicType) *ebiten.Image {
	if src := insignia[strings.ToLower(m.String())]; src != nil {
		return src()
	}
	return Emblem(4)
}

// The three curses share a spell name but change different stats. Keep
// the card, combat marker and right-click explanation in agreement.
func EffectLabel(e data.UnitEnchantment) string {
	switch e {
	case data.UnitCurseWarpCreatureMelee:
		return "Warp Creature  ·  Attack"
	case data.UnitCurseWarpCreatureDefense:
		return "Warp Creature  ·  Defense"
	case data.UnitCurseWarpCreatureResistance:
		return "Warp Creature  ·  Resistance"
	}
	return e.Name()
}

func UnitEffect(e data.UnitEnchantment) *ebiten.Image {
	switch e {
	case data.UnitCurseWarpCreatureMelee:
		return Symbol("Warp Attack")
	case data.UnitCurseWarpCreatureDefense:
		return Symbol("Warp Defense")
	case data.UnitCurseWarpCreatureResistance:
		return Symbol("Warp Resistance")
	}
	return Symbol(e.Name())
}

var names = map[string]string{
	"missiles immunity": "missile immunity", "illusion immunity": "illusions immunity",
	"non corporeal": "noncorporeal", "non-corporeal": "noncorporeal",
	"build": "construction", "build road": "construction", "create settlement": "create outpost", "settler": "create outpost",
	"meld with node": "meld", "resist all": "resistance to all", "agile": "agility", "scholar": "sage",
	"ultra-elite": "ultra elite", "demi-god": "demigod", "defence": "defense",
	"spell": "spells", "info": "information", "done": "ok", "page up": "up arrow", "page down": "down arrow",
	"magical breath": "magic breath", "stave": "stave slot", "staff": "stave slot", "spell skill": "caster",
	"chaos magic": "chaos", "nature magic": "nature", "sorcery magic": "sorcery", "death magic": "death", "life magic": "life", "arcane magic": "arcane",
	"master of magic": "game", "casting": "caster", "spell casting skill": "caster",
	"researching": "research", "research ratio": "research", "mana points ratio": "mana", "casting skill ratio": "caster",
	"magic reserve": "mana", "power base": "mana", "power": "mana", "magical power": "mana",
	"city name": "cities", "city resources": "gold", "reduced map": "plane", "relations": "diplomacy", "spell books": "spells",
	"exit spell book": "cancel", "walking": "moves", "flying": "flight", "angel wings": "flight", "swim": "swimming", "sail": "sailing",
	"lightning": "lightning bolt", "vampiric": "life drain", "cause death": "death touch", "teleport": "teleporting",
	"fear": "cloak of fear", "cause fear": "cloak of fear", "strength": "giant strength", "poison": "poison touch",
	"stoning": "stoning touch", "stoning gaze": "petrify", "destruction": "shatter", "sleep": "black sleep",
	"to hit bonus": "to hit", "+ to hit": "to hit",
}

func lookupName(name string) string {
	k := strings.TrimSuffix(strings.TrimSuffix(effectName(name), " delete"), " button")
	if base, _, ok := strings.Cut(k, " +"); ok {
		k = base
	}
	switch {
	case strings.HasPrefix(k, "+") && strings.Contains(k, "to hit"):
		return "to hit"
	case strings.HasPrefix(k, "-") && strings.Contains(k, "to hit"):
		return "- to hit"
	case strings.HasPrefix(k, "fireball spell"):
		return "fireball"
	}
	for _, prefix := range []string{"thrown", "caster", "scouting", "life steal", "transport", "poison touch"} {
		if strings.HasPrefix(k, prefix+" ") {
			return prefix
		}
	}
	if key, ok := names[k]; ok {
		return key
	}
	return k
}
