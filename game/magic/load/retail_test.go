package load

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

// Optional read-only comparison with the player's own Classic installation.
// Offsets are specific to this build. Never record or generate fixtures from it.
func retail131(t *testing.T) ([]byte, *lbx.LbxCache) {
	t.Helper()
	path := os.Getenv("MOM_DATA")
	if path == "" {
		t.Skip("set MOM_DATA to the Classic DOS directory for retail comparisons")
	}
	exe, err := os.ReadFile(filepath.Join(path, "WIZARDS.EXE"))
	if os.IsNotExist(err) {
		t.Skip("Classic executable unavailable")
	}
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(exe)) != "83e273105b49ebb758b041c965298e45d491513e448e84ede2c6152232ad4e3d" {
		t.Skip("unknown executable layout")
	}
	return exe, lbx.CacheFromPath(path)
}

func TestRetailRacialBuildings(t *testing.T) {
	exe, cache := retail131(t)
	info, err := building.ReadBuildingInfo(cache)
	if err != nil {
		t.Fatal(err)
	}
	for raceID := 0; raceID < 14; raceID++ {
		race := fromRaceValue(raceID)
		options := building.RacialBuildings(race)
		row := exe[0x2b226+raceID*24:][:24]
		var excluded []int
		for n := range int(binary.LittleEndian.Uint16(row[2:])) {
			excluded = append(excluded, int(binary.LittleEndian.Uint16(row[4+2*n:])))
		}
		for _, b := range building.Buildings() {
			if b == building.BuildingHousing || b == building.BuildingTradeGoods {
				continue
			}
			allowed := true
			for _, dependency := range info.TransitiveDependencies(b) {
				if slices.Contains(excluded, info.GetBuildingIndex(dependency)) {
					allowed = false
				}
			}
			if options.Contains(b) != allowed {
				t.Errorf("%s %s: expected availability %t", race, info.Name(b), allowed)
			}
		}
	}
}

