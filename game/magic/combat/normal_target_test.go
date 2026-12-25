package combat

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	playerlib "github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestDeathSpellTargetImmunityAndSaves(t *testing.T) {
	for _, protection := range []data.UnitEnchantment{
		data.UnitEnchantmentMagicImmunity, data.UnitEnchantmentRighteousness,
	} {
		m := planningField(spellbook.Spells{})
		b := m.DefendingArmy.units
		b[0].AddEnchantment(protection)
		b[1].AddEnchantment(data.UnitEnchantmentWraithForm)
		b[2].Unit = units.MakeOverworldUnit(units.DeathKnights, 0, 0, data.PlaneArcanus)
		s := spellbook.Spell{Name: "Death Spell", SpellType: 10, Magic: data.DeathMagic, CastCost: 50}
		m.InvokeSpell(&ProxySpellSystem{Model: m}, m.AttackingArmy, nil, s, func(bool) {})
		if len(m.Projectiles) != 1 || m.Projectiles[0].Target != b[0] {
			t.Fatalf("%v should roll saves, Wraith Form and Death Immunity should skip them", protection)
		}
		hp := b[0].GetHealth()
		m.Projectiles[0].Effect(b[0])
		if b[0].GetHealth() != hp {
			t.Fatalf("%v failed a save despite its +30 bonus", protection)
		}
	}
}

func TestNoNormalTargetsBeforeCounterMagic(t *testing.T) {
	m := planningField(spellbook.Spells{})
	a, b := m.AttackingArmy, m.DefendingArmy
	a.Player.(*playerlib.Player).Human = true
	s := spellbook.Spell{Name: "Shatter", SpellType: 16, Magic: data.ChaosMagic, CastCost: 12}
	deployed := b.deployed
	b.units, b.deployed = b.units[2:], b.deployed[2:]
	b.AddEnchantment(data.CombatEnchantmentCounterMagic)
	b.CounterMagic = 50
	m.InvokeSpell(&ProxySpellSystem{Model: m}, a, nil, s, func(bool) {
		t.Fatal("cast with only Hell Hounds present")
	})
	if len(m.Events) != 1 || b.CounterMagic != 50 {
		t.Fatal("expected a single warning before checking Counter Magic")
	}
	if msg, ok := (<-m.Events).(*CombatEventMessage); !ok || msg.Message != "No enemy normal units for Shatter." {
		t.Fatalf("expected normal-unit notice, got %v", msg)
	}
	heroism := spellbook.Spell{Name: "Heroism", SpellType: 15}
	if m.manualSpellWarning(a, heroism) != "" {
		t.Fatal("friendly units are available")
	}
	a.Player.(*playerlib.Player).Human = false
	b.Player.(*playerlib.Player).Human = true
	if m.manualSpellWarning(b, heroism) == "" || m.manualSpellWarning(b, s) != "" {
		t.Fatal("defender must look at the correct army")
	}
	// 1.31 still counts normal units after they have left the battlefield.
	b.deployed = deployed
	if m.manualSpellWarning(b, heroism) != "" {
		t.Fatal("preflight incorrectly filtered inactive slots")
	}
}

func TestHumanWarpCreatureOnFantasticEnemies(t *testing.T) {
	m := planningField(spellbook.Spells{})
	a, b := m.AttackingArmy, m.DefendingArmy
	a.Player.(*playerlib.Player).Human = true
	hounds := b.units[2]
	warp := spellbook.Spell{Name: "Warp Creature", SpellType: 5, Magic: data.ChaosMagic, CastCost: 18}
	m.InvokeSpell(&ProxySpellSystem{Model: m}, a, nil, warp, func(bool) {})
	if len(m.Events) != 1 {
		t.Fatal("expected a target picker")
	}
	picker, ok := (<-m.Events).(*CombatEventSelectUnit)
	if !ok || picker.SelectTeam != TeamDefender || !picker.CanTarget(hounds) || hounds.targetRating(warp, false) >= 0 {
		t.Fatal("only manual targeting accepts fantastic enemies")
	}
	for i := 1; i <= 3; i++ {
		if !picker.CanTarget(hounds) {
			t.Fatal("human can choose the same target more than once")
		}
		m.CreateWarpCreatureProjectileEffect(100)(hounds)
		if len(hounds.GetCurses()) != i {
			t.Fatal("each failed save should add a distinct effect")
		}
	}
}

