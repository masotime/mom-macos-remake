package combat

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"slices"
	"strings"
	"testing"
)

func TestHDAmmo(t *testing.T) {
	m := strategicFixture(true, units.Sprites, units.OrcHalberdiers)
	a := m.AttackingArmy.units[0]
	a.SetRangedAttacks(a.Unit.GetRangedAttacks())
	for _, want := range []string{"Ammo  4/4", "Ammo  3/4", "Ammo  2/4", "Ammo  1/4", "Ammo  0/4"} {
		if ranged, got := hudRanged(a); !ranged || got != want {
			t.Fatalf("ranged %v, got %q, want %q", ranged, got, want)
		}
		a.UseRangeAttack()
	}
	if ranged, got := hudRanged(m.DefendingArmy.units[0]); ranged || got != "" {
		t.Errorf("ordinary infantry shows ammunition %q", got)
	}
}

func TestHDEscapeBattleReport(t *testing.T) {
	old := scale.HD
	scale.HD = true
	defer func() { scale.HD = old }()
	for _, result := range []CombatEndScreenResult{CombatEndScreenResultWin, CombatEndScreenResultEnemyRetreat, CombatEndScreenResultLose, CombatEndScreenResultRetreat, CombatEndScreenResultStalemate, CombatEndScreenResultMutualLoss} {
		end := MakeCombatEndScreen(nil, result, 1, 2, 0, 0)
		report := end.UI.GetHighestLayer()[0]
		if report.Escape == nil {
			t.Fatal("missing battle report keyboard action")
		}
		report.Escape(report)
		report.LeftClick(report)
		if len(end.UI.Delays) != 1 || end.State != CombatEndScreenRunning {
			t.Fatal("battle report should fade just once")
		}
		end.UI.Delays[0].Func()
		if end.State != CombatEndScreenDone {
			t.Fatal("report still open")
		}
	}
}

func TestHDWebStrengthTracksBreakout(t *testing.T) {
	knights := units.MakeOverworldUnitFromUnit(units.DeathKnights, 0, 0, data.PlaneArcanus, data.BannerRed, &units.NoExperienceInfo{}, &units.NoEnchantments{})
	u := &ArmyUnit{Unit: knights, Team: TeamDefender, Model: &CombatModel{DefendingArmy: &Army{}, AttackingArmy: &Army{}}, WebHealth: 12, Curses: []data.UnitEnchantment{data.UnitCurseWeb}}
	for turn, want := range []string{"Web strength 12", "Web strength 3", "Grounded by Web"} {
		if got := statusText(u); got != want {
			t.Fatalf("turn %d got %q, want %q", turn, got, want)
		}
		u.ProcessWeb()
	}
}

func TestStackedStatus(t *testing.T) {
	u := &ArmyUnit{WebHealth: 8, Curses: []data.UnitEnchantment{data.UnitCurseBlackSleep, data.UnitCurseWeakness, data.UnitCurseShatter, data.UnitCurseWeb}}
	if short, long := statusLine(u, 1), statusText(u); short != "Web strength 8  +3" || long != "Web strength 8  ·  Black Sleep  ·  Weakness  +1" {
		t.Fatal(short, long)
	}
	if want := []data.UnitEnchantment{data.UnitCurseWeb, data.UnitCurseBlackSleep, data.UnitCurseWeakness, data.UnitCurseShatter}; !slices.Equal(inspectionCurses(u), want) {
		t.Fatal("header help must include all curses once in display order")
	}
	u.WebHealth = 0
	if !slices.Equal(inspectionCurses(u), u.Curses[:3]) {
		t.Fatal("inactive web should disappear with its label")
	}
	opened := 0
	button := inspectionStatusButton(1, inspectionStatusBox(82, 12), func() { opened++ })
	button.LeftClick(button)
	button.RightClick(button)
	if opened != 2 {
		t.Fatal("both buttons should explain the status line")
	}
	for n := 1; n <= 12; n++ {
		seen := map[[2]float64]bool{}
		pitch := min(8.5, 29./float64(min(4, n)))
		for i := range n {
			x, y := statusPosition(i, n, pitch)
			pos := [2]float64{x, y}
			if seen[pos] || x+pitch/2 > 15 || x-pitch/2 < -15 || y > -21 || y < -38 {
				t.Fatalf("%d of %d (%v,%v)", i, n, x, y)
			}
			seen[pos] = true
		}
	}
}

