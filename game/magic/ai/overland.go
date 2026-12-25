package ai

import (
	"image"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// The 1.31 weighted chooser repeatedly halves ALL entries until the
// total fits in nine bits. This can remove small entries entirely.
func classicDraw(weights []int, roll func(int) int) int {
	for {
		total := 0
		for _, w := range weights {
			total += w
		}
		if total >= 512 {
			for i := range weights {
				weights[i] /= 2
			}
			continue
		}
		if total == 0 {
			return -1
		}
		draw := roll(total)
		for i, w := range weights {
			draw -= w
			if draw < 0 {
				return i
			}
		}
	}
}

const (
	idle = iota
	summon
	support
	improve
	disenchant
	disjoin
	circle
	attack
	suppress
	global
	mastery
	categories
)

type spellPlan struct {
	p                            *player.Player
	world                        player.AIServices
	others, foes                 []*player.Player
	human                        *player.Player
	turn                         int
	known                        map[string]spellbook.Spell
	flags                        [91]bool
	roll                         func(int) int
	node, barbarians, moreMyrran bool
	transports                   int
}

func makePlan(p *player.Player, w player.AIServices, roll func(int) int) *spellPlan {
	a := &spellPlan{p: p, world: w, others: w.GetEnemies(p), turn: int(w.GetTurnNumber()), roll: roll, known: make(map[string]spellbook.Spell)}
	a.foes = hostileWizards(p, a.others)
	myrran := 0
	for _, v := range a.others {
		if v.IsHuman() {
			a.human = v
			for _, c := range v.Cities {
				if c.Plane == data.PlaneMyrror {
					myrran--
				}
			}
			break
		}
	}
	for _, c := range p.Cities {
		if c.Plane == data.PlaneMyrror {
			myrran++
		}
	}
	a.moreMyrran = myrran > 0
	for _, s := range p.KnownSpells.Spells {
		if !s.Valid() {
			continue
		}
		if s.Eligibility.CanCastInOverland() {
			a.known[s.Name] = s
		}
		// 1.31 weighs categories by group membership. Even combat-only
		// Healing and Mass Invisibility contribute to the support draw.
		if s.AiGroup > 0 && s.AiGroup < len(a.flags) {
			a.flags[s.AiGroup] = true
		}
	}
	home := p.FindSummoningCity()
	spirit := false
	for u := range p.Units() {
		if home != nil && u.GetPlane() == home.Plane && u.HasAbility(data.AbilityMeld) {
			spirit = true
		}
		if u.IsTransport() {
			a.transports++
		}
		if u.GetRawUnit().GetId() == units.BarbarianSpearmen.GetId() {
			a.barbarians = true
		}
	}
	if home != nil && !spirit {
		if m := w.GetMap(home.Plane); m != nil {
			for _, q := range m.GetMagicNodeLocations() {
				if m.GetMagicNode(q.X, q.Y).MeldingWizard != p {
					a.node = true
					break
				}
			}
		}
	}
	return a
}

func (a *spellPlan) has(name string) bool { return a.known[name].Valid() }
func (a *spellPlan) available(name string) bool {
	e := data.GetEnchantmentByName(name)
	return a.has(name) && (e == data.EnchantmentNone || !a.p.HasEnchantment(e))
}
func (a *spellPlan) any(groups ...int) bool {
	for _, g := range groups {
		if a.flags[g] {
			return true
		}
	}
	return false
}

func (a *spellPlan) attackWeight() int {
	if len(a.foes) == 0 || !a.any(14, 33, 57, 79, 41, 39, 28, 52, 74, 84, 86, 38) {
		return 0
	}
	weights := make([]int, len(a.foes))
	for i, v := range a.foes {
		r, _ := a.p.GetDiplomaticRelation(v)
		score := max(0, 100-r.VisibleRelation-2*r.HiddenRelation)
		if r.Treaty == data.TreatyWar {
			score += 50
		}
		if v.IsHuman() {
			score *= 1 + int(a.world.GetDifficulty())
		}
		weights[i] = score
	}
	idx := classicDraw(weights, a.roll)
	if idx < 0 {
		return 0
	}
	return max(0, (weights[idx]+a.p.Personality.WarModifier())/4)
}

func (a *spellPlan) disenchantWeight() int {
	score := 0
	for _, c := range a.p.Cities {
		for _, e := range []data.CityEnchantment{data.CityEnchantmentChaosRift, data.CityEnchantmentEvilPresence, data.CityEnchantmentCursedLands, data.CityEnchantmentPestilence, data.CityEnchantmentFamine} {
			if c.HasEnchantment(e) {
				score += 40
			}
		}
	}
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		if m := a.world.GetMap(plane); m != nil {
			for _, n := range m.GetMeldedNodes(a.p) {
				if n.Warped {
					score += 100
				}
			}
		}
	}
	for _, v := range a.foes {
		if !v.IsHuman() {
			continue
		}
		for _, c := range v.Cities {
			if c.HasEnchantment(data.CityEnchantmentFlyingFortress) && a.p.IsTileExplored(c.X, c.Y, c.Plane) {
				score += 300
			}
		}
		f := a.p.FindFortressCity()
		if f == nil || a.world.GetMap(f.Plane) == nil {
			continue
		}
		var land terrain.Continent
		for _, s := range v.Stacks {
			if s.Plane() != f.Plane {
				continue
			}
			visible := a.p.ObserveEnemy(s)
			if visible == nil {
				continue
			}
			for _, u := range visible.Units() {
				if len(u.GetEnchantments()) == 0 {
					continue
				}
				if land == nil {
					land = a.world.GetMap(f.Plane).Map.FindContinent(f.X, f.Y)
				}
				if land.Contains(image.Pt(s.X(), s.Y())) {
					score += 5
				}
			}
		}
	}
	return score
}