func TestRetailUnits(t *testing.T) {
	exe, _ := retail131(t)
	var info building.BuildingInfos
	heroes := map[units.UnitId]hero.HeroType{}
	for _, h := range hero.AllHeroTypes() {
		heroes[h.GetUnit().GetId()] = h
	}
	roster := map[units.UnitId]bool{}
	for _, u := range units.AllUnits {
		if roster[u.GetId()] {
			t.Errorf("duplicate %v", u.GetId())
		}
		roster[u.GetId()] = true
	}
	for i := range 198 {
		r := exe[0x2963c+36*i:][:36]
		u := units.FromRoster(i)
		race := fromRaceValue(int(r[13]))
		if i == 72 || i == 131 {
			// Unreachable Engineer and Magician slots. Neither race can meet
			// all of the training prerequisites.
			if !u.IsNone() {
				t.Errorf("inactive slot %d present", i)
			}
			allowed := building.RacialBuildings(race)
			possible := true
			for _, b := range building.Buildings() {
				if slices.Contains(r[14:16], byte(info.GetBuildingIndex(b))) && !allowed.Contains(b) {
					possible = false
				}
			}
			if possible {
				t.Errorf("inactive slot %d has no excluded prerequisite", i)
			}
			continue
		}
		id := units.UnitId{LbxFile: fmt.Sprintf("units%d.lbx", 1+i/120), Index: i % 120}
		if u.GetId() != id || !roster[id] {
			t.Errorf("slot %d: missing %v or invalid save mapping %v", i, id, u.GetId())
			continue
		}
		delete(roster, id)
		check := func(field string, got, want any) {
			if got != want {
				t.Errorf("%d %s %s = %v, want %v", i, u.Name, field, got, want)
			}
		}
		cost := int(binary.LittleEndian.Uint16(r[10:]))
		check("value", u.StrategicCost(), cost)
		checkUnitTraits(u, r, check)
		if i < 35 {
			check("race", u.Race, data.RaceHero)
			if i == 34 {
				// Torin remains a hero. His retail race byte also supplies
				// the realm used by battle-wide light and darkness.
				check("Life unit", r[13], byte(19))
				check("realm", u.Realm, data.LifeMagic)
			} else {
				h, ok := heroes[id]
				if !ok {
					t.Errorf("missing hero %s", u.Name)
				}
				check("hire fee", hero.MakeHeroSimple(h).BaseHireFee(), cost)
			}
		} else {
			if i < 154 {
				if r[13] == 14 {
					race = data.RaceAll
				}
				check("race", u.Race, race)
				check("cost", u.ProductionCost, cost)
				check("discountable", u.ProductionCostReduction, r[31]&64 == 0 && r[20] == 0 && r[28]&6 == 0)
				var got, want []int
				for _, b := range u.RequiredBuildings {
					got = append(got, info.GetBuildingIndex(b))
				}
				for _, b := range r[14:16] {
					if b != 0 {
						want = append(want, int(b))
					}
				}
				slices.Sort(got)
				slices.Sort(want)
				if !slices.Equal(got, want) {
					t.Errorf("slot %d %s requirements %v, want %v", i, u.Name, got, want)
				}
			} else {
				check("race", u.Race, data.RaceFantastic)
				realms := []data.MagicType{data.ArcaneMagic, data.NatureMagic, data.SorceryMagic, data.ChaosMagic, data.LifeMagic, data.DeathMagic}
				check("realm", u.Realm, realms[r[13]-15])
			}
		}
		gold, food, mana := 0, 0, 0
		switch {
		case i == 34:
			mana = (cost + 49) / 50 // summoned champion
		case i < 154:
			if i >= 35 {
				food = 1
			}
			// NEXTTURN patches the on-disk wages before play.
			if u.Name != "Spearmen" && !(race == data.RaceDwarf && u.Name == "Swordsmen") && !u.HasAbility(data.AbilityNoble) {
				gold = (cost + 49) / 50
			}
		default:
			// A tactical summon never reaches the monthly payroll. If the
			// same type persists on the map it pays the ordinary table rate.
			mana = int(r[12])
		}
		check("gold", u.UpkeepGold, gold)
		check("food", u.UpkeepFood, food)
		check("mana", u.UpkeepMana, mana)
		checkRetailStats(u, r, check)
	}
	if len(roster) > 0 {
		t.Errorf("unmapped units %v", roster)
	}
}

// Compare the overland target filter to the raw type flags, without
// passing through the game's conversion of innate abilities.
func TestRetailOverlandEnchantments(t *testing.T) {
	exe, cache := retail131(t)
	book, err := spellbook.ReadSpellsFromCache(cache)
	if err != nil {
		t.Fatal(err)
	}
	cases := 0
	for _, s := range book.OverlandSpells().Spells {
		if s.SpellType != 1 && s.SpellType != 15 {
			continue
		}
		e := s.GetUnitEnchantment()
		if e == data.UnitEnchantmentNone {
			t.Fatalf("missing overland effect for %s", s.Name)
		}
		for i := range 198 {
			raw := units.FromRoster(i)
			if raw.IsNone() {
				continue
			}
			record := exe[0x2963c+36*i:][:36]
			flags := binary.LittleEndian.Uint16(record[30:])
			innate := false
			switch e {
			case data.UnitEnchantmentImmolation:
				innate = record[28]&8 != 0
			case data.UnitEnchantmentCloakOfFear:
				innate = record[28]&32 != 0
			case data.UnitEnchantmentTrueSight:
				innate = record[26]&8 != 0
			case data.UnitEnchantmentMagicImmunity:
				innate = record[26]&32 != 0
			case data.UnitEnchantmentPlanarTravel:
				innate = flags&4 != 0
			case data.UnitEnchantmentInvisibility:
				innate = flags&64 != 0
			case data.UnitEnchantmentWraithForm:
				innate = flags&0x800 != 0
			case data.UnitEnchantmentWindWalking:
				innate = flags&0x1000 != 0
			case data.UnitEnchantmentRegeneration:
				innate = flags&0x2000 != 0
			}
			u := units.MakeOverworldUnit(raw, 0, 0, data.PlaneArcanus)
			check := func(mode string, want bool) {
				cases++
				if units.AcceptsOverlandSpell(u, s) != want {
					t.Errorf("%s on %s slot %d (%s), want allowed=%t", s.Name, raw.Name, i, mode, want)
				}
			}
			normalOnly := s.SpellType == 15 || e == data.UnitEnchantmentBlackChannels
			check("base", !innate && (!normalOnly || flags&1 == 0))
			u.SetUndead()
			check("undead", !innate && s.SpellType != 15)
			u.AddEnchantment(e)
			check("duplicate", false)
		}
	}
	if cases != 31*196*3 {
		t.Fatalf("unexpected coverage of overland enchantments: %d checks", cases)
	}
}

