package load

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/game"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/music"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/settings"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

func TestLegacyMasteryBalance(t *testing.T) {
	spells := map[int]spellbook.Spell{
		213: {Name: "Spell of Mastery", Magic: data.ArcaneMagic, ResearchCost: 52195},
	}
	for _, balance := range []uint16{52339, 52000, 0} {
		p := PlayerData{ResearchingSpellIndex: 213, ResearchSpells: []uint16{213}, ResearchCostRemaining: balance}
		current, progress, offers := p.importStudy(spells)
		if current.ResearchCost-progress != int(balance) || offers.FindByName(current.Name).ResearchCost != current.ResearchCost {
			t.Fatal(balance, current, progress, offers)
		}
	}
}

func TestLegacyMonth(t *testing.T) {
	sample := SaveGame{Difficulty: 4}
	if sample.convertSettings().Difficulty != data.DifficultyImpossible {
		t.Fatal("fifth DOS setting")
	}
	d := PlayerData{Astrology: AstrologyData{MagicPower: 30, SpellResearch: 20, ArmyStrength: 10}, Historian: make([]uint8, 288)}
	d.Historian[0] = 44
	d.Historian[287] = 51
	months := importRatings(300, d)
	if months[12].HistoryValue() != 44 || months[299].HistoryValue() != 51 || months[299].Army != 10 || months[299].TotalPower() != 60 {
		t.Fatal("history")
	}
	m := &game.GameModel{TurnNumber: 170}
	sample.Events = EventData{LastEvent: 161, GoodMoonStatus: 2, GoodMoonDuration: 8, PlagueStatus: 2, PlagueData: -1}
	sample.restoreEvents(m)
	if m.LastEventTurn != 161 || len(m.RandomEvents) != 1 || m.RandomEvents[0].BirthYear != 161 || !m.GoodMoonActive() {
		t.Fatal("events")
	}
}

func TestLegacyCondition(t *testing.T) {
	p := player.MakePlayer(setup.WizardCustom{Banner: data.BannerRed}, false, WorldWidth, WorldHeight, nil, &game.GameModel{})
	for _, tc := range []struct {
		flags         int8
		busy          units.BusyStatus
		months, moves int
	}{
		{0, units.BusyStatusNone, 0, 1},
		{64, units.BusyStatusStasis, 1, 0},
		{-128, units.BusyStatusStasis, 0, 0},
	} {
		u := units.MakeOverworldUnitFromUnit(units.HighMenSwordsmen, 4, 6, data.PlaneArcanus, p.GetBanner(), p.MakeExperienceInfo(), p.MakeUnitEnchantmentProvider())
		restoreCondition(u, UnitData{Moves: 1, Damage: 2, Mutations: tc.flags | 33, Enchantments: 1 << 31})
		if !u.IsUndead() || u.GetWeaponBonus() != data.WeaponMagic || u.GetDamage() != 2 || !u.HasEnchantment(data.UnitEnchantmentInvulnerability) || u.GetBusy() != tc.busy || u.WorkTurns() != tc.months || !u.GetMovesLeft(true).Equals(fraction.Make(tc.moves, 2)) {
			t.Fatal(tc, u.GetMovesLeft(true), u.GetDamage(), u.GetBusy())
		}
	}
}

// Opt in with a local directory of DOS saves. No player data, binary
// fixtures, artwork or converted saves are written by this test.
func TestCircleTimerInNeutralSpellSlots(t *testing.T) {
	s := SaveGame{PlayerData: make([]PlayerData, NumPlayers)}
	if s.circleTimer(1) != 0 {
		t.Fatal("short neutral record should have no countdown")
	}
	slots := make([]uint8, NumSpells)
	s.PlayerData[neutralSlot].SpellsList = slots
	copy(slots[224:], []byte{15, 0, 0xfc, 0xff, 92, 0, 0, 0, 41, 0})
	for i, want := range []int{0, -4, 92, 0, 41, 0} {
		if got := s.circleTimer(i); got != want {
			t.Errorf("wizard %d has timer %d, expected %d", i, got, want)
		}
	}
}