func (a *spellPlan) disjunctionWeight() int {
	score := 0
	ours, _ := spellRealms(a.p)
	for _, v := range a.others {
		if v.IsNeutral() || v.Defeated {
			continue
		}
		first, second := spellRealms(v)
		for _, entry := range globalPriorities {
			e := entry.effect
			if !v.HasEnchantment(e) {
				continue
			}
			switch e {
			case data.EnchantmentEternalNight:
				if ours != data.DeathMagic {
					score += 100
				}
			case data.EnchantmentChaosSurge:
				if first != data.ChaosMagic && second != data.ChaosMagic {
					score += 100
				}
			case data.EnchantmentZombieMastery, data.EnchantmentMeteorStorm, data.EnchantmentCrusade, data.EnchantmentHolyArms:
				score += 100
			case data.EnchantmentDoomMastery, data.EnchantmentArmageddon, data.EnchantmentCharmOfLife:
				score += 200
			case data.EnchantmentHerbMastery, data.EnchantmentGreatWasting, data.EnchantmentAuraOfMajesty:
				score += 50
			case data.EnchantmentWindMastery:
				score += 25
			case data.EnchantmentJustCause:
				score += 10
			case data.EnchantmentSuppressMagic:
				score += 2000
			case data.EnchantmentPlanarSeal:
				score += 25
				if v.IsHuman() || a.roll(5) == 0 {
					score += 200
				}
			case data.EnchantmentEvilOmens, data.EnchantmentNaturesWrath, data.EnchantmentTranquility, data.EnchantmentLifeForce:
				for i, r := range []data.MagicType{first, second} {
					if e == data.EnchantmentEvilOmens && (r == data.LifeMagic || r == data.NatureMagic) {
						score += 300 / (i + 1)
					}
					if e == data.EnchantmentNaturesWrath && (r == data.DeathMagic || r == data.ChaosMagic) {
						score += 400 / (i + 1)
					}
					if e == data.EnchantmentTranquility && r == data.ChaosMagic || e == data.EnchantmentLifeForce && r == data.DeathMagic {
						score += 500 / (i + 1)
					}
				}
			}
		}
	}
	return score
}