func checkRetailStats(u units.Unit, r []byte, check func(string, any, any)) {
	check("melee", u.MeleeAttackPower, int(r[2]))
	check("ammo", u.RangedAttacks, int(r[5]))
	check("defense", u.Defense, int(r[7]))
	check("resistance", u.Resistance, int(r[8]))
	check("moves", 2*u.MovementSpeed, int(r[9]))
	check("health", u.HitPoints, int(r[18]))
	check("figures", u.Count, int(r[21]))
	check("sailing", u.Sailing, r[24]&2 != 0)
	check("flight", u.Flying, r[24]&8 != 0)
	check("swimming", u.Swimming && !u.Sailing && !u.HasAbility(data.AbilityNonCorporeal), r[24]&4 != 0)
	check("construction", u.HasAbility(data.AbilityConstruction), r[22] != 0)
	check("transport", int(u.GetAbilityValue(data.AbilityTransport)), int(r[20]))
	check("to hit", int(u.GetAbilityValue(data.AbilityToHit)), 10*int(r[6]))
	check("scout", max(1, int(u.GetAbilityValue(data.AbilityScouting))), max(1, int(r[19])))
	switch kind := r[4]; {
	case kind < 100:
		check("ranged", u.RangedAttackPower, int(r[3]))
		groups := map[byte]units.Damage{1: units.DamageRangedBoulder, 2: units.DamageRangedPhysical, 3: units.DamageRangedMagical}
		check("damage group", u.RangedAttackDamageType, groups[kind/10])
	case kind <= 102:
		specials := []data.AbilityType{data.AbilityThrown, data.AbilityFireBreath, data.AbilityLightningBreath}
		check("special", int(u.GetAbilityValue(specials[kind-100])), int(r[3]))
	case kind <= 105:
		check("gaze attack strength", u.BaseGazeStrength(), int(r[3]))
		check("stoning gaze", u.HasAbility(data.AbilityStoningGaze), kind != 105)
		check("death gaze", u.HasAbility(data.AbilityDeathGaze), kind != 103)
		check("doom gaze", u.HasAbility(data.AbilityDoomGaze), kind == 104)
	default:
		check("ranged", u.RangedAttackPower, 0)
	}
	for offset, abilities := range map[int][]data.AbilityType{
		24: {0, 0, 0, 0, data.AbilityTeleporting, data.AbilityForester, data.AbilityMountaineer, data.AbilityMerging},
		26: {data.AbilityFireImmunity, data.AbilityStoningImmunity, data.AbilityMissileImmunity, data.AbilityIllusionsImmunity, data.AbilityColdImmunity, data.AbilityMagicImmunity, data.AbilityDeathImmunity, data.AbilityPoisonImmunity, data.AbilityWeaponImmunity, 0, data.AbilityLucky},
		28: {data.AbilityHealingSpell, data.AbilityFireballSpell, data.AbilityDoomBoltSpell, data.AbilityImmolation, data.AbilityWebSpell, data.AbilityCauseFear, data.AbilityResistanceToAll, data.AbilityHolyBonus},
		30: {0, data.AbilityLargeShield, data.AbilityPlaneShift, data.AbilityWallCrusher, data.AbilityHealer, data.AbilityCreateOutpost, data.AbilityInvisibility, data.AbilityCreateUndead, data.AbilityLongRange, 0, data.AbilityMeld, data.AbilityNonCorporeal, data.AbilityWindWalking, data.AbilityRegeneration, data.AbilityPurify, data.AbilityNegateFirstStrike},
		32: {data.AbilityArmorPiercing, data.AbilityFirstStrike, data.AbilityPoisonTouch, data.AbilityLifeSteal, 0, 0, data.AbilityIllusion, data.AbilityStoningTouch, 0, data.AbilityDeathTouch, 0, data.AbilityDispelEvil},
	} {
		flags := binary.LittleEndian.Uint16(r[offset:])
		for bit, a := range abilities {
			if a == data.AbilityNone {
				continue
			}
			has := u.HasAbility(a)
			if a == data.AbilityMountaineer || a == data.AbilityForester {
				has = has || u.HasAbility(data.AbilityPathfinding)
			}
			check(fmt.Sprintf("ability %d.%d", offset, bit), has, flags&(1<<bit) != 0)
		}
	}
	for _, ability := range []data.AbilityType{data.AbilityPoisonTouch, data.AbilityStoningTouch, data.AbilityStoningGaze, data.AbilityDeathGaze, data.AbilityLifeSteal, data.AbilityHolyBonus, data.AbilityResistanceToAll} {
		if u.HasAbility(ability) {
			special := int(int8(r[23]))
			if ability != data.AbilityLifeSteal {
				special = max(special, -special)
			}
			check(fmt.Sprintf("special value %v", ability), int(u.GetAbilityValue(ability)), special)
		}
	}
	check("summons", int(u.GetAbilityValue(data.AbilitySummonDemons)), int(r[27]>>3)&3)
	if u.Race == data.RaceFantastic {
		check("caster", int(u.GetAbilityValue(data.AbilityCaster)), 20*(int(r[27]>>5)&3))
	}
}

