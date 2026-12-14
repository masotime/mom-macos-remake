package load

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kazzmir/master-of-magic/game/magic/ai"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/game"
	"github.com/kazzmir/master-of-magic/game/magic/music"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/settings"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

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
	total := 0
	for i, lair := range save.Lairs {
		if lair.Intact != 1 {
			continue
		}
		total++
		e := m.GetMap(data.Plane(lair.Plane)).GetEncounter(int(lair.X), int(lair.Y))
		if e == nil || e.ExploredBy.Contains(human) != (lair.Flags&6 != 0) ||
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
		undead, stasis        bool
	}
	for i, p := range m.Players {
		if p.IsNeutral() {
			i = neutralSlot
		} else {
			expected := save.PlayerData[i]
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
			if p.HostilityReview != int(int16(expected.ReevaluateHostilityCountdown)) {
				t.Fatal("hostility timer", i)
			}
			for j, other := range m.Players[:save.NumPlayers] {
				if i == j || expected.Diplomacy.Contacted[j] == 0 {
					continue
				}
				if r, ok := p.GetDiplomaticRelation(other); !ok || int(r.Hostility) != int(expected.Hostility[j]) {
					t.Fatal("hostility", i, j)
				}
			}
			if save.Fortresses[i].Active == 0 {
				if p.Banished != (expected.CastingSpellIndex == 214) || p.Defeated == p.Banished {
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
			if rec.Finished == 1 || frozen {
				moves = 0
			}
			counts[state{u.Index, u.LbxFile, int(rec.X), int(rec.Y), int(rec.Plane), int(rec.Damage), moves, rec.Mutations&32 != 0, frozen}]++
		}
		for u := range p.Units() {
			r := u.GetRawUnit()
			s := state{r.Index, r.LbxFile, u.GetX(), u.GetY(), int(u.GetPlane()), u.GetDamage(), int(u.GetMovesLeft(true).ToFloat() * 2), u.IsUndead(), u.GetBusy() == units.BusyStatusStasis}
			counts[s]--
		}
		for key, n := range counts {
			if n != 0 {
				t.Fatalf("slot %d unmatched troops %d at %d,%d damage %d movement %d", i, n, key.x, key.y, key.healthLost, key.halfMoves)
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

func TestLairKnowledgeFlags(t *testing.T) {
	s := SaveGame{}
	for range WorldWidth {
		s.ArcanusMap.Data = append(s.ArcanusMap.Data, make([]uint16, WorldHeight))
		s.ArcanusTerrainSpecials = append(s.ArcanusTerrainSpecials, make([]uint8, WorldHeight))
		s.ArcanusMapSquareFlags = append(s.ArcanusMapSquareFlags, make([]uint8, WorldHeight))
	}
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
