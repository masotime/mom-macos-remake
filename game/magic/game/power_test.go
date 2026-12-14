package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"image"
	"testing"
)

func TestNodeMasteryOrder(t *testing.T) {
	p := player.MakePlayer(setup.WizardCustom{Retorts: []data.Retort{data.RetortNodeMastery, data.RetortNatureMastery}}, true, 4, 4, nil, &player.NoGlobalEnchantments{})
	n := &maplib.ExtraMagicNode{MeldingWizard: p, Kind: maplib.MagicNodeNature, Zone: make([]image.Point, 7)}
	world := &maplib.Map{ExtraMap: map[image.Point]map[maplib.ExtraKind]maplib.ExtraTile{{}: {maplib.ExtraKindMagicNode: n}}}
	m := &GameModel{ArcanusMap: world, MyrrorMap: &maplib.Map{}}
	check := func(want int) {
		t.Helper()
		var amount float64
		got := m.PowerSources(p, func(_, _ string, value float64) { amount += value })
		if got != max(0, want) || amount != float64(want) {
			t.Fatalf("node %d, contribution %g, expected %d", got, amount, want)
		}
	}
	m.Settings.Magic = data.MagicSettingWeak
	check(12)
	m.RandomEvents = []*RandomEvent{{Type: RandomEventConjunctionChaos}}
	check(4)
	m.Settings.Magic = data.MagicSettingPowerful
	check(20)
	m.RandomEvents[0].Type = RandomEventConjunctionNature
	check(80)
	n.Warped = true
	check(-5)
	m.RandomEvents[0].Type = RandomEventManaShort
	check(0)
}