// Ranged type is at byte offset four in the unit record. Compare
// the presentation independently of damage group and magical realm. The
// last two types enter the same branch of the 1.31 missile switch.
func TestRetailMissiles(t *testing.T) {
	exe, cache := retail131(t)
	pairs := map[byte]struct{ first, sound int }{
		10: {32, 15}, 11: {112, 16}, 20: {8, 17}, 21: {40, 18},
		30: {0, 19}, 31: {16, 20}, 32: {24, 21}, 33: {48, 22},
		34: {56, 23}, 35: {72, 24}, 36: {80, 25}, 37: {88, 26}, 38: {88, 26},
	}
	l, err := cache.GetLbxFile("cmbmagic.lbx")
	if err != nil {
		t.Fatal(err)
	}
	checked := map[int]bool{}
	shooters := 0
	for i := range 198 {
		u := units.FromRoster(i)
		if u.IsNone() {
			continue
		}
		kind := exe[0x2963c+i*36+4]
		want, ok := pairs[kind]
		if !ok {
			if u.Missile != units.NoMissile || u.RangedAttackPower > 0 {
				t.Errorf("slot %d %s kind %d: unexpected missile", i, u.Name, kind)
			}
			continue
		}
		shooters++
		if u.Missile.SoundIndex() != want.sound {
			t.Errorf("slot %d %s: sound %d, want %d", i, u.Name, u.Missile.SoundIndex(), want.sound)
		}
		for dir := units.FacingUp; dir <= units.FacingUpLeft; dir++ {
			idx := u.Missile.SpriteIndex(dir)
			if idx != want.first+int(dir) {
				t.Errorf("slot %d %s facing %d: projectile %d, want %d", i, u.Name, dir, idx, want.first+int(dir))
				continue
			}
			if !checked[idx] {
				frames, err := l.ReadImages(idx)
				if err != nil || len(frames) != 4 {
					t.Fatalf("projectile %d, %d frames: %v", idx, len(frames), err)
				}
				checked[idx] = true
			}
		}
	}
	if shooters != 68 || len(checked) != 11*8 {
		t.Fatalf("checked %d shooters and %d animations", shooters, len(checked))
	}
}