func TestNeutralRaidsInWizardRecord(t *testing.T) {
	raw := make([]byte, 1224)
	raw[0x48], raw[0x50] = 34, 29
	rec, err := loadPlayerData(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	save := SaveGame{PlayerData: make([]PlayerData, NumPlayers)}
	save.PlayerData[neutralSlot] = rec
	g := &game.Game{Model: &game.GameModel{}}
	save.restoreNeutral(g, nil)
	if got := g.Model.GetNeutralPlayer().AIBehavior.(*ai.RaiderAI).Schedule; got != (ai.RaidSchedule{Monsters: 34, Raiders: 29}) {
		t.Fatalf("lost the pending raids: %+v", got)
	}
}

func TestRetailSaveConversion(t *testing.T) {
	dir := os.Getenv("MOM_TEST_SAVES")
	if dir == "" {
		t.Skip("set MOM_TEST_SAVES to a local folder of DOS test saves")
	}
	paths, err := filepath.Glob(filepath.Join(dir, "*.GAM"))
	if err != nil || len(paths) == 0 {
		t.Fatal("DOS saves", err)
	}
	_, cache := retail131(t)
	oldHD := scale.HD
	scale.HD = true
	t.Cleanup(func() { scale.HD = oldHD })
	audio := music.MakeMusic(cache)
	audio.SetMusicEnabled(false)
	for i, path := range paths {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			file, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			save, err := LoadSaveGame(file)
			if err != nil {
				t.Fatal(err)
			}
			options := settings.MakeSettings(cache)
			g := save.Convert(cache, audio, options)
			defer g.Shutdown()
			verifyImported(t, save, g.Model)
			b, err := json.Marshal(game.SerializeModel(g.Model, "test", options))
			if err != nil {
				t.Fatal(err)
			}
			var snapshot game.SerializedGame
			if err := json.Unmarshal(b, &snapshot); err != nil {
				t.Fatal(err)
			}
			restored := game.MakeGameFromSerialized(cache, audio, options, &snapshot)
			defer restored.Shutdown()
			verifyImported(t, save, restored.Model)
			verifyRivalOrders(t, restored.Model)
		})
	}
}