func (a *spellPlan) groups() [categories]int {
	var w [categories]int
	p := a.p
	w[idle] = 1
	w[summon] = 100 + 10*p.FreeHeroSlots()
	if a.node {
		w[summon] += 30
	}
	if p.AIMagic.Strategy == favorSummons {
		w[summon] += 30
	}
	if p.Wizard.RetortEnabled(data.RetortConjurer) || p.Wizard.RetortEnabled(data.RetortChanneler) {
		w[summon] = w[summon] * 3 / 2
	}
	if home := p.FindSummoningCity(); home != nil && !home.HasFortress() {
		w[summon] *= 5
	}
	if a.has("Disenchant True") || a.has("Disenchant Area") {
		w[disenchant] = a.disenchantWeight()
	}
	if a.has("Disjunction True") || a.has("Disjunction") {
		w[disjoin] = a.disjunctionWeight()
	}
	if a.has("Spell of Mastery") {
		w[mastery] = 500
	}
	w[attack] = a.attackWeight()
	if a.any(8, 27) {
		w[improve] = 5
		if a.human != nil && a.human.IsAwareOf(p) {
			w[improve] = 50
		}
	}
	if a.any(51, 73, 37, 66) {
		w[improve] = 150
	}
	if a.any(6, 25, 48, 71) {
		if a.turn >= 50 {
			w[support] = 100
		}
		if a.turn >= 200 {
			w[support] = 200
		}
	}
	if a.any(7, 26, 50, 72, 10, 29, 53, 75, 18) {
		if a.turn > 20 && a.turn < 200 {
			w[support] += (250 - a.turn) / 2
		} else {
			w[support] += 25
		}
	}
	if p.AIMagic.CircleTimer < 0 && a.has("Summoning Circle") && circleDestination(p, a.world) != nil {
		w[circle] = 100
	}
	if p.Mana < 200 {
		return w
	}
	first, second := data.MagicNone, data.MagicNone
	if a.human != nil {
		first, second = spellRealms(a.human)
	}
	has := func(r data.MagicType) bool { return r == first || r == second }
	for _, name := range []string{"Herb Mastery", "Aura of Majesty", "Spell Binding", "Great Wasting", "Chaos Surge", "Doom Mastery", "Meteor Storm", "Armageddon", "Just Cause", "Holy Arms", "Charm of Life", "Crusade", "Great Unsummoning", "Death Wish", "Eternal Night", "Zombie Mastery"} {
		if a.available(name) {
			w[global] += 100
		}
	}
	if a.available("Wind Mastery") {
		w[global] += 75
	}
	if a.available("Awareness") {
		w[global] += 500
	}
	if w[global] > 400 {
		w[global] = 300
	}
	if a.moreMyrran && a.available("Planar Seal") {
		w[global] += 50
	}
	if a.available("Suppress Magic") {
		w[suppress] += 100
	}
	if a.available("Nature's Wrath") && (has(data.ChaosMagic) || has(data.DeathMagic)) {
		w[suppress] += 100
	}
	if a.available("Life Force") && has(data.DeathMagic) {
		w[suppress] += 100
	}
	if a.available("Tranquility") && has(data.ChaosMagic) {
		w[suppress] += 100
	}
	if a.available("Evil Omens") && (has(data.LifeMagic) || has(data.NatureMagic)) {
		w[suppress] += 100
	}
	return w
}