// Compare the base template before promotions, magic, items or random
// hero powers. A zero placeholder skips a display or multi-bit field.
func checkUnitTraits(u units.Unit, r []byte, check func(string, any, any)) {
	value := func(a data.AbilityType) int { return int(u.GetAbilityValue(a)) }
	check("figures", u.Count, int(r[21]))
	check("hits", u.HitPoints, int(r[18]))
	check("melee", u.MeleeAttackPower, int(r[2]))
	check("ammo", u.RangedAttacks, int(r[5]))
	check("hit bonus", value(data.AbilityToHit), 10*int(r[6]))
	check("defense", u.Defense, int(r[7]))
	check("resistance", u.Resistance, int(r[8]))
	check("half moves", 2*u.MovementSpeed, int(r[9]))
	check("transport", value(data.AbilityTransport), int(r[20]))
	check("scout", max(1, value(data.AbilityScouting)), int(r[19]))
	crew := 0
	if u.HasAbility(data.AbilityConstruction) {
		crew = 1
		if u.Race == data.RaceDwarf {
			crew++
		}
	}
	check("construction", crew, int(r[22]))
	check("sailing", u.Sailing, r[24]&2 != 0)
	check("flying", u.Flying, r[24]&8 != 0)
	// Ships and spirits can cross water without a natural swim flag.
	traveler := units.MakeOverworldUnit(u, 0, 0, data.PlaneArcanus)
	check("water travel", !traveler.IsLandWalker(), r[24]&14 != 0 || r[31]&8 != 0)
	check("fantastic", u.Race == data.RaceFantastic, r[30]&1 != 0)
	if u.Race != data.RaceHero {
		check("caster", value(data.AbilityCaster), int(r[27]>>5&3)*20)
	}
	check("demons", value(data.AbilitySummonDemons), int(r[27]>>3&3))

	flags := func(offset int, abilities ...data.AbilityType) {
		word := binary.LittleEndian.Uint16(r[offset:])
		for bit, a := range abilities {
			if a == data.AbilityNone {
				continue
			}
			active := u.HasAbility(a)
			if a == data.AbilityForester || a == data.AbilityMountaineer {
				active = active || u.HasAbility(data.AbilityPathfinding)
			}
			check(fmt.Sprintf("trait %d.%d", offset, bit), active, word&(1<<bit) != 0)
		}
	}
	flags(24, 0, 0, 0, 0, data.AbilityTeleporting, data.AbilityForester, data.AbilityMountaineer, data.AbilityMerging)
	flags(26, data.AbilityFireImmunity, data.AbilityStoningImmunity, data.AbilityMissileImmunity,
		data.AbilityIllusionsImmunity, data.AbilityColdImmunity, data.AbilityMagicImmunity,
		data.AbilityDeathImmunity, data.AbilityPoisonImmunity, data.AbilityWeaponImmunity, 0, data.AbilityLucky)
	flags(28, data.AbilityHealingSpell, data.AbilityFireballSpell, data.AbilityDoomBoltSpell,
		data.AbilityImmolation, data.AbilityWebSpell, data.AbilityCauseFear, data.AbilityResistanceToAll, data.AbilityHolyBonus)
	flags(30, 0, data.AbilityLargeShield, data.AbilityPlaneShift, data.AbilityWallCrusher, data.AbilityHealer,
		data.AbilityCreateOutpost, data.AbilityInvisibility, data.AbilityCreateUndead, data.AbilityLongRange,
		0, data.AbilityMeld, data.AbilityNonCorporeal, data.AbilityWindWalking, data.AbilityRegeneration,
		data.AbilityPurify, data.AbilityNegateFirstStrike)
	flags(32, data.AbilityArmorPiercing, data.AbilityFirstStrike, data.AbilityPoisonTouch, data.AbilityLifeSteal,
		0, 0, data.AbilityIllusion, data.AbilityStoningTouch, 0, 0, 0, data.AbilityDispelEvil)

	// Breath, throws and gazes reuse the ranged attack byte. The
	// resistance modifier is a different signed byte, even on gazes.
	ranged := u.RangedAttackPower
	switch r[4] {
	case 100:
		ranged = value(data.AbilityThrown)
	case 101:
		ranged = value(data.AbilityFireBreath)
	case 102:
		ranged = value(data.AbilityLightningBreath)
	case 103, 104, 105:
		ranged = u.BaseGazeStrength()
	}
	check("ranged or special", ranged, int(r[3]))
	for _, a := range []data.AbilityType{data.AbilityResistanceToAll, data.AbilityHolyBonus, data.AbilityPoisonTouch,
		data.AbilityLifeSteal, data.AbilityStoningTouch, data.AbilityDeathGaze, data.AbilityStoningGaze} {
		if u.HasAbility(a) {
			mod := int(int8(r[23]))
			if mod < 0 && a != data.AbilityLifeSteal {
				mod = -mod
			}
			check("special modifier", value(a), mod)
		}
	}
}