func verifyImported(t *testing.T, save *SaveGame, m *game.GameModel) {
	human := m.GetHumanPlayer()
	for i, used := range save.PremadeItems {
		if used == 1 && m.ArtifactPool.IsAvailable(i) {
			t.Fatalf("used item %d returned to the catalog", i)
		}
	}
	for plane, flags := range [][][]uint8{save.ArcanusMapSquareFlags, save.MyrrorMapSquareFlags} {
		world := m.GetMap(data.Plane(plane))
		for x, column := range flags {
			for y, value := range column {
				extras := world.ExtraMap[image.Pt(x, y)]
				road, hasRoad := extras[maplib.ExtraKindRoad].(*maplib.ExtraRoad)
				if world.HasCorruption(x, y) != (value&32 != 0) || hasRoad != (value&24 != 0) || hasRoad && road.Enchanted != (value&16 != 0) {
					t.Fatal("road or corruption changed", plane, x, y)
				}
				volcano, exists := extras[maplib.ExtraKindVolcano].(*maplib.ExtraVolcano)
				if exists != (terrain.GetTile(world.Map.Terrain[x][y]).TerrainType() == terrain.Volcano) {
					t.Fatal("missing or spurious volcano", plane, x, y)
				}
				if owner := int(value&7) - 1; exists && owner >= 0 && owner < len(m.Players) && volcano.CastingWizard != m.Players[owner] {
					t.Fatal("wrong volcano owner", plane, x, y)
				}
			}
		}
	}
	for i, record := range save.Nodes {
		n := m.GetMap(data.Plane(record.Plane)).GetMagicNode(int(record.X), int(record.Y))
		var owner maplib.Wizard
		if record.Owner >= 0 {
			owner = m.Players[record.Owner]
		}
		if n == nil || n.MeldingWizard != owner || n.Warped != (record.Flags&1 != 0) ||
			n.WarpedOwner != nil || n.GuardianSpiritMeld != (record.Flags&2 != 0) || len(n.Zone) != int(record.Power) {
			t.Fatal("node control, flags or power changed", i)
		}
		for j := range record.Power {
			if !n.ContainsPoint(int(record.AuraX[j])-int(record.X), int(record.AuraY[j])-int(record.Y)) {
				t.Fatal("missing node aura square", i, j)
			}
		}
	}
	total := 0
	for i, lair := range save.Lairs {
		if lair.Intact != 1 {
			continue
		}
		total++
		e := m.GetMap(data.Plane(lair.Plane)).GetEncounter(int(lair.X), int(lair.Y))
		if e == nil || e.Slot != i+1 || e.ExploredBy.Contains(human) != (lair.Flags&6 != 0) ||
			(e.FoughtBy != nil && e.FoughtBy.Contains(human)) != (lair.Flags&4 != 0) ||
			len(e.Units) != int(lair.Guard1_unit_count&15)+int(lair.Guard2_unit_count&15) {
			t.Fatal("encounter scouting or remaining guards changed", i)
		}
	}
	if n := len(m.ArcanusMap.GetEncounterLocations()) + len(m.MyrrorMap.GetEncounterLocations()); n != total {
		t.Fatalf("imported %d intact sites, expected %d", n, total)
	}
	for _, tower := range save.Towers {
		for _, world := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
			tile := m.GetMap(world).OpenTower(int(tower.X), int(tower.Y))
			if tower.Owner < 0 {
				if tile != nil {
					t.Fatal("guarded tower already open", world)
				}
				continue
			}
			if i := int(tower.Owner); i < len(m.Players) && (tile == nil || tile.Owner == nil || *tile.Owner != m.Players[i].GetBanner()) {
				t.Fatal("lost tower control", world, i)
			}
		}
	}
	t.Helper()
	if m.GrandVizier != (save.GrandVizier == 1) || m.TurnNumber != uint64(save.Turn) || m.LastEventTurn != uint64(save.Events.LastEvent) {
		t.Fatal("month")
	}
	if len(m.Players) != int(save.NumPlayers)+1 || m.GetNeutralPlayer() == nil {
		t.Fatal("neutral slot")
	}
	type state struct {
		entry                 int
		file                  string
		x, y, plane           int
		healthLost, halfMoves int
		construction          int
		undead, stasis        bool
	}
	for i, p := range m.Players {
		if p.IsNeutral() {
			i = neutralSlot
			neutral := save.PlayerData[i]
			want := ai.RaidSchedule{Monsters: int(int16(neutral.AverageUnitCost)), Raiders: int(int16(neutral.CastingCostOriginal))}
			if got := p.AIBehavior.(*ai.RaiderAI).Schedule; got != want {
				t.Fatal("neutral timers", got, want)
			}
		} else {
			expected := save.PlayerData[i]
			if int(expected.PrimaryRealm) >= len(dosRealms) || int(expected.SecondaryRealm) >= len(dosRealms) {
				t.Fatal("unexpected DOS realm indices", i, expected.PrimaryRealm, expected.SecondaryRealm)
			}
			if p.OpeningRealms != [2]data.MagicType{dosRealms[expected.PrimaryRealm], dosRealms[expected.SecondaryRealm]} {
				t.Fatal("wizard's original realms changed", i, p.OpeningRealms)
			}
			if p.Fame != int(expected.Fame) {
				t.Fatalf("wizard %d base fame %d, expected %d", i, p.Fame, expected.Fame)
			}
			for j, index := range expected.VaultItems {
				got := p.VaultEquipment[j]
				if index < 0 || int(index) >= len(save.Items) || save.Items[index].Cost == 0 {
					if got != nil {
						t.Fatal("occupied vacant vault slot", i, j)
					}
				} else if got == nil || got.Image != int(save.Items[index].IconIndex) || got.Cost != int(save.Items[index].Cost) {
					t.Fatal("misplaced vault item", i, j)
				}
			}
			if len(expected.HeroData) != len(p.Heroes) {
				t.Fatalf("player %d has %d hero slots in the file and %d in memory", i, len(expected.HeroData), len(p.Heroes))
			}
			for j, officer := range expected.HeroData {
				got := p.Heroes[j]
				if officer.Unit < 0 || int(officer.Unit) >= int(save.NumUnits) || int(save.Units[officer.Unit].Owner) != i {
					if got != nil {
						t.Fatal("occupied vacant hero slot", i, j)
					}
					continue
				}
				kind := units.FromRoster(int(save.Units[officer.Unit].TypeIndex))
				if got == nil || !kind.Equals(got.GetRawUnit()) || got != p.HeroPool[got.HeroType] || p.FindStackByUnit(got) == nil {
					t.Fatal("misplaced hero", i, j)
				}
			}
			for j, entry := range save.HeroData[i] {
				if entry.Level == -20 { // in service or unavailable
					continue
				}
				h := p.HeroPool[getHeroType(uint8(j))]
				status, rank := hero.StatusAvailable, int(entry.Level)
				if rank < 0 {
					// Some diagnostic files fill unused records with a
					// repeated byte. Check bounded recovery for those too.
					status, rank = hero.StatusDead, min(-rank-1, 8)
				} else {
					rank = min(rank, 6)
				}
				want := units.HeroExperienceLevel(rank).ExperienceRequired(false, false)
				if i == 0 && status == hero.StatusDead {
					want = min(1000, max(0, int(save.HeroNames[j].Experience)))
				}
				if h == nil || h.Status != status || h.GetExperience() != want {
					t.Fatal("lost hire or resurrection record", i, j, entry.Level, want)
				}
			}
			plan := player.AIMagicPlan{
				Strategy:       int(expected.MagicStrategy),
				ReviewStrategy: int(expected.ReevaluateMagicStrategyCountdown),
				ReviewShares:   int(expected.ReevaluateMagicPowerCountdown),
			}
			if i > 0 {
				buf := save.PlayerData[neutralSlot].SpellsList[224+2*i:]
				plan.CircleTimer = int(buf[0]) + int(int8(buf[1]))*256
			}
			if p.HostilityReview != int(expected.ReevaluateHostilityCountdown) || p.AIMagic != plan {
				t.Fatal("rival review timers", i, p.HostilityReview, p.AIMagic, plan)
			}
			for j, other := range m.Players[:save.NumPlayers] {
				if i == j || expected.Diplomacy.Contacted[j] == 0 {
					continue
				}
				r, ok := p.GetDiplomaticRelation(other)
				if !ok || int(r.Hostility) != int(expected.Hostility[j]) {
					t.Fatal("hostility", i, j)
				}
				d := expected.Diplomacy
				if r.ActionStrength != int(d.Strength[j]) || r.PendingAction != (d.Action[j] != 0) ||
					r.WarningCounter != int(d.WarningProgress[j]) || r.Threats != int(d.Threats[j]) {
					t.Fatal("diplomatic incident", i, j)
				}
			}
			if save.Fortresses[i].Active == 0 {
				if p.FindSummoningCity() != nil || p.Banished != (expected.CastingSpellIndex == 214) || p.Defeated == p.Banished {
					t.Fatal("inactive fortress", i)
				}
			}
			if len(p.PowerHistory) != int(save.Turn) {
				t.Fatal("months", i)
			}
			if save.Turn > 0 {
				latest := p.LatestWizardPower()
				if latest.Army != int(expected.Astrology.ArmyStrength) || latest.HistoryValue() != int(expected.Historian[min(287, save.Turn-1)]) {
					t.Fatal("advisor ratings", i)
				}
			}
		}
		n := 0
		for index, c := range save.Cities[:save.NumCities] {
			if int(c.Owner) != i {
				continue
			}
			live := p.FindCity(int(c.X), int(c.Y), data.Plane(c.Plane))
			if live == nil || live.Founded != uint64(index+1) {
				t.Fatal("missing or reordered town", i, index)
			}
			for slot := range int(save.NumPlayers) {
				banner := m.Players[slot].GetBanner()
				if live.KnownTo(banner) != (c.PlayerBits&(1<<slot) != 0) {
					t.Fatalf("town %d sighting for player %d lost during conversion", index, slot)
				}
			}
			n++
		}
		if len(p.Cities) != n {
			t.Fatal("town count", i)
		}
		counts := map[state]int{}
		for _, rec := range save.Units[:save.NumUnits] {
			if int(rec.Owner) != i {
				continue
			}
			u := units.FromRoster(int(rec.TypeIndex))
			moves := max(0, int(rec.Moves))
			frozen := uint8(rec.Mutations)&0xc0 != 0
			// A patrol ends the unit's place in the order queue, but keeps
			// the stored allowance available if the player recalls it.
			if frozen || (rec.Finished == 1 && rec.Status != orderPatrol) {
				moves = 0
			}
			construction := 0
			if rec.Status == orderTravel && rec.RoadTurns >= 0 && u.HasAbility(data.AbilityConstruction) && !frozen {
				construction = max(1, int(rec.RoadTurns))
			}
			counts[state{u.Index, u.LbxFile, int(rec.X), int(rec.Y), int(rec.Plane), int(rec.Damage), moves, construction, rec.Mutations&32 != 0, frozen}]++
		}
		for u := range p.Units() {
			r := u.GetRawUnit()
			construction := 0
			if u.GetBusy() == units.BusyStatusBuildRoad {
				construction = u.WorkTurns()
			}
			s := state{r.Index, r.LbxFile, u.GetX(), u.GetY(), int(u.GetPlane()), u.GetDamage(), int(u.GetMovesLeft(true).ToFloat() * 2), construction, u.IsUndead(), u.GetBusy() == units.BusyStatusStasis}
			counts[s]--
		}
		for key, n := range counts {
			if n != 0 {
				t.Fatalf("slot %d unmatched troops %d at %d,%d damage %d movement %d construction %d", i, n, key.x, key.y, key.healthLost, key.halfMoves, key.construction)
			}
		}
	}
}