// These are planning priorities, separate from the prices charged at cast.
var supportScores = map[string]int{
	"Resist Elements": 5, "Stone Skin": 15, "Elemental Armor": 5, "Iron Skin": 30, "Regeneration": 10,
	"Resist Magic": 5, "Magic Immunity": 20, "Flame Blade": 30, "Eldritch Weapon": 15, "Immolation": 10,
	"Holy Weapon": 10, "Bless": 5, "Holy Armor": 10, "Heroism": 10, "True Sight": 5, "Invulnerability": 20,
	"Lionheart": 30, "Righteousness": 5, "Cloak of Fear": 10, "Wraith Form": 5, "Water Walking": 30,
	"Path Finding": 5, "Flight": 25, "Wind Walking": 50, "Endurance": 10, "Plane Shift": 20, "Planar Travel": 5,
	"Nature's Cures": 5, "Enchant Road": 10, "Spell Lock": 10, "Invisiblity": 40, "Chaos Channels": 25,
	"Lycanthropy": 25, "Black Channels": 25, "Guardian Wind": 10, "Giant Strength": 10,
}

var attackDivisors = map[string]int{
	"Ice Storm": 10, "Earthquake": 10, "Spell Blast": 2, "Stasis": 5, "Time Stop": 10, "Corruption": 5,
	"Fire Storm": 10, "Raise Volcano": 10, "Chaos Rift": 3, "Call the Void": 2, "Famine": 5, "Warp Node": 3,
	"Black Wind": 10, "Drain Power": 5, "Evil Presence": 5, "Subversion": 10, "Pestilence": 2, "Cursed Lands": 5, "Cruel Unminding": 5,
}

func (a *spellPlan) help(s spellbook.Spell) int {
	score := supportScores[s.Name]
	if score <= 0 {
		return 0
	}
	p := a.p
	switch s.Name {
	case "Nature's Cures":
		if CureTarget(p) == nil {
			return 0
		}
	case "Enchant Road":
		if _, ok := roadTown(p, a.world); !ok {
			return 0
		}
	case "Plane Shift":
		if a.active(data.EnchantmentPlanarSeal) || ShiftTarget(p, a.world) == nil {
			return 0
		}
	default:
		if s.Name == "Chaos Channels" && p.HasEnchantment(data.EnchantmentDoomMastery) || s.Name == "Lycanthropy" && p.HasEnchantment(data.EnchantmentZombieMastery) || UnitTarget(p, s) == nil {
			return 0
		}
	}
	return score
}

func (a *spellPlan) townScore(s spellbook.Spell) int {
	var score int
	switch s.Name {
	case "Change Terrain", "Transmute":
		if _, ok := improveTerrain(a.p, a.world, s.Name); !ok {
			return 0
		}
		if s.Name == "Transmute" {
			return 200
		}
		return 50
	case "Wall of Stone":
		score = a.turn / 6
	case "Earth Gate", "Move Fortress":
		score = a.turn / 15
	case "Gaia's Blessing", "Inspirations", "Prosperity":
		score = 300
	case "Spell Ward", "Consecration", "Flying Fortress", "Dark Rituals":
		score = 100
	case "Wall of Fire", "Wall of Darkness", "Cloud of Shadow":
		score = a.turn / 20
	case "Heavenly Light":
		score = a.turn / 25
	case "Stream of Life":
		score = a.turn / 10
	case "Altar of Battle":
		score = 50
	default:
		return 0
	}
	if c, _ := FriendlyTown(a.p, a.world, s, a.roll); c == nil {
		return 0
	}
	return score
}

func (a *spellPlan) attackScore(s spellbook.Spell) int {
	div := attackDivisors[s.Name]
	if div == 0 {
		return 0
	}
	p := a.p
	switch s.Name {
	case "Time Stop":
		if p.Mana < 3000 || p.HasEnchantment(data.EnchantmentTimeStop) {
			return 0
		}
	case "Stasis", "Black Wind", "Fire Storm", "Ice Storm":
		if EnemyArmy(p, a.world, s.Name == "Stasis") == nil {
			return 0
		}
	case "Drain Power", "Spell Blast", "Cruel Unminding", "Subversion":
		found := false
		for _, v := range a.foes {
			if v.CastingSpell.Valid() && v.SpellBlastPrice(true) <= p.Mana-50 {
				found = true
				break
			}
		}
		if !found {
			return 0
		}
	case "Raise Volcano", "Corruption", "Warp Node":
		if s.Name == "Raise Volcano" && p.HasEnchantment(data.EnchantmentArmageddon) {
			return 0
		}
		if _, ok := TileTarget(p, a.world, s, a.roll); !ok {
			return 0
		}
	default:
		if EnemyTown(p, a.world, s) == nil {
			return 0
		}
	}
	return s.CastCost / div
}