func TestWarpWoodUsesMissilesForManualSelection(t *testing.T) {
	m := planningField(spellbook.Spells{})
	a, b := m.AttackingArmy, m.DefendingArmy
	a.Player.(*playerlib.Player).Human = true
	archer := b.units[1]
	archer.AddEnchantment(data.UnitEnchantmentMagicImmunity)
	wood := spellbook.Spell{Name: "Warp Wood", Magic: data.ChaosMagic, CastCost: 12}
	m.InvokeSpell(&ProxySpellSystem{Model: m}, a, nil, wood, func(bool) {})
	if len(m.Events) != 1 {
		t.Fatal("expected a target picker")
	}
	picker, ok := (<-m.Events).(*CombatEventSelectUnit)
	if !ok || !picker.CanTarget(archer) || picker.CanTarget(b.units[0]) || archer.targetRating(wood, false) >= 0 {
		t.Fatal("only a human can choose protected bowmen")
	}
	m.CreateWarpWoodProjectileEffect()(archer)
	if archer.GetRangedAttacks() != 0 || picker.CanTarget(archer) {
		t.Fatal("spent bows should lose missile targeting")
	}
}

func TestShatterAIRejectsOnlyAlreadyShatteredNormalTarget(t *testing.T) {
	m := planningField(spellbook.Spells{})
	s := spellbook.Spell{Name: "Shatter", SpellType: 16, Magic: data.ChaosMagic}
	target := m.AttackingArmy.units[0]
	if target.GetMeleeAttackPower() != 1 || target.targetRating(s, false) < 0 {
		t.Fatal("a one-attack spearman can still be selected")
	}
	m.CreateShatterProjectileEffect(100)(target)
	if target.targetRating(s, false) >= 0 {
		t.Fatal("already shattered")
	}
}

func TestCurseFeedbackUsesTheActualSave(t *testing.T) {
	m := planningField(spellbook.Spells{})
	s := &CombatScreen{Model: m}
	s.observeEffects()
	target := m.DefendingArmy.units[0]
	m.CreateShatterProjectileEffect(-100)(target)
	if target.HasCurse(data.UnitCurseShatter) || len(s.DamageIndicators) != 1 {
		t.Fatal("expected one successful save")
	}
	notice := s.DamageIndicators[0]
	if notice.Caption != "Resisted" || notice.X != target.X || notice.Y != target.Y {
		t.Fatalf("missing or misplaced resistance indicator %+v", notice)
	}
	m.CreateShatterProjectileEffect(100)(target)
	if !target.HasCurse(data.UnitCurseShatter) || len(s.DamageIndicators) != 1 {
		t.Fatal("a successful curse must not show a save")
	}
	m.cues.visible = func(*ArmyUnit) bool { return false }
	m.CreateVertigoProjectileEffect(-100)(target)
	if len(s.DamageIndicators) != 1 {
		t.Fatal("resisted curse revealed an invisible unit")
	}
	for range notice.Life {
		s.UpdateDamageIndicators()
	}
	if len(s.DamageIndicators) != 0 {
		t.Fatal("stale notice")
	}
}

func TestMindStormAlreadyActive(t *testing.T) {
	m := planningField(spellbook.Spells{})
	a, b := m.AttackingArmy, m.DefendingArmy
	a.Player.(*playerlib.Player).Human = true
	s := spellbook.Spell{Name: "Mind Storm", SpellType: 14, Magic: data.SorceryMagic, CastCost: 35}
	b.units[0].AddCurse(data.UnitCurseMindStorm)
	m.InvokeSpell(&ProxySpellSystem{Model: m}, a, nil, s, func(bool) {})
	if len(m.Events) != 1 {
		t.Fatal("expected a target picker")
	}
	picker, ok := (<-m.Events).(*CombatEventSelectUnit)
	if !ok || picker.CanTarget(b.units[0]) || !picker.CanTarget(b.units[1]) {
		t.Fatal("Mind Storm should reject a duplicate")
	}
}