// Use the reconstructed map, fog, armies and diplomatic contacts. This runs
// after all import assertions because the next AI planning pass needs moves.
func verifyRivalOrders(t *testing.T, m *game.GameModel) {
	t.Helper()
	start := time.Now()
	total, ordered := 0, 0
	for _, p := range m.Players {
		if p.IsHuman() || p.IsNeutral() || p.Defeated || p.Banished {
			continue
		}
		for _, s := range p.Stacks {
			s.ResetMoves()
			s.EnableMovers()
		}
		used := map[units.StackUnit]bool{}
		for _, d := range ai.MakeEnemy2AI().Update(p, m) {
			order, ok := d.(*ai.FieldOrder)
			if !ok || len(order.Members) == 0 {
				t.Fatalf("invalid order %T", d)
			}
			total++
			for _, u := range order.Members {
				if used[u] || p.FindStackByUnit(u) == nil || order.From.X != u.GetX() || order.From.Y != u.GetY() || order.From.Plane != u.GetPlane() {
					t.Fatal("duplicate or stale order", order.From)
				}
				used[u] = true
				ordered++
			}
		}
	}
	t.Logf("%d field orders, %d troops in %v", total, ordered, time.Since(start))
}

func emptyDOSMap() SaveGame {
	s := SaveGame{}
	for range WorldWidth {
		s.ArcanusMap.Data = append(s.ArcanusMap.Data, make([]uint16, WorldHeight))
		s.ArcanusTerrainSpecials = append(s.ArcanusTerrainSpecials, make([]uint8, WorldHeight))
		s.ArcanusMapSquareFlags = append(s.ArcanusMapSquareFlags, make([]uint8, WorldHeight))
	}
	return s
}