func TestHDReportCountsRaisedEnemiesOnce(t *testing.T) {
	makeUnit := func() *units.OverworldUnit {
		return units.MakeOverworldUnitFromUnit(units.LizardSpearmen, 0, 0, data.PlaneArcanus, data.BannerRed, &units.NoExperienceInfo{}, &units.NoEnchantments{})
	}
	living, killed, raised := makeUnit(), makeUnit(), makeUnit()
	killed.AdjustHealth(-killed.GetHealth())
	var end CombatEndScreen
	end.ReportCompany([]units.StackUnit{living, killed, raised}, -1, []*ArmyUnit{{Unit: raised}})
	if !end.report.ready || end.report.fame != -1 || !slices.Equal(end.report.fallen, []units.StackUnit{killed, raised}) {
		t.Fatalf("incorrect company report %+v", end.report)
	}
	end.ReportCompany([]units.StackUnit{living}, 0, nil)
	if len(end.report.fallen) != 0 || end.report.fame != 0 {
		t.Fatal("old company leaked into next report")
	}
}

func TestBattleTownLosses(t *testing.T) {
	for _, tc := range []struct {
		people, buildings int
		want              string
	}{
		{0, 0, ""},
		{0, 1, "1 building destroyed"},
		{1, 0, "1,000 residents lost"},
		{3, 2, "3,000 residents lost, 2 buildings destroyed"},
	} {
		end := CombatEndScreen{PopulationLost: tc.people, BuildingsLost: tc.buildings}
		if got := end.townLoss(); got != tc.want {
			t.Errorf("town damage %q, want %q", got, tc.want)
		}
	}
	names := []string{"Ship Wrights Guild", "Library", "Temple", "Fortress", "Smithy", "Miners Guild", "Bank", "Marketplace", "Farmers Market", "Sawmill"}
	for i := 0; i <= len(names); i++ {
		rows := destructionRows(names[:i])
		if len(rows) > 3 || strings.Join(rows, "  ·  ") != strings.Join(names[:i], "  ·  ") {
			t.Errorf("%d buildings, rows %q", i, rows)
		}
	}
}

func TestHDGazeAndRank(t *testing.T) {
	m := strategicFixture(true, units.NightStalker, units.HighMenSpearmen)
	a, d := m.AttackingArmy.units[0], m.DefendingArmy.units[0]
	if hudRank(a) != "Death  ·  Fantastic" || hudRank(d) != "Recruit" {
		t.Fatal(hudRank(a), hudRank(d))
	}
	d.Unit.SetUndead()
	if hudRank(d) != "Recruit" {
		t.Fatal("lost rank after reanimation", hudRank(d))
	}
	if status := statusLine(a, 1); status != "" || !strings.HasSuffix(hudAttack(a, false), "Gaze  1") {
		t.Fatal(status, hudAttack(a, false))
	}
	m.DefendingArmy.AddEnchantment(data.CombatEnchantmentTrueLight)
	if status := statusLine(a, 1); status != "Death Gaze inactive" || !strings.HasSuffix(hudAttack(a, false), "Gaze  0") {
		t.Fatal(status, hudAttack(a, false))
	}
	m.AttackingArmy.AddEnchantment(data.CombatEnchantmentDarkness)
	if status := statusLine(a, 1); status != "" {
		t.Fatal(status)
	}
}

func TestHDCharges(t *testing.T) {
	_, u := demonField()
	s := makeSummonDemonSpell()
	for i, sample := range []string{"3 charges", "2 charges", "1 charge", "0 charges"} {
		if label := hudChargeBadge(u); label != sample {
			t.Errorf("after %d casts, badge %q, want %q", i, label, sample)
		}
		if i < 3 {
			u.SpellCharges[s]--
		}
	}
	u.SpellCharges[spellbook.Spell{Name: "Fireball"}] = 2
	if got := hudCharges(u); !slices.Equal(got, []string{"Fireball  ×2", "Summon Demons  ×0"}) || hudChargeBadge(u) != "2 charges" {
		t.Fatalf("mix of available and spent spells %v", got)
	}
	u.SpellCharges = nil
	if len(hudCharges(u)) > 0 || hudChargeBadge(u) != "" {
		t.Fatal("charge label on ordinary unit")
	}
}