func TestInvalidBattleChoicesBeforeCounterMagic(t *testing.T) {
	for _, s := range []spellbook.Spell{
		{Name: "Star Fires", SpellType: 4, Magic: data.LifeMagic, CastCost: 15},
		{Name: "Raise Dead", SpellType: 5, Magic: data.LifeMagic, CastCost: 35},
		{Name: "Animate Dead", SpellType: 5, Magic: data.DeathMagic, CastCost: 50},
		{Name: "Prayer", SpellType: 10, Magic: data.LifeMagic, CastCost: 30},
		{Name: "Counter Magic", SpellType: 21, Magic: data.SorceryMagic, CastCost: 10},
	} {
		t.Run(s.Name, func(t *testing.T) {
			m := planningField(spellbook.Spells{})
			a, b := m.DefendingArmy, m.AttackingArmy
			a.Player.(*playerlib.Player).Human = true
			a.AddEnchantment(data.CombatEnchantmentPrayer)
			a.AddEnchantment(data.CombatEnchantmentCounterMagic)
			b.AddEnchantment(data.CombatEnchantmentCounterMagic)
			a.CounterMagic, b.CounterMagic = 20, 50
			didCast := false
			m.InvokeSpell(&ProxySpellSystem{Model: m}, a, nil, s, func(bool) { didCast = true })
			if didCast || a.Casted || a.Player.GetMana() != 500 || a.ManaPool != 250 || a.CounterMagic != 20 || b.CounterMagic != 50 {
				t.Fatalf("invalid choice entered casting or counter checks, skill %d, mana %d, counters %d/%d", a.ManaPool, a.Player.GetMana(), a.CounterMagic, b.CounterMagic)
			}
			if len(m.Events) != 1 {
				t.Fatalf("expected one warning, got %d events", len(m.Events))
			}
			if msg, ok := (<-m.Events).(*CombatEventMessage); !ok || msg.Message == "" {
				t.Fatalf("expected warning, got %v", msg)
			}
		})
	}
}

func TestSpellWarningLooksAtCasterSideAndSlots(t *testing.T) {
	m := planningField(spellbook.Spells{})
	a, b := m.AttackingArmy, m.DefendingArmy
	a.Player.(*playerlib.Player).Human = true
	b.AddEnchantment(data.CombatEnchantmentPrayer)
	a.AddEnchantment(data.CombatEnchantmentTrueLight)
	// DOS counts deployed Chaos creatures here, even when inactive.
	b.units = b.units[:2]
	for _, name := range []string{"Prayer", "Star Fires", "Mass Healing"} {
		if msg := m.manualSpellWarning(a, spellbook.Spell{Name: name}); msg != "" {
			t.Errorf("%s unexpectedly refused with %q", name, msg)
		}
	}
}

func TestWarpRollOrderAndRetries(t *testing.T) {
	u := &ArmyUnit{}
	faces := []int{0, 0, 0, 2, 2, 0, 1}
	draws := 0
	roll := func(n int) int {
		if n != 3 || draws >= len(faces) {
			t.Fatalf("draw %d with %d faces", draws+1, n)
		}
		draws++
		return faces[draws-1]
	}
	for _, want := range []data.UnitEnchantment{
		data.UnitCurseWarpCreatureMelee, data.UnitCurseWarpCreatureResistance, data.UnitCurseWarpCreatureDefense,
	} {
		got := u.rollWarp(roll)
		if got != want {
			t.Fatalf("draw %d gave %v, want %v", draws, got, want)
		}
		u.AddCurse(got)
	}
	if u.rollWarp(roll) != data.UnitEnchantmentNone || draws != len(faces) {
		t.Fatal("a fourth warp must stop before rolling")
	}
}