func TestLairKnowledgeFlags(t *testing.T) {
	s := emptyDOSMap()
	s.Lairs = []LairData{
		{X: 3, Y: 4, Intact: 1, Kind: 8, Flags: 7, Guard1_unit_count: 0x41, Guard2_unit_count: 0x32, Guard1_unit_type: uint8(120 + units.Wraith.Index), Guard2_unit_type: uint8(120 + units.Ghoul.Index)},
		{X: 8, Y: 4, Intact: 2, Kind: 8},
		{X: 7, Y: 4, Intact: 1, Kind: 8, Plane: 1},
		{X: -1, Y: 4, Intact: 1, Kind: 8},
	}
	h, r := &player.Player{}, &player.Player{}
	world := s.ConvertMap(nil, data.PlaneArcanus, nil, []*player.Player{h, r})
	e := world.GetEncounter(3, 4)
	if len(world.GetEncounterLocations()) != 1 || e == nil || !e.Treasure.Prisoner || len(e.Units) != 3 {
		t.Fatal("bad slot, guardian count or prisoner")
	}
	if report := e.GuardReport(h); len(report) != 2 || report[0] != units.Wraith.Name || report[1] != units.Ghoul.Name {
		t.Fatal(report)
	}
	if e.GuardReport(r)[0] != "Unexplored" {
		t.Fatal("human scouting leaked")
	}
}