// The spell record's effect number indexes a separate price table. A
// Summoning Circle is a building and Spell Ward has five realm-specific slots.
func TestRetailEnchantmentUpkeep(t *testing.T) {
	exe, cache := retail131(t)
	book, err := spellbook.ReadSpellsFromCache(cache)
	if err != nil {
		t.Fatal(err)
	}
	var cities [25]data.CityEnchantment
	var globals [24]data.Enchantment
	for _, s := range book.OverlandSpells().Spells {
		switch s.SpellType {
		case 2, 3:
			if s.Name != "Summoning Circle" {
				cities[s.Summoned] = data.GetCityEnchantmentByName(s.Name)
			}
		case 5:
			if s.Name == "Spell Ward" {
				copy(cities[s.Summoned:], []data.CityEnchantment{data.CityEnchantmentNatureWard,
					data.CityEnchantmentSorceryWard, data.CityEnchantmentChaosWard,
					data.CityEnchantmentLifeWard, data.CityEnchantmentDeathWard})
			}
		case 9:
			globals[s.Summoned] = data.GetEnchantmentByName(s.Name)
		}
	}
	check := func(table string, offset, i, got int) {
		t.Helper()
		want := int(binary.LittleEndian.Uint16(exe[0x294a0+offset+2*i:]))
		if got != want {
			t.Errorf("%s effect %d upkeep %d, want %d", table, i, got, want)
		}
	}
	for i, e := range data.UnitEnchantmentSlots() {
		if e == data.UnitEnchantmentNone {
			t.Errorf("missing unit effect %d", i)
		}
		// The 1.31 area dispel initializes its local spell IDs in bit
		// order. Check the IDs as well as the often identical upkeep.
		id := int(binary.LittleEndian.Uint16(exe[0xb20f4+0x3e+5*i:]))
		if spell := book.FindById(id); spell.GetUnitEnchantment() != e {
			t.Errorf("unit bit %d maps to %v, want %s", i, e, spell.Name)
		}
		check("unit", 0x1f18, i, e.UpkeepMana())
	}
	if slots := data.CityEnchantmentSlots(); slots != cities {
		t.Errorf("city slot order %v, want %v", slots, cities)
	}
	for i, e := range cities {
		if e == data.CityEnchantmentNone {
			t.Errorf("missing city effect %d", i)
		}
		check("city", 0x1f58, i, e.UpkeepMana())
	}
	check("nightshade", 0x1f58, len(cities), 0)
	for i, e := range globals {
		if e == data.EnchantmentNone {
			t.Errorf("missing world effect %d", i)
		}
		check("world", 0x1f8c, i, e.UpkeepMana())
	}
}