func (a *spellPlan) summoningScore(s spellbook.Spell) int {
	p := a.p
	if p.FindSummoningCity() == nil {
		return 0
	}
	switch s.Name {
	case "Guardian Spirit", "Magic Spirit":
		if !a.node {
			return 0
		}
		if s.Name == "Guardian Spirit" {
			return 200
		}
		if a.has("Guardian Spirit") {
			return 0
		}
		return 100
	case "Enchant Item", "Create Artifact":
		score := 20
		if s.Name == "Create Artifact" {
			score += 10
		}
		if p.Wizard.RetortEnabled(data.RetortArtificer) {
			score += 10
		}
		return score
	case "Resurrection":
		if p.FreeHeroSlots() > 0 && len(p.GetDeadHeroes()) > 0 {
			return 100
		}
		return 0
	case "Incarnation", "Summon Champion", "Summon Hero":
		if p.FreeHeroSlots() == 0 {
			return 0
		}
		// 1.31 tests unit 39 (Barbarian Spearmen) instead of the Chosen.
		if a.has("Incarnation") && a.barbarians {
			if s.Name == "Incarnation" {
				return 500
			}
		} else if a.has("Summon Champion") {
			if s.Name == "Summon Champion" {
				return 400
			}
		} else if s.Name == "Summon Hero" {
			return 200
		}
		return 0
	case "Floating Island":
		if a.transports >= min(10, a.turn/60) {
			return 0
		}
		if _, ok := island(p, a.world, a.roll); !ok {
			return 0
		}
		v := s.CastCost / 5
		return v * v
	case "Nagas":
		return 0
	case "Storm Giant":
		return s.CastCost / 10
	case "Cockatrices":
		return s.CastCost / 5
	}
	if !s.IsSummoning() {
		return 0
	}
	v := s.CastCost / 10
	return v * v
}

func (a *spellPlan) globalScore(s spellbook.Spell, group int) int {
	if !a.available(s.Name) {
		return 0
	}
	switch s.Name {
	case "Nature's Wrath", "Tranquility", "Life Force", "Evil Omens":
		if group == suppress {
			return s.CastCost / 10
		}
	case "Planar Seal":
		if group == global && a.moreMyrran {
			return s.CastCost / 20
		}
	case "Spell Binding":
		if owner, _ := GlobalTarget(a.p, a.others, true); group == global && owner != nil {
			return s.CastCost / 10
		}
	case "Herb Mastery", "Wind Mastery", "Aura of Majesty", "Great Unsummoning", "Suppress Magic", "Great Wasting", "Chaos Surge", "Doom Mastery", "Meteor Storm", "Armageddon", "Just Cause", "Holy Arms", "Charm of Life", "Crusade", "Eternal Night", "Death Wish", "Zombie Mastery", "Awareness":
		if group == global {
			return s.CastCost / 10
		}
	}
	return 0
}

func (a *spellPlan) active(e data.Enchantment) bool {
	if a.p.HasEnchantment(e) {
		return true
	}
	for _, other := range a.others {
		if other.HasEnchantment(e) {
			return true
		}
	}
	return false
}