func TestWarpedNodeImportAndResave(t *testing.T) {
	s := emptyDOSMap()
	s.Nodes = []NodeData{{X: 3, Y: 4, Owner: 0, Flags: 3, Power: 2, AuraX: []byte{3, 4}, AuraY: []byte{4, 4}, NodeType: int8(NodeTypeNature)}}
	h := &player.Player{Wizard: setup.WizardCustom{Banner: data.BannerBlue}}
	p := s.ConvertMap(nil, data.PlaneArcanus, nil, []*player.Player{h})
	node := p.GetMagicNode(3, 4)
	if node == nil || !node.Warped || node.MeldingWizard != h || node.WarpedOwner != nil || !node.GuardianSpiritMeld {
		t.Fatal("bad import")
	}
	n := roundTripNode(t, node, h)
	if !n.Warped || n.MeldingWizard != h || n.WarpedOwner != nil || !n.GuardianSpiritMeld || n.GetPower(1) != -5 || !n.ContainsPoint(1, 0) {
		t.Fatal("warp, aura, guardian or owner changed on reload", n)
	}

	rival := &player.Player{Wizard: setup.WizardCustom{Banner: data.BannerRed}}
	node.WarpedOwner = rival
	if n := roundTripNode(t, node, h, rival); n.WarpedOwner != rival || n.MeldingWizard != h {
		t.Fatal("known HD caster was lost or swapped")
	}
	node.MeldingWizard, node.Zone, node.GuardianSpiritMeld = nil, nil, false
	if n := roundTripNode(t, node, h, rival); !n.Warped || n.WarpedOwner != rival || n.MeldingWizard != nil || n.GuardianSpiritMeld || len(n.Zone) != 0 {
		t.Fatal("ownerless node changed on reload")
	}
}

func roundTripNode(t *testing.T, node *maplib.ExtraMagicNode, wizards ...maplib.Wizard) *maplib.ExtraMagicNode {
	t.Helper()
	b, err := json.Marshal(node.Serialize())
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err = json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	return node.Reconstruct(raw, wizards)
}

