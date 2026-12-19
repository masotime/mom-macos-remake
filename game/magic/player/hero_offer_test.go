package player

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestHeroOfferShowsRecruitmentStats(t *testing.T) {
	for _, tc := range []struct {
		name             string
		warlord, crusade bool
		xp               int
		rank             units.HeroExperienceLevel
	}{
		{"ordinary", false, false, 0, units.ExperienceHero},
		{"Deth Stryke", true, false, 0, units.ExperienceMyrmidon},
		{"Crusade", false, true, 0, units.ExperienceMyrmidon},
		{"both", true, true, 20, units.ExperienceCommander},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := setup.WizardCustom{Banner: data.BannerGreen}
			if tc.warlord {
				w.Retorts = []data.Retort{data.RetortWarlord}
			}
			p := MakePlayer(w, true, 5, 5, nil, nil)
			if tc.crusade {
				p.GlobalEnchantments.Insert(data.EnchantmentCrusade)
			}
			h := hero.MakeHeroSimple(hero.HeroDethStryke)
			h.AddExperience(tc.xp)
			old, rank := h.OverworldUnit, h.GetHeroExperienceLevel()
			offer := p.PreviewHero(h)
			if offer.GetHeroExperienceLevel() != tc.rank || offer.GetExperience() != tc.xp {
				t.Fatalf("offer rank %v with %d XP", offer.GetHeroExperienceLevel(), offer.GetExperience())
			}
			if h.OverworldUnit != old || h.Status != hero.StatusAvailable || h.GetHeroExperienceLevel() != rank || p.Heroes[0] != nil || offer.Parent != offer {
				t.Fatal("preview changed the pool, occupied a slot or retained the original parent")
			}
			if !p.AddHero(h, 1, 2, data.PlaneMyrror) {
				t.Fatal("could not recruit")
			}
			stats := func(h *hero.Hero) [5]int {
				return [5]int{h.GetMeleeAttackPower(), h.GetRangedAttackPower(), h.GetDefense(), h.GetResistance(), h.GetHealth()}
			}
			if stats(h) != stats(offer) || h.GetHeroExperienceLevel() != tc.rank || h.Parent != h {
				t.Fatalf("offered %v, recruited %v", stats(offer), stats(h))
			}
		})
	}
}
