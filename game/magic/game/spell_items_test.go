package game

import (
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/player"
)

func twoEquippedHeroes(t *testing.T, p *player.Player) (*hero.Hero, *hero.Hero) {
	t.Helper()
	c := p.GetCities()[0]
	first, second := p.HeroPool[hero.HeroBrax], p.HeroPool[hero.HeroGunther]
	for _, h := range []*hero.Hero{first, second} {
		if !p.AddHero(h, c.X, c.Y, c.Plane) {
			t.Fatal("could not hire hero")
		}
		h.SetStatus(hero.StatusEmployed)
		h.Equipment[2] = &artifact.Artifact{Type: artifact.ArtifactTypeMisc, Cost: 100}
	}
	first.Equipment[2].Cost = 500
	return first, second
}

func TestEarthquakeDefersRedistribution(t *testing.T) {
	g, _, p, _ := turnWorld()
	p.AIBehavior = ai.MakeEnemy2AI()
	a, b := twoEquippedHeroes(t, p)
	valuable := a.Equipment[2]
	b.Equipment[2].Powers = []artifact.Power{{Type: artifact.PowerTypeAbility1, Ability: data.ItemAbilityFlight}}
	if a.IsFlying() || !b.IsFlying() {
		t.Fatal("only second hero should be flying")
	}
	// The first hero drops a more valuable charm. Equipping it before
	// deciding the second hero's fate would remove Flight mid-spell.
	g.Model.shakeGarrison(p, p.GetCities()[0], 4, 1, func(int) int { return 0 })
	if a.GetHealth() > 0 || b.GetHealth() <= 0 || b.Equipment[2] != valuable {
		t.Fatalf("expected one survivor with the recovered charm, got %d, %d, %v", a.GetHealth(), b.GetHealth(), b.Equipment[2])
	}
}

func TestSpellRecoveryPerAward(t *testing.T) {
	for _, spell := range []string{"Chaos Rift", "Earthquake", "Nature's Wrath", "Call the Void", "Black Wind", "Fire Storm", "Ice Storm", "Meteor Storm"} {
		t.Run(spell, func(t *testing.T) {
			g, p, _, _ := turnWorld()
			c := p.GetCities()[0]
			a, b := twoEquippedHeroes(t, p)
			a.Equipment[0] = &artifact.Artifact{Type: artifact.ArtifactTypeSword}
			want := []*artifact.Artifact{a.Equipment[0], a.Equipment[2], b.Equipment[2]}
			for _, h := range []*hero.Hero{a, b} {
				h.AdjustHealth(1 - h.GetHealth())
			}
			site := a.GetPlanePoint()
			// One hit per hero and no successful defense rolls.
			var hitFirst, hitSecond bool
			roll := func(n int) int {
				if n == 10 {
					hit := &hitFirst
					if a.Status == hero.StatusDead {
						hit = &hitSecond
					}
					if !*hit {
						*hit = true
						return 9
					}
				}
				return 0
			}
			switch spell {
			case "Earthquake":
				g.Model.earthquake(c, p, roll)
			case "Nature's Wrath":
				g.naturesWrath(p, roll)
			case "Chaos Rift":
				c.AddEnchantment(data.CityEnchantmentChaosRift, data.BannerRed)
				var lost []string
				g.citySpellTurn(p, c, roll, &lost)
			default:
				g.Model.strikeArmy(p, p.ArmyAt(c.X, c.Y, c.Plane), spell, roll)
			}
			if a.GetHealth() > 0 || b.GetHealth() > 0 {
				t.Fatalf("test needs two casualties, got health %d, %d", a.GetHealth(), b.GetHealth())
			}
			count := 1
			if spell == "Meteor Storm" {
				count = 2
			}
			var got []*artifact.Artifact
			visits := 0
			for len(g.Model.Events) > 0 {
				if v, ok := (<-g.Model.Events).(*GameEventVault); ok {
					visits++
					if v.Player != p || v.Award == nil || *v.Award != site {
						t.Fatal("wrong owner or transfer site")
					}
					got = append(got, v.CreatedArtifact)
					got = append(got, v.Additional...)
				}
			}
			if visits != count || !slices.Equal(got, want) {
				t.Fatalf("got %d visits, %d items, want %d visits and three items in order", visits, len(got), count)
			}
		})
	}
}
