package combat

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	playerlib "github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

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
	if m.normalTargetWarning(a, heroism) != "" {
		t.Fatal("friendly units are available")
	}
	a.Player.(*playerlib.Player).Human = false
	b.Player.(*playerlib.Player).Human = true
	if m.normalTargetWarning(b, heroism) == "" || m.normalTargetWarning(b, s) != "" {
		t.Fatal("defender must look at the correct army")
	}
	// 1.31 still counts normal units after they have left the battlefield.
	b.deployed = deployed
	if m.normalTargetWarning(b, heroism) != "" {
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
