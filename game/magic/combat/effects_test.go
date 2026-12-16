package combat

import (
	"os"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func useHD(t *testing.T) {
	old := scale.HD
	scale.HD = true
	t.Cleanup(func() { scale.HD = old })
}

func TestEffectClocks(t *testing.T) {
	useHD(t)
	target := &ArmyUnit{}
	for name, e := range effectBook {
		calls := 0
		p := hdCast(name, target, func(u *ArmyUnit) {
			if u != target {
				t.Errorf("%s wrong impact", name)
			}
			calls++
		})
		if e.Name == "Warp Creature" && e.Frames != 60 {
			t.Error("helix should last one second")
		}
		for tick := 0; tick < e.Frames; tick++ {
			if calls != 0 || p.fx.tick != tick || p.Exploding != (tick >= e.Flight) || p.advanceSpell() != (tick+1 < e.Frames) {
				t.Fatalf("%s phase at %d", name, tick)
			}
		}
		if p.advanceSpell() || calls != 1 {
			t.Errorf("%s applied %d times", name, calls)
		}
	}
}

func TestRetailHDCasts(t *testing.T) {
	root := os.Getenv("MOM_DATA")
	if root == "" {
		t.Skip("set MOM_DATA to check the local combat catalog")
	}
	useHD(t)
	all, err := spellbook.ReadSpellsFromCache(lbx.CacheFromPath(root))
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, spell := range all.CombatSpells(true).Spells {
		if !spell.Valid() {
			continue
		}
		t.Run(spell.Name, func(t *testing.T) {
			e := LookupEffect(spell.Name)
			if e.Name != spell.DisplayName() || e.Realm != spell.Magic || seen[e.Name] {
				t.Errorf("effect %q realm %v for %v (%v)", e.Name, e.Realm, spell.Name, spell.Magic)
			}
			seen[e.Name] = true
			m, a := retailCastField(all, spell)
			// No sprite cache. Exercise the actual screen factories used by
			// InvokeSpell and the exact callback, independent of frame data.
			s := &CombatScreen{Model: m, CameraScale: 1}
			s.observeEffects()
			calls := 0
			m.InvokeSpell(s, a, nil, spell, func(ok bool) {
				if ok {
					calls++
				}
			})
			match := false
			for len(m.Events) > 0 {
				switch ev := (<-m.Events).(type) {
				case *CombatEventGlobalSpell:
					match = match || ev.Name == e.Name
				case *CombatCreateWallOfFire:
					s.wallCast("Wall of Fire")
				case *CombatCreateWallOfDarkness:
					s.wallCast("Wall of Darkness")
				case *CombatEventSummonUnit:
					if ev.Unit.Height != risingHeight(0) {
						t.Errorf("initial height %d", ev.Unit.Height)
					}
					ev.Unit.SetHeight(risingHeight(54))
				}
			}
			for _, p := range m.Projectiles {
				if p.fx.clip.Name == "" || p.Explode != nil || p.Animation != nil {
					t.Error("classic animation in HD cast")
				}
				match = match || p.fx.clip == e
			}
			if calls != 1 || !a.Casted || !match {
				t.Fatalf("cast %d, missing effect %v", calls, !match)
			}
			for tick := uint64(0); m.UpdateProjectiles(tick, s, s); tick++ {
				if tick > 160 {
					t.Fatal("never finished")
				}
			}
			if calls != 1 {
				t.Error("animation repeated cast")
			}
		})
	}
	if len(seen) != 92 {
		t.Fatalf("%d unique retail casts", len(seen))
	}
}

func TestEffectRecipes(t *testing.T) {
	dst := ebiten.NewImage(150, 150)
	defer dst.Deallocate()
	for name, e := range effectBook {
		for _, tick := range []int{0, e.Flight, e.Frames / 2, e.Frames - 1} {
			if !(spellClock{e, tick}).draw(radiance{dst, 75, 85, 1}) {
				t.Fatalf("%s missing at %d", name, tick)
			}
		}
	}
}

func TestSalvos(t *testing.T) {
	for _, count := range []int{3, 4, 5} {
		m := strategicFixture(true, units.Pegasai, units.GreatDrake)
		s := &CombatScreen{Model: m}
		s.observeEffects()
		target := m.DefendingArmy.units[0]
		start := target.GetHealth()
		coin := false
		m.callLightning(m.DefendingArmy, func(n int) int {
			if n == 3 {
				return count - 3
			}
			coin = !coin
			if coin {
				return 1
			}
			return 0
		})
		if len(m.cues.active) != count {
			t.Fatalf("expected %d bolts, got %v", count, m.cues.active)
		}
		for i, c := range m.cues.active {
			if c.clip.Name != "Lightning Bolt" || c.tick != -1-i*lightningInterval {
				t.Fatal("wrong timing", c)
			}
			start -= c.damage
		}
		for range 150 {
			s.advanceCues()
		}
		if len(s.DamageIndicators) != count || target.GetHealth() != start || len(m.cues.active) > 0 {
			t.Fatal("salvo did not match real damage", count)
		}
	}
}

func TestRoundCueVisibilityAndWrack(t *testing.T) {
	m := strategicFixture(true, units.Pegasai, units.HighMenSpearmen)
	s := &CombatScreen{Model: m}
	s.observeEffects()
	u := m.DefendingArmy.units[0]
	m.cues.visible = func(*ArmyUnit) bool { return false }
	m.cues.show("Wrack", u, 1)
	if len(m.cues.active) > 0 {
		t.Fatal("cue disclosed hidden unit")
	}
	m.cues.visible = func(*ArmyUnit) bool { return true }
	m.wrack(m.DefendingArmy, func(int) int { return 0 })
	if len(m.cues.active) != 0 || u.GetDamage() != 0 {
		t.Fatal("a fully resisted Wrack should leave no hit cue")
	}
	m.wrack(m.DefendingArmy, func(int) int { return 9 })
	if len(m.cues.active) != 1 || m.cues.active[0].clip.Name != "Wrack" || m.cues.active[0].damage == 0 {
		t.Fatal("wrack cue missing")
	}
	for range 42 {
		s.advanceCues()
	}
	if len(s.DamageIndicators) != 1 || len(m.cues.active) != 0 {
		t.Fatal("last blow disappeared")
	}
}

func TestWarpDelayAndArmyInvisibility(t *testing.T) {
	useHD(t)
	m := planningField(spellbook.Spells{})
	s := &CombatScreen{Model: m}
	u := m.DefendingArmy.units[0]
	m.AddProjectile(s.CreateWarpCreatureProjectile(u, 30))
	for tick := range 59 {
		m.UpdateProjectiles(uint64(tick), s, s)
		if len(u.Curses) > 0 {
			t.Fatal("warp applied before the helix finished")
		}
	}
	m.UpdateProjectiles(59, s, s)
	if len(u.Curses) != 1 {
		t.Fatal("expected a single successful curse", u.Curses)
	}
	a := m.AttackingArmy
	m.AddEnchantment(a.Player, data.CombatEnchantmentMassInvisibility)
	for _, army := range []*Army{a, m.DefendingArmy} {
		for _, unit := range army.units {
			if unit.IsInvisible() != (army == a) {
				t.Error("invisibility on wrong side")
			}
		}
	}
}