// Suppression only changes the lottery. The actual counter and spell
// cost are calculated independently by the normal casting machinery.
func (a *spellPlan) adjust(s spellbook.Spell, w int) int {
	switch s.Magic {
	case data.LifeMagic, data.NatureMagic:
		if a.active(data.EnchantmentEvilOmens) {
			if s.Name == "Giant Strength" {
				return w / 2
			}
			return w * 2 / 3
		}
	case data.ChaosMagic, data.DeathMagic:
		// Corruption precedes the affected Chaos entries in the attack table.
		if s.Name == "Corruption" {
			return w
		}
		counter := data.EnchantmentLifeForce
		if s.Magic == data.ChaosMagic {
			counter = data.EnchantmentTranquility
		}
		if a.active(data.EnchantmentNaturesWrath) || a.active(counter) {
			if w < 20 {
				return 0
			}
			if w < 50 {
				return w / 3
			}
			return w / 2
		}
	}
	return w
}

func (a *spellPlan) pick(group int) spellbook.Spell {
	switch group {
	case mastery:
		return a.known["Spell of Mastery"]
	case disenchant:
		if _, ok := dispelTarget(a.p, a.world, a.roll); !ok {
			return spellbook.Spell{}
		}
		if a.has("Disenchant True") {
			return a.known["Disenchant True"]
		}
		return a.known["Disenchant Area"]
	case disjoin:
		if owner, _ := GlobalTarget(a.p, a.others, false); owner == nil {
			return spellbook.Spell{}
		}
		if a.has("Disjunction True") {
			return a.known["Disjunction True"]
		}
		return a.known["Disjunction"]
	case circle:
		return a.known["Summoning Circle"]
	case idle, -1:
		return spellbook.Spell{}
	}
	var candidates []spellbook.Spell
	var weights []int
	for _, s := range a.p.KnownSpells.Spells {
		if !a.has(s.Name) {
			continue
		}
		var score int
		switch group {
		case summon:
			score = a.summoningScore(s)
		case support:
			score = a.help(s)
		case improve:
			score = a.townScore(s)
		case attack:
			score = a.attackScore(s)
		case suppress, global:
			score = a.globalScore(s, group)
		}
		if score > 0 {
			candidates = append(candidates, s)
			weights = append(weights, a.adjust(s, score))
		}
	}
	if i := classicDraw(weights, a.roll); i >= 0 {
		return candidates[i]
	}
	return spellbook.Spell{}
}

// ChooseOrder runs once per planning pass. An empty or unaffordable
// choice leaves casting skill available for tactical spells.
func ChooseOrder(p *player.Player, world player.AIServices, roll func(int) int) spellbook.Spell {
	if p.Skip || p.Defeated || p.IsNeutral() || p.IsHuman() || p.CastingSpell.Valid() || p.MagicSuspended() || p.FindFortressCity() == nil {
		return spellbook.Spell{}
	}
	a := makePlan(p, world, roll)
	w := a.groups()
	s := a.pick(classicDraw(w[:], roll))
	if s.Valid() && s.CastCost/50 <= p.Mana/10+projectedMana(p, world) {
		return s
	}
	return spellbook.Spell{}
}

// Rivals cancel incompatible globals after planning, including enchantments
// they have taken with Spell Binding. An empty reserve ends all globals.
func ReviewGlobals(p *player.Player) bool {
	first, second := spellRealms(p)
	has := func(r data.MagicType) bool { return first == r || second == r }
	changed := false
	for _, e := range p.GlobalEnchantments.Values() {
		// The 1.31 time lock survives the AI review until the 200 mana
		// check, even if the wizard just spent its last crystal.
		remove := p.Mana == 0 && e != data.EnchantmentTimeStop
		switch e {
		case data.EnchantmentEternalNight:
			remove = remove || !has(data.DeathMagic)
		case data.EnchantmentEvilOmens:
			remove = remove || has(data.NatureMagic) || has(data.LifeMagic)
		case data.EnchantmentChaosSurge:
			remove = remove || !has(data.ChaosMagic)
		case data.EnchantmentLifeForce:
			remove = remove || has(data.DeathMagic)
		case data.EnchantmentTranquility:
			remove = remove || has(data.ChaosMagic)
		}
		if remove {
			p.RemoveEnchantment(e)
			changed = true
		}
	}
	return changed
}
