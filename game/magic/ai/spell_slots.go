package ai

// A die with 512 possible results gives some early entries one more
// chance. Visit the 1.31 choices in slot order, independently of when
// each spell was learned. Omit slots that always have zero weight.
type spellSlot struct {
	name                             string
	points, costDivisor, turnDivisor int
}

func (entry spellSlot) weight(cost, turn int) int {
	if entry.costDivisor > 0 {
		return cost / entry.costDivisor
	}
	if entry.turnDivisor > 0 {
		return turn / entry.turnDivisor
	}
	return entry.points
}

func spellSlots() [categories][]spellSlot {
	fixed := func(name string, n int) spellSlot { return spellSlot{name: name, points: n} }
	byCost := func(name string, n int) spellSlot { return spellSlot{name: name, costDivisor: n} }
	byTurn := func(name string, n int) spellSlot { return spellSlot{name: name, turnDivisor: n} }
	catalog := [categories][]spellSlot{
		support: {
			fixed("Resist Elements", 5), fixed("Stone Skin", 15), fixed("Elemental Armor", 5),
			fixed("Iron Skin", 30), fixed("Regeneration", 10), fixed("Resist Magic", 5),
			fixed("Magic Immunity", 20), fixed("Flame Blade", 30), fixed("Eldritch Weapon", 15),
			fixed("Immolation", 10), fixed("Holy Weapon", 10), fixed("Bless", 5),
			fixed("Holy Armor", 10), fixed("Heroism", 10), fixed("True Sight", 5),
			fixed("Invulnerability", 20), fixed("Lionheart", 30), fixed("Righteousness", 5),
			fixed("Cloak of Fear", 10), fixed("Wraith Form", 5), fixed("Water Walking", 30),
			fixed("Path Finding", 5), fixed("Flight", 25), fixed("Wind Walking", 50),
			fixed("Endurance", 10), fixed("Plane Shift", 20), fixed("Planar Travel", 5),
			fixed("Nature's Cures", 5), fixed("Enchant Road", 10), fixed("Spell Lock", 10),
			fixed("Invisiblity", 40), fixed("Chaos Channels", 25), fixed("Lycanthropy", 25),
			fixed("Black Channels", 25), fixed("Guardian Wind", 10), fixed("Giant Strength", 10),
		},
		improve: {
			byTurn("Wall of Stone", 6), fixed("Transmute", 200), fixed("Change Terrain", 50),
			byTurn("Move Fortress", 15), byTurn("Earth Gate", 15), fixed("Gaia's Blessing", 300),
			fixed("Flying Fortress", 100), byTurn("Wall of Fire", 20), byTurn("Heavenly Light", 25),
			byTurn("Stream of Life", 10), fixed("Inspirations", 300), fixed("Prosperity", 300),
			fixed("Dark Rituals", 100), byTurn("Cloud of Shadow", 20), fixed("Spell Ward", 100),
			fixed("Consecration", 100), byTurn("Wall of Darkness", 20), fixed("Altar of Battle", 50),
		},
		attack: {
			byCost("Ice Storm", 10), byCost("Earthquake", 10), byCost("Spell Blast", 2),
			byCost("Stasis", 5), byCost("Time Stop", 10), byCost("Corruption", 5),
			byCost("Fire Storm", 10), byCost("Raise Volcano", 10), byCost("Chaos Rift", 3),
			byCost("Call the Void", 2), byCost("Famine", 5), byCost("Warp Node", 3),
			byCost("Black Wind", 10), byCost("Drain Power", 5), byCost("Evil Presence", 5),
			byCost("Subversion", 10), byCost("Pestilence", 2), byCost("Cursed Lands", 5),
			byCost("Cruel Unminding", 5),
		},
		suppress: {
			byCost("Nature's Wrath", 10), byCost("Life Force", 10), byCost("Tranquility", 10), byCost("Evil Omens", 10),
		},
		global: {
			byCost("Herb Mastery", 10), byCost("Wind Mastery", 10), byCost("Aura of Majesty", 10),
			byCost("Great Unsummoning", 10), byCost("Suppress Magic", 10), byCost("Spell Binding", 10),
			byCost("Great Wasting", 10), byCost("Chaos Surge", 10), byCost("Doom Mastery", 10),
			byCost("Meteor Storm", 10), byCost("Armageddon", 10), byCost("Just Cause", 10),
			byCost("Planar Seal", 20), byCost("Holy Arms", 10), byCost("Charm of Life", 10),
			byCost("Crusade", 10), byCost("Eternal Night", 10), byCost("Death Wish", 10),
			byCost("Zombie Mastery", 10), byCost("Awareness", 10),
		},
	}
	// Summoning has its own formula, including the spirit and hero gates.
	for _, name := range []string{
		"War Bears", "Sprites", "Giant Spiders", "Basilisk", "Stone Giant", "Gorgons", "Behemoth", "Colossus", "Great Wyrm",
		"Floating Island", "Storm Giant", "Djinn", "Sky Drake", "Hell Hounds", "Gargoyles", "Doom Bat", "Chaos Spawn",
		"Fire Giant", "Chimeras", "Efreet", "Hydra", "Great Drake", "Unicorns", "Angel", "Arch Angel", "Skeletons",
		"Ghouls", "Night Stalker", "Wraiths", "Shadow Demons", "Death Knights", "Demon Lord", "Resurrection",
		"Guardian Spirit", "Magic Spirit", "Enchant Item", "Create Artifact", "Incarnation", "Summon Champion", "Summon Hero", "Cockatrices",
	} {
		catalog[summon] = append(catalog[summon], spellSlot{name: name})
	}
	return catalog
}

var overlandSlots = spellSlots()