func TestDOSVolcanoPower(t *testing.T) {
	s, other := emptyDOSMap(), emptyDOSMap()
	s.MyrrorMap = other.ArcanusMap
	s.MyrrorMapSquareFlags = other.ArcanusMapSquareFlags
	s.MyrrorTerrainSpecials = other.ArcanusTerrainSpecials
	h := &player.Player{Wizard: setup.WizardCustom{Banner: data.BannerBlue}}
	ai := &player.Player{Wizard: setup.WizardCustom{Banner: data.BannerRed}}
	// Both planes use one-based player numbers. Upper bits belong to
	// roads and corruption. Zero and unknown owners earn no power.
	for i, flag := range []byte{1 | 0x38, 2, 0, 7} {
		s.ArcanusMap.Data[i][2] = terrain.IndexVolcano
		s.ArcanusMapSquareFlags[i][2] = flag
	}
	s.MyrrorMap.Data[1][3] = terrain.IndexVolcano
	s.MyrrorMapSquareFlags[1][3] = 2
	players := []*player.Player{h, ai}
	m := &game.GameModel{Players: players, ArcanusMap: s.ConvertMap(nil, data.PlaneArcanus, nil, players), MyrrorMap: s.ConvertMap(nil, data.PlaneMyrror, nil, players)}
	verify := func() {
		t.Helper()
		if m.ComputePower(h) != 1 || m.ComputePower(ai) != 2 || !m.ArcanusMap.HasCorruption(0, 2) || !m.ArcanusMap.ContainsRoad(0, 2) ||
			!m.ArcanusMap.HasVolcano(2, 2) || !m.ArcanusMap.HasVolcano(3, 2) || !m.MyrrorMap.HasVolcano(1, 3) {
			t.Fatal("volcano ownership, terrain or flags lost", m.ComputePower(h), m.ComputePower(ai))
		}
	}
	verify()
	roundTrip := func(world data.Plane) *maplib.Map {
		t.Helper()
		b, err := json.Marshal(maplib.SerializeMap(m.GetMap(world)))
		if err != nil {
			t.Fatal(err)
		}
		var stored maplib.SerializedMap
		if err := json.Unmarshal(b, &stored); err != nil {
			t.Fatal(err)
		}
		return maplib.ReconstructMap(stored, nil, nil, []maplib.Wizard{h, ai}, world)
	}
	m.ArcanusMap = roundTrip(data.PlaneArcanus)
	m.MyrrorMap = roundTrip(data.PlaneMyrror)
	verify()
}

func TestDOSCastingCostFields(t *testing.T) {
	p := player.MakePlayer(setup.WizardCustom{Race: data.RaceHighMen, Retorts: []data.Retort{data.RetortRunemaster}}, true, 3, 3, nil, &player.NoGlobalEnchantments{})
	s := spellbook.Spell{Index: 204, Name: "Disenchant Area", Magic: data.ArcaneMagic, SpellType: 19, CastCost: 50, OverrideCost: 200}
	p.OrderSpell(s)
	p.CastingSpellProgress = 40
	world := &game.GameModel{
		Players:    []*player.Player{p},
		ArcanusMap: &maplib.Map{Map: terrain.MakeMap(3, 3), Plane: data.PlaneArcanus},
		MyrrorMap:  &maplib.Map{Map: terrain.MakeMap(3, 3), Plane: data.PlaneMyrror},
	}
	record := makePlayerData(0, &game.Game{Model: world}, p)
	if record.CastingCostOriginal != 200 || record.CastingCostRemaining != 110 {
		t.Fatalf("counter strength %d, remaining %d", record.CastingCostOriginal, record.CastingCostRemaining)
	}
}

