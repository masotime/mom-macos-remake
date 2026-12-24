package combat

import (
	"image"
	"math/rand/v2"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestCracksCallHitsSquare(t *testing.T) {
	for _, kind := range []units.Unit{units.GreatWyrm, units.Pegasai, units.PhantomWarrior} {
		m := planningField(spellbook.Spells{})
		m.CracksCallChance = 100
		createCityWall(m.Tiles, TownCenterX, TownCenterY, 4)
		target := m.WallTiles()[0]
		u := m.DefendingArmy.AddUnit(units.MakeOverworldUnit(kind, 0, 0, data.PlaneArcanus))
		u.Model, u.Team, u.X, u.Y = m, TeamDefender, target.X, target.Y
		m.setTileUnit(u.X, u.Y, u)
		s := spellbook.Spell{Name: "Cracks Call"}
		m.doTileTargetSpell(&ProxySpellSystem{Model: m}, s, u.X, u.Y)
		(&ProxyActions{Model: m}).DoProjectiles()
		if m.ContainsWall(u.X, u.Y) || (u.GetHealth() == 0 && u.DeathReason() == DamageIrreversable) != kind.HasAbility(data.AbilityMerging) {
			t.Errorf("%s wall %t removed %t", kind.Name, m.ContainsWall(u.X, u.Y), u.GetHealth() == 0)
		}
	}
}

func TestCracksCallReportsOnlyVisibleOccupants(t *testing.T) {
	for _, tc := range []struct {
		unit   units.Unit
		reason string
	}{
		{units.Gorgon, "Flying"},
		{units.PhantomWarrior, "Non-corporeal"},
		{units.AirElemental, ""}, // invisible, far from the attackers
	} {
		m := planningField(spellbook.Spells{})
		s := &CombatScreen{Model: m}
		s.observeEffects()
		u := m.DefendingArmy.AddUnit(units.MakeOverworldUnit(tc.unit, 0, 0, data.PlaneArcanus))
		u.Model, u.Team, u.X, u.Y = m, TeamDefender, 3, 3
		m.setTileUnit(u.X, u.Y, u)
		hint := s.cracksCallHint(u.X, u.Y)
		m.doTileTargetSpell(&ProxySpellSystem{Model: m}, spellbook.Spell{Name: "Cracks Call"}, u.X, u.Y)
		if tc.reason == "" {
			if hint != "" || len(m.Log) > 0 || len(s.DamageIndicators) > 0 {
				t.Fatalf("hidden unit disclosed by %q, %v, %v", hint, m.Log, s.DamageIndicators)
			}
		} else if hint != tc.reason+" · no effect" || len(m.Log) != 1 || len(s.DamageIndicators) != 1 || s.DamageIndicators[0].Caption != tc.reason {
			t.Fatalf("%s: hint %q, log %v, indicators %v", tc.unit.Name, hint, m.Log, s.DamageIndicators)
		}
	}
}

func TestAdjacentOutcomeLabels(t *testing.T) {
	for _, origin := range []image.Point{{160, 89}, {0, 0}, {320, 180}} {
		var taken []image.Rectangle
		for i := range 9 {
			caption := DamageIndicator{Caption: "+4 HP", Count: 30}
			box := outcomeBox(float64(origin.X+(i%3)*11), float64(origin.Y+(i/3)*5), caption, taken)
			if !box.In(image.Rect(0, 0, 320, 165)) {
				t.Fatal("caption clipped", box)
			}
			for _, earlier := range taken {
				if earlier.Overlaps(box) {
					t.Fatal("overlapping captions", earlier, box)
				}
			}
			taken = append(taken, box)
		}
	}
}

func TestGazeCaptionClearsConcurrentDamage(t *testing.T) {
	tile := func(x, y float64) (float64, float64) { return 100, 80 }
	for tick := range 50 {
		caption := DamageIndicator{Caption: "Gaze resisted", Count: tick}
		damage := DamageIndicator{Damage: 2, Count: tick}
		taken := damageBoxes([]DamageIndicator{caption, damage}, tile)
		box := outcomeBox(100, 80, caption, taken)
		if len(taken) != 1 || box.Max.Y >= taken[0].Min.Y {
			t.Fatal(tick, box, taken)
		}
	}
}

func TestTouchCaptionsBesideDamage(t *testing.T) {
	for _, x := range []float64{2, 100, 318} {
		tile := func(_, _ float64) (float64, float64) { return x, 80 }
		for tick := range 50 {
			indicators := []DamageIndicator{
				{Damage: 15, Count: tick},
				{Caption: "Death Touch resisted", Count: tick},
				{Caption: "Life Steal resisted", Count: tick},
			}
			taken := damageBoxes(indicators, tile)
			for _, label := range indicators[1:] {
				box := outcomeBox(x, 80, label, taken)
				if box.Dx() <= 42 || !box.In(image.Rect(0, 0, 320, 165)) {
					t.Fatal(label.Caption, box)
				}
				for _, earlier := range taken {
					if box.Overlaps(earlier) {
						t.Fatal(tick, box, earlier)
					}
				}
				taken = append(taken, box)
			}
		}
	}
}

func TestBattleMutationEligibility(t *testing.T) {
	m := planningField(spellbook.Spells{})
	u := m.AttackingArmy.units[0]
	u.Unit.AddEnchantment(data.UnitEnchantmentChaosChannelsDemonSkin)
	if !channelableInBattle(u) || units.AcceptsOverlandSpell(u.Unit, spellbook.Spell{Name: "Chaos Channels"}) || channelableInBattle(m.DefendingArmy.units[2]) {
		t.Fatal("battle mutation eligibility")
	}
}

func TestVortexMovementAndLimits(t *testing.T) {
	m := planningField(spellbook.Spells{})
	v := &MagicVortex{X: 2, Y: 2}
	if !m.vortexStepAllowed(v, 1, 1) || m.vortexStepAllowed(v, 4, 2) || m.vortexStepAllowed(v, 2, 2) {
		t.Fatal("fourth move")
	}
	rng := rand.New(rand.NewPCG(123, 44))
	for range 1000 {
		next := m.vortexStep(v, rng.IntN)
		if !m.vortexStepAllowed(v, next.X, next.Y) {
			t.Fatal("off board")
		}
		// In a corner all legal choices can be too close. The original
		// relaxes the previous-square check after fifty tries.
		if v.hasPrevious && next == v.previous && v.X > 0 && v.Y > 0 && v.X < m.MaxWidth()-1 && v.Y < m.MaxHeight()-1 {
			t.Fatal("doubled back")
		}
		v.previous, v.hasPrevious = image.Pt(v.X, v.Y), true
		v.X, v.Y = next.X, next.Y
	}
	m.MagicVortexes = make([]*MagicVortex, 10)
	if m.environmentAllows(spellbook.Spell{Name: "Magic Vortex"}) {
		t.Fatal("limit")
	}
	m.Landscape = CombatLandscapeWater
	if m.environmentAllows(spellbook.Spell{Name: "Earth Elemental"}) || !m.environmentAllows(spellbook.Spell{Name: "Phantom Warriors"}) {
		t.Fatal("summon at sea")
	}
}

func TestVortexImpactsAndSelection(t *testing.T) {
	m := planningField(spellbook.Spells{})
	u := m.SelectedUnit
	m.SelectedUnit = nil
	v := &MagicVortex{X: u.X, Y: u.Y}
	m.Tiles[v.Y][v.X].InsideTown = true
	roll := func(n int) int {
		if n != 3 {
			t.Fatalf("unexpected die %d", n)
		}
		return 1
	}
	m.vortexDamage(v, &FakeDamageIndicators{}, roll, ComputeRoll)
	if u.GetDamage() != 5 || m.CollateralDamage != 5 || u.NormalDamage != 5 {
		t.Fatal("central hit or city damage", u.GetDamage(), m.CollateralDamage)
	}
	u.AddEnchantment(data.UnitEnchantmentRighteousness)
	m.vortexDamage(v, &FakeDamageIndicators{}, roll, ComputeRoll)
	if u.GetDamage() != 5 {
		t.Fatal("Righteousness")
	}
	u.RemoveEnchantment(data.UnitEnchantmentRighteousness)
	m.vortexDamage(v, &FakeDamageIndicators{}, roll, ComputeRoll)
	m.resumeAfterVortex(u)
	if u.GetHealth() != 0 || m.SelectedUnit == u || m.SelectedUnit == nil {
		t.Fatal("dead unit reselected")
	}
}

func TestVortexCannotCrossEncounterStructure(t *testing.T) {
	m := planningField(spellbook.Spells{})
	m.Zone = ZoneType{Site: &BattleSite{}, Encounter: ZoneTower}
	blocked := boardPoint(6, 11)
	v := &MagicVortex{X: blocked.X - 1, Y: blocked.Y + 1}
	actions := &ProxyActions{Model: m}
	// A roll of (2,0) repeatedly picks the blocked diagonal.
	attempt := 0
	next := m.vortexStep(v, func(n int) int {
		attempt++
		if attempt%2 == 1 {
			return 2
		}
		return 0
	})
	if next == blocked || !m.vortexStepAllowed(v, next.X, next.Y) {
		t.Fatalf("random move %v through the structure", next)
	}
	m.MoveMagicVortex(v, actions, &FakeDamageIndicators{}, true, blocked.X, blocked.Y)
	if v.X != blocked.X-1 || v.Y != blocked.Y+1 || v.hasPrevious {
		t.Fatal("directed move entered a tower")
	}
	m.Zone.Encounter = ZoneNone
	m.MoveMagicVortex(v, actions, &FakeDamageIndicators{}, true, blocked.X, blocked.Y)
	if v.X != blocked.X || v.Y != blocked.Y || !v.hasPrevious {
		t.Fatal("blocked an ordinary battlefield square")
	}
}

func TestVortexDirectedHit(t *testing.T) {
	m := planningField(spellbook.Spells{})
	u := m.SelectedUnit
	v := &MagicVortex{X: u.X + 1, Y: u.Y}
	start := image.Pt(v.X, v.Y)
	m.MoveMagicVortex(v, &ProxyActions{Model: m}, &FakeDamageIndicators{}, true, u.X, u.Y)
	if v.previous != start || u.GetDamage() != 5 || u.NormalDamage != 5 {
		t.Fatalf("missed central hit, previous %v, damage %d", v.previous, u.GetDamage())
	}
}

func TestVortexBeforeRegeneration(t *testing.T) {
	t.Run("simulation", func(t *testing.T) { checkVortexOrder(t, false) })
	t.Run("battlefield", func(t *testing.T) { checkVortexOrder(t, true) })
}

func checkVortexOrder(t *testing.T, screen bool) {
	m := planningField(spellbook.Spells{})
	if screen {
		s := &CombatScreen{Model: m}
		m.moveRoundVortices = func() {
			if m.SelectedUnit != nil {
				t.Error("unit selected before the vortex")
			}
			s.UpdateMagicVortexes(nil, &ProxyActions{Model: m})
		}
	}
	// Force every first step onto the wounded spearmen.
	m.Tiles = [][]Tile{{{}, {}}}
	u := m.AttackingArmy.units[0]
	u.X, u.Y = 1, 0
	m.setTileUnit(u.X, u.Y, u)
	m.Tiles[0][1].InsideTown = true
	u.AddEnchantment(data.UnitEnchantmentRegeneration)
	u.TakeDamage(u.GetHealth()-5, DamageNormal)
	v := &MagicVortex{Team: TeamDefender, Moved: true}
	m.MagicVortexes = []*MagicVortex{v}
	m.NextTurn()
	// Steps one and three hit the town. The dead attacker adds no damage.
	if m.CollateralDamage != 10 {
		t.Errorf("town damage %d, want 10", m.CollateralDamage)
	}
	if u.GetHealth() != 0 || m.GetUnit(1, 0) != nil || !v.Moved || v.X != 1 {
		t.Fatalf("expected the vortex to kill before recovery, hp %d, moved %v, x %d", u.GetHealth(), v.Moved, v.X)
	}
}
