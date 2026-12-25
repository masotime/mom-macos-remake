package combat

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
	"slices"
	"testing"
)

func demonField() (*CombatModel, *ArmyUnit) {
	m, u := movementField(units.DemonLord)
	m.Zone = ZoneType{Site: &BattleSite{}, Encounter: ZoneSorceryNode}
	u.InitializeSpells(spellbook.Spells{}, m.AttackingArmy.Player, false)
	m.Events = make(chan CombatEvent, 30)
	m.DefendingArmy.CounterMagic = 500
	return m, u
}

func TestSummonDemonOrders(t *testing.T) {
	for _, side := range []Team{TeamDefender, TeamAttacker} {
		m, u := demonField()
		a := m.AttackingArmy
		if side == TeamDefender {
			m.AttackingArmy, m.DefendingArmy = m.DefendingArmy, m.AttackingArmy
			u.Team = TeamDefender
			m.AttackingArmy.units[0].Team = TeamAttacker
		}
		foe := m.GetOppositeArmyForTeam(side)
		for range 8 {
			ally := a.AddUnit(units.MakeOverworldUnit(units.OrcBowmen, 1, 1, m.Plane))
			ally.Model, ally.Team = m, side
		}
		system := &ProxySpellSystem{Model: m}
		s := makeSummonDemonSpell()
		if u.SpellCharges[s] != 3 || m.summonRoom(a, false) {
			t.Fatal("expected a full army with three charges")
		}
		for i := range 3 {
			u.ResetTurnData(m)
			m.InvokeSpell(system, a, u, s, func(ok bool) {
				if !ok {
					t.Fatal("blocked innate summon")
				}
				m.doUnitCast(u, s)
			})
			if !u.MovesLeft.IsZero() || !u.Casted || u.SpellCharges[s] != 2-i || foe.CounterMagic != 500 || a.Casted || len(a.units) != 10+i || len(m.Events) != 1 {
				t.Fatalf("side=%v use=%d, count %d, events %d", side, i, len(a.units), len(m.Events))
			}
			summon, ok := (<-m.Events).(*CombatEventSummonUnit)
			if !ok {
				t.Fatal("expected automatic placement")
			}
			d := summon.Unit
			row := 11
			if side == TeamAttacker {
				row = 14
			}
			if d.Team != side || d.X < 11 || d.X > 13 || d.Y < row || d.Y > row+2 || !d.Summoned || !units.Demon.Equals(d.Unit.GetRawUnit()) || m.GetUnit(d.X, d.Y) != d {
				t.Fatalf("bad demon placement %d,%d", d.X, d.Y)
			}
		}
		u.ResetTurnData(m)
		if u.CanCast() {
			t.Fatal("fourth use")
		}
		m.InvokeSpell(system, a, u, s, func(bool) { t.Fatal("spent a fourth charge") })
		if len(a.units) != 12 {
			t.Fatal("extra demon")
		}
	}
}

func TestBlockedDemonPlacement(t *testing.T) {
	m, u := demonField()
	for x := 11; x <= 13; x++ {
		for y := 14; y <= 16; y++ {
			m.setTileUnit(x, y, u)
		}
	}
	if _, ok := m.summonSquare(TeamAttacker, func(int) int { t.Fatal("retrying a blocked area"); return 0 }); ok {
		t.Fatal("no space")
	}
	m.InvokeSpell(&ProxySpellSystem{Model: m}, m.AttackingArmy, u, makeSummonDemonSpell(), func(bool) { t.Fatal("spent blocked cast") })
	if len(m.Events) != 1 || u.SpellCharges[makeSummonDemonSpell()] != 3 || u.MovesLeft.IsZero() {
		t.Fatal("notice or cost")
	}
	if _, ok := (<-m.Events).(*CombatEventMessage); !ok {
		t.Fatal("missing blocked notice")
	}
	m.setTileUnit(12, 15, nil)
	rolls := 0
	p, ok := m.summonSquare(TeamAttacker, func(int) int {
		rolls++
		if rolls <= 2 {
			return 0 // occupied
		}
		return 1 // the only opening
	})
	if !ok || p.X != 12 || p.Y != 15 || rolls != 4 {
		t.Fatalf("last opening at %v after %d draws, expected two pairs", p, rolls)
	}
}