func TestLegacyForge(t *testing.T) {
	items := make([]*artifact.Artifact, 138)
	for i := 132; i <= 137; i++ {
		items[i] = &artifact.Artifact{Cost: 400 + i}
	}
	for owner, slot := range []int{137, 135, 134, 133, 132} {
		for _, name := range []string{"Enchant Item", "Create Artifact"} {
			p := &player.Player{CastingSpell: spellbook.Spell{Name: name, Magic: data.ArcaneMagic}, CastingCost: 35}
			p.Wizard.Retorts = []data.Retort{data.RetortArtificer}
			restoreForge(p, owner, items, 72)
			if p.CreateArtifact != items[slot] || p.CastingSpell.OverrideCost != items[slot].Cost ||
				p.CastingCost != (items[slot].Cost+1)/2 || p.RemainingSpellCost() != 72 {
				t.Fatal(name, owner, p.CreateArtifact, p.CastingCost, p.RemainingSpellCost())
			}
		}
	}
	p := &player.Player{CastingSpell: spellbook.Spell{Name: "Enchant Item"}}
	restoreForge(p, 0, items[:137], 7)
	if p.CastingSpell.Valid() || p.CreateArtifact != nil {
		t.Fatal("truncated item table used the scratch record")
	}
}

func TestLegacyIncident(t *testing.T) {
	var row [306]byte
	row[1], row[48+1] = 1, 1          // contact and pact
	row[54+2], row[54+3] = 0xe1, 0xff // -31
	row[66+1] = 8
	row[294+1], row[300+1] = 1, 2 // offense and border warnings
	row[42+2] = 19                // saved opinion before contact
	d, err := loadDiplomacy(bytes.NewReader(row[:]))
	if err != nil {
		t.Fatal(err)
	}
	var encoded bytes.Buffer
	if err := writeDiplomacy(&encoded, &d); err != nil || !bytes.Equal(encoded.Bytes(), row[:]) {
		t.Fatal("diplomacy layout", err)
	}

	p := &player.Player{Wizard: setup.WizardCustom{Banner: data.BannerRed}}
	q := &player.Player{Wizard: setup.WizardCustom{Banner: data.BannerGreen}}
	r := &player.Player{Wizard: setup.WizardCustom{Banner: data.BannerBlue}}
	rec := &PlayerData{Diplomacy: d, PeaceDuration: make([]uint8, NumPlayers)}
	setupRelations(p, 0, rec, []*player.Player{p, q, r}, nil, spellbook.Spells{})
	a := p.PlayerRelations[q]
	if a == nil || a.Treaty != data.TreatyPact || !a.PendingAction || a.ActionStrength != -31 || a.Threats != 1 || a.WarningCounter != 2 {
		t.Error("lost prior warnings or incident", a)
	}
	if p.IsAwareOf(r) || q.IsAwareOf(p) {
		t.Fatal("import made contact")
	}
	p.AwarePlayer(r)
	if p.PlayerRelations[r].VisibleRelation != 19 {
		t.Fatal("reset pre-contact opinion")
	}
}

func TestStoredRealms(t *testing.T) {
	w := setup.WizardCustom{Books: []data.WizardBook{{Magic: data.LifeMagic, Count: 8}}}
	r := PlayerData{PrimaryRealm: 2, SecondaryRealm: 0}
	if got := r.openingRealms(w); got != [2]data.MagicType{data.ChaosMagic, data.NatureMagic} {
		t.Fatal("DOS realms overridden", got)
	}
	r.SecondaryRealm = 65535
	if got := r.openingRealms(w); got != [2]data.MagicType{data.LifeMagic, data.LifeMagic} {
		t.Fatal("invalid realm index", got)
	}
}

func TestEventTownAndWizardOrder(t *testing.T) {
	// The two town-first exceptions in the 100-byte event block.
	var record [100]byte
	record[64], record[66] = 73, 3
	record[70], record[72] = 50, 4
	e, err := loadEvents(bytes.NewReader(record[:]))
	if err != nil || e.MineralsData != 73 || e.MineralsPlayer != 3 ||
		e.PopulationBoomData != 50 || e.PopulationBoomPlayer != 4 {
		t.Fatal("event targets", e, err)
	}
	var written bytes.Buffer
	if err := writeEvents(&written, &e); err != nil || !bytes.Equal(written.Bytes(), record[:]) {
		t.Fatal("event layout", err, written.Bytes())
	}
}
