package skin

import (
	"image"
	"strings"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
)

// Each page has three rows. Keep the order next to the measured alpha
// gutters, so an artist can change one sheet without renumbering spells.
type iconPage struct {
	name   string
	titles [12]string
}

var sigilPages = []iconPage{
	{"sigil1", [12]string{
		"Earth to Mud", "Resist Elements", "Wall of Stone", "Stone Skin",
		"Earth Lore", "Ice Bolt", "Change Terrain", "Path Finding",
		"Transmute", "Nature's Cures", "Iron Skin", "Ice Storm",
	}},
	{"sigil2", [12]string{
		"Earthquake", "Move Fortress", "Gaia's Blessing", "Regeneration",
		"Resist Magic", "Dispel Magic True", "Word of Recall", "Psionic Blast",
		"Vertigo", "Spell Lock", "Enchant Road", "Spell Blast",
	}},
	{"sigil3", [12]string{
		"Disjunction True", "Invisibility", "Wind Walking", "Banish",
		"Mind Storm", "Stasis", "Magic Immunity", "Spell Ward",
		"Creature Binding", "Spell Binding", "Flying Fortress", "Warp Wood",
	}},
	{"sigil4", [12]string{
		"Disrupt", "Fire Bolt", "Corruption", "Eldritch Weapon",
		"Warp Creature", "Chaos Channels", "Flame Blade", "Raise Volcano",
		"Warp Lightning", "Magic Vortex", "Fire Storm", "Flame Strike",
	}},
	{"sigil5", [12]string{
		"Chaos Rift", "Disintegrate", "Call Chaos", "Call the Void",
		"Bless", "Star Fires", "Endurance", "Holy Weapon",
		"Healing", "Holy Armor", "Heroism", "Plane Shift",
	}},
	{"sigil6", [12]string{
		"Resurrection", "Raise Dead", "Heavenly Light", "Righteousness",
		"Mass Healing", "Holy Word", "Possession", "Black Channels",
		"Subversion", "Berserk", "Cloud of Shadow", "Warp Node",
	}},
	{"sigil7", [12]string{
		"Black Wind", "Famine", "Cursed Lands", "Cruel Unminding",
		"Word of Death", "Death Spell", "Animate Dead", "Pestilence",
		"Dispel Magic", "Summoning Circle", "Disenchant Area", "Recall Hero",
	}},
	{"sigil8", [12]string{
		"Enchant Item", "Disjunction", "Spell of Return", "Demon Wings",
		"Demon Skin", "Fire Breath", "Summon Hero", "Summon Champion",
		"Disenchant True", "Create Artifact", "Spell of Mastery", "Lion Heart",
	}},
}

func (p iconPage) cell(i int, bounds image.Rectangle) image.Rectangle {
	w, h := bounds.Dx(), bounds.Dy()
	row, col := i/4, i%4
	xs := [5]int{0, w / 4, w / 2, w * 3 / 4, w}
	ys := [4]int{0, h / 3, h * 2 / 3, h}
	switch p.name {
	case "deed5":
		ys[1], ys[2] = 401, 742
	case "deed7", "deed9":
		ys[2] = 701
	case "sigil3":
		ys[2] = 701
	}
	return image.Rect(xs[col], ys[row], xs[col+1], ys[row+1]).Inset(1)
}

type iconSource func() *ebiten.Image

func registerPages(out map[string]iconSource, pages []iconPage) {
	for _, page := range pages {
		load := sync.OnceValue(func() *ebiten.Image { return sheet(page.name) })
		for i, title := range page.titles {
			key := strings.ToLower(title)
			if key == "" || out[key] != nil {
				panic("duplicate or blank icon for " + title)
			}
			out[key] = sync.OnceValue(func() *ebiten.Image {
				src := load()
				return src.SubImage(page.cell(i, src.Bounds())).(*ebiten.Image)
			})
		}
	}
}