func TestTacticalSummonCapacity(t *testing.T) {
	m, u := demonField()
	a := m.AttackingArmy
	m.UnitRecords = 999
	if !m.summonRoom(a, false) {
		t.Fatal("last reserved world slot")
	}
	extra := m.addNewUnit(a.Player, 11, 14, units.Demon, units.FacingDown, true)
	if extra == nil || m.summonRoom(a, false) || !m.summonRoom(a, true) {
		t.Fatal("revival should not need another world slot")
	}
	m.UnitRecords = 3
	for range 33 {
		d := m.addNewUnit(m.DefendingArmy.Player, 12, 14, units.Demon, units.FacingDown, true)
		d.TakeDamage(d.GetHealth(), DamageNormal)
		m.KillUnit(d)
	}
	slots := m.battleSlots()
	if len(slots) != 36 || slots[0] != u || slots[2] != extra || m.freeBattleSlot() != 3 || m.canAddSummon(m.DefendingArmy) || !m.summonRoom(a, false) {
		t.Fatal("wrong first reusable slot or AI capacity")
	}
	old := slots[3]
	newUnit := m.addNewUnit(a.Player, 13, 14, units.Demon, units.FacingDown, true)
	if len(m.battleSlots()) != 36 || m.battleSlots()[3] != newUnit || slices.Contains(m.DefendingArmy.deployed, old) || len(a.deployed)+len(m.DefendingArmy.deployed) != 36 || m.UnitRecords != 37 {
		t.Fatal("replacement or world record count")
	}
	for len(a.units) < 9 {
		a.AddUnit(units.MakeOverworldUnit(units.OrcBowmen, 0, 0, m.Plane))
	}
	a.Auto = true
	if m.castUnitSpell(&ProxySpellSystem{Model: m}, u) {
		t.Fatal("AI exceeded stack limit")
	}
}

func TestDirectInnateActions(t *testing.T) {
	for _, tc := range []struct {
		kind  units.Unit
		spell string
	}{{units.OrcMagicians, "Fireball"}, {units.Warlocks, "Doom Bolt"}} {
		m, u := movementField(tc.kind)
		s := spellbook.Spell{Name: tc.spell, CastCost: 20, Magic: data.ChaosMagic}
		u.InitializeSpells(spellbook.Spells{Spells: []spellbook.Spell{s}}, m.AttackingArmy.Player, false)
		a := m.AttackingArmy
		m.DefendingArmy.CounterMagic = 50
		a.Auto = true
		if m.counterSpell(s, a, u, func(int) int { t.Fatal("AI action rolled"); return 0 }) != unopposed {
			t.Fatal("AI charge blocked")
		}
		a.Auto = false
		if m.counterSpell(s, a, u, func(int) int { return 0 }) != counteredByArmy {
			t.Fatal("human cast should face Counter Magic")
		}
	}
	heal := spellbook.Spell{Name: "Healing", CastCost: 10, Magic: data.LifeMagic, SpellType: 5}
	m := planningField(spellbook.Spells{Spells: []spellbook.Spell{heal}})
	a := m.AttackingArmy
	caster := a.AddUnit(units.MakeOverworldUnit(units.NomadPriest, 1, 1, m.Plane))
	caster.Model, caster.Team, caster.MovesLeft = m, TeamAttacker, fraction.FromInt(1)
	caster.InitializeSpells(m.AllSpells, a.Player, false)
	hurt := a.units[0]
	hurt.TakeDamage(3, DamageNormal)
	if caster.SpellCharges[heal] != 1 || m.castUnitSpell(&ProxySpellSystem{Model: m}, caster) || caster.SpellCharges[heal] != 0 || hurt.GetDamage() != 3 || caster.MovesLeft.IsZero() {
		t.Fatal("1.31 AI discards innate Healing and continues")
	}
}

func TestAutomaticSummonZone(t *testing.T) {
	for _, side := range []Team{TeamAttacker, TeamDefender} {
		for _, s := range []spellbook.Spell{
			{Name: "Phantom Warriors", Magic: data.SorceryMagic, CastCost: 10},
			{Name: "Raise Dead", Magic: data.LifeMagic, CastCost: 35},
			{Name: "Animate Dead", Magic: data.DeathMagic, CastCost: 50},
		} {
			m := planningField(spellbook.Spells{})
			a := m.GetArmyForTeam(side)
			first, second := a.units[0], a.units[1]
			if s.Name != "Phantom Warriors" {
				for _, u := range []*ArmyUnit{second, first} {
					u.TakeDamage(u.GetHealth(), DamageNormal)
					m.KillUnit(u)
					if s.Name == "Animate Dead" {
						break
					}
				}
			}
			// Only one vacancy remains in the caster's 3x3 block.
			cy := 15
			if side == TeamDefender {
				cy = 12
			}
			for x := 11; x <= 13; x++ {
				for y := cy - 1; y <= cy+1; y++ {
					m.setTileUnit(x, y, a.units[0])
				}
			}
			if _, ok := m.castingTarget(a, s); ok {
				t.Errorf("%v %s planned with no space", side, s.Name)
			}
			m.setTileUnit(12, cy, nil)
			m.InvokeSpell(&ProxySpellSystem{Model: m}, a, nil, s, func(bool) {})
			got := m.GetUnit(12, cy)
			if got == nil || !a.Casted || got.Team != side {
				t.Errorf("%v %s missed the open square", side, s.Name)
			} else if s.Name == "Raise Dead" && got != first {
				t.Error("AI should raise the first eligible unit in deployment order")
			}
		}
	}
}
