package combat

import (
	"image"
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestPreviewClocks(t *testing.T) {
	spells, skills := SpellsForPreview(), Abilities()
	if len(spells) != 94 || len(skills) != 18 {
		t.Fatalf("%d spells and %d special actions", len(spells), len(skills))
	}
	seen := map[Effect]bool{}
	for _, e := range append(spells, skills...) {
		if e.Name == "" || seen[e] || len(e.Variants()) == 0 {
			t.Fatal(e)
		}
		seen[e] = true
		for k := range e.Variants() {
			p := Preview{Effect: e, Variant: k}
			last := -1
			for _, m := range p.Moments() {
				if m.Start <= last || m.Frame < m.Start || m.Frame >= p.Duration() {
					t.Fatalf("unreachable cue for %s (%d): %+v", p.Name, k, m)
				}
				last = m.Frame
			}
			if ticks := p.SoundTicks(); len(ticks) == 0 || !slices.IsSorted(ticks) || ticks[0] < 0 || ticks[len(ticks)-1] >= p.Duration() {
				t.Fatal(e.Name, ticks)
			}
		}
	}
}

func TestPreviewCursesAndSummons(t *testing.T) {
	r := NewRehearsal(units.Longbowmen, units.GuardianSpirit, data.BannerBlue, data.BannerRed)
	defer r.Close()
	p := Preview{Effect: LookupEffect("Warp Creature")}
	for i, curse := range []data.UnitEnchantment{data.UnitCurseWarpCreatureMelee, data.UnitCurseWarpCreatureDefense, data.UnitCurseWarpCreatureResistance, data.UnitEnchantmentNone, data.UnitCurseWarpCreatureMelee} {
		p.Variant = i
		u := previewUnit(r.actor)
		p.status(u, p.Frames)
		if u.HasCurse(curse) != (i != 3) || u.HasEnchantment(data.UnitEnchantmentHolyWeapon) != (i == 4) {
			t.Fatalf("wrong result %v / %v", u.Enchantments, u.Curses)
		}
		if i == 4 && len(u.Curses) != 1 {
			t.Fatal("the curse should coexist with the boon")
		}
		u = previewUnit(r.actor)
		p.status(u, p.Frames-1)
		if len(u.Curses) != 0 || len(r.actor.GetEnchantments()) != 0 {
			t.Fatal("curse leaked across scrub")
		}
	}
	for _, e := range SpellsForPreview() {
		if u, ok := e.Summon(); ok && (u.Name == "" || e.Scope != Conjure || risingHeight(e.Frames) != 0) {
			t.Fatal("summon", e.Name)
		}
	}
}

func TestStatusCombinations(t *testing.T) {
	r := NewRehearsal(units.Longbowmen, units.GuardianSpirit, data.BannerBlue, data.BannerRed)
	defer r.Close()
	list := Statuses()
	if len(list) != 48 {
		t.Fatalf("expected all 48 statuses, found %d", len(list))
	}
	seen := map[string]bool{}
	for _, a := range list {
		if seen[a.Name] || a.Name == "" || a.Realm == data.MagicNone {
			t.Fatal("invalid status", a)
		}
		seen[a.Name] = true
		for _, b := range list {
			if a == b {
				continue
			}
			u := previewUnit(r.actor)
			addStatus(u, a.Status)
			addStatus(u, b.Status)
			if !slices.Contains(u.GetEnchantments(), a.Status) || !slices.Contains(u.GetEnchantments(), b.Status) || len(r.actor.GetEnchantments()) != 0 {
				t.Fatal(a, b)
			}
			if u.IsInvisible() != (a.Status == data.UnitEnchantmentInvisibility || b.Status == data.UnitEnchantmentInvisibility) {
				t.Fatal("visibility", a, b)
			}
		}
	}
}

func TestEffectsObserver(t *testing.T) {
	m := planningField(spellbook.Spells{})
	s := &CombatScreen{Model: m}
	s.observeEffects()
	s.observeEffects()
	a, d := m.AttackingArmy.units[0], m.DefendingArmy.units[0]
	o := &m.Observer
	o.FireBreathAttack(a, d, 1)
	o.LightningBreathAttack(a, d, 1)
	o.ThrowAttack(a, d, 1)
	o.StoneGazeAttack(a, d, 1)
	o.DeathGazeAttack(a, d, 1)
	o.DoomGazeAttack(a, d, 1)
	o.PoisonTouchAttack(a, d, 1)
	o.LifeStealTouchAttack(a, d, 1)
	o.StoningTouchAttack(a, d, 1)
	o.DispelEvilTouchAttack(a, d, 1)
	o.DeathTouchAttack(a, d, 1)
	o.DestructionAttack(a, d, 1)
	o.ImmolationAttack(a, d, 1)
	o.CauseFear(a, d, 1)
	o.MeleeAttack(a, d, []int{1})
	o.WallOfFire(d, 1)
	// The observer sees contact and no-ops, never rolls or applies damage.
	o.CauseFear(a, d, 0)
	o.LifeStealTouchAttack(a, d, 0)
	if len(m.cues.active) != 16 || d.GetDamage() != 0 {
		t.Fatal("duplicate or missing cue", m.cues.active)
	}
	v := &MagicVortex{X: d.X, Y: d.Y}
	m.vortexDamage(v, &FakeDamageIndicators{}, func(int) int { return 0 }, ComputeRoll)
	seen := map[string]bool{}
	for _, q := range m.cues.active {
		if q.clip.Scope != Technique || q.tick >= 0 {
			t.Fatal(q)
		}
		if !q.clip.vortex() && q.at != image.Pt(d.X, d.Y) {
			t.Fatal("wrong target", q)
		}
		seen[q.clip.Name] = true
	}
	dst := ebiten.NewImage(160, 160)
	defer dst.Deallocate()
	for _, e := range Abilities() {
		if !seen[e.Name] {
			t.Fatal("no battle cue for", e.Name)
		}
		for tick := range e.Frames {
			if !(spellClock{e, tick}).interaction(radiance{dst, 50, 90, 1}, radiance{dst, 95, 90, 1}) {
				t.Fatal("missing interaction", e.Name, tick)
			}
		}
	}
	for range 240 {
		s.advanceCues()
	}
	if len(m.cues.active) > 0 {
		t.Fatal("stranded abilities")
	}
	m.cues.visible = func(u *ArmyUnit) bool { return u != a }
	o.ThrowAttack(a, d, 3)
	o.FireBreathAttack(d, a, 1)
	if len(m.cues.active) > 0 {
		t.Fatal("revealed invisible company")
	}
}