// Reuse the actual cast, unit, global and city paintings across screens.
// A summon uses its roster portrait at small sizes and its full figure on
// arrival. The identity of a future hired hero remains hidden.
var grimoire = func() map[string]iconSource {
	out := map[string]iconSource{
		"incarnation": func() *ebiten.Image { return PortraitFor("units1.lbx", 34) },
		"flight":      func() *ebiten.Image { return Badge(Wings) },
	}
	registerPages(out, sigilPages)
	for e := data.EnchantmentAwareness; e <= data.DeathWish; e++ {
		out[strings.ToLower(e.String())] = func() *ebiten.Image { return Vision(e) }
	}
	for i, name := range []string{
		"Magic Spirit", "Hell Hounds", "Gargoyles", "Fire Giant",
		"Fire Elemental", "Chaos Spawn", "Chimeras", "Doom Bat",
		"Efreet", "Hydra", "Great Drake", "Skeletons",
		"Ghouls", "Night Stalker", "Lycanthropy", "Demon",
		"Wraiths", "Shadow Demons", "Death Knights", "Demon Lord",
		"Zombies", "Unicorns", "Guardian Spirit", "Angel",
		"Arch Angel", "War Bears", "Sprites", "Cockatrices",
		"Basilisk", "Giant Spiders", "Stone Giant", "Colossus",
		"Gorgons", "Earth Elemental", "Behemoth", "Great Wyrm",
		"Floating Island", "Phantom Beast", "Phantom Warriors", "Storm Giant",
		"Air Elemental", "Djinn", "Sky Drake", "Nagas",
	} {
		out[strings.ToLower(name)] = func() *ebiten.Image { return PortraitFor("units2.lbx", 34+i) }
	}
	for i, name := range []string{"Dark Rituals", "Earth Gate", "Astral Gate", "Stream of Life",
		"Altar of Battle"} {
		out[strings.ToLower(name)] = func() *ebiten.Image { return Landmark(Wonder(i)) }
	}
	register := func(load func() []*ebiten.Image, names ...string) {
		for i, name := range names {
			out[strings.ToLower(name)] = func() *ebiten.Image { return load()[i] }
		}
	}
	register(powers,
		"Lightning Bolt", "Life Drain", "Drain Power", "Wraith Form",
		"Guardian Wind", "True Sight", "Haste", "Weakness",
		"Cloak of Fear", "Giant Strength", "Merging", "Invulnerability",
	)
	register(talents,
		"Negate First Strike", "Create Undead", "Death Gaze", "Dispel Evil",
		"Doom Bolt", "Doom Gaze", "Death Touch", "Illusion",
		"Immolation", "Summon Demons", "Teleporting", "Web",
	)
	register(passage,
		"Sailing", "Trade Goods", "Swimming", "Water Walking",
		"Poison Touch", "Petrify", "Fireball", "Elemental Armor",
		"Planar Travel", "Confusion", "Shatter", "Black Sleep",
	)
	return out
}()

// SPELLDAT, HELP and the unit model spell several identical effects
// differently. Normalize only for artwork. Keep saved spell names intact.
var iconAliases = map[string]string{
	"invisiblity": "invisibility", "lionheart": "lion heart", "pathfinding": "path finding",
	"wraithform": "wraith form", "shadow demon": "shadow demons", "archangel": "arch angel",
	"basilisks": "basilisk", "chimera": "chimeras", "floating islands": "floating island",
	"armagedon": "armageddon", "nature's awareness": "nature awareness", "werewolves": "lycanthropy",
	"elemental armour": "elemental armor", "water walk": "water walking", "truesight": "true sight",
	"web spell": "web", "doom bolt spell": "doom bolt", "doombolt spell": "doom bolt", "regenerate": "regeneration",
	"fire ball spell": "fireball", "healing spell": "healing", "chaos channel": "chaos channels",
	"whirlwind": "magic vortex", "cause fear spell": "cloak of fear", "land corruption": "corruption",
	"cloud of darkness": "cloud of shadow", "holy light": "heavenly light", "light": "true light",
	"power drain": "drain power", "mana drain": "drain power", "invulnerable": "invulnerability",
}
