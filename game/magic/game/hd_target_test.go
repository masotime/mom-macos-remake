package game

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
)

func TestInspectWizardWhileTargeting(t *testing.T) {
	old := scale.HD
	scale.HD = true
	defer func() { scale.HD = old }()
	for _, name := range []string{"Spell Blast", "Drain Power", "Cruel Unminding", "Subversion"} {
		t.Run(name, func(t *testing.T) {
			g, h, p, _ := conquestFixture()
			root := &ui.UI{}
			root.SetElementsFromArray(nil)
			g.HudUI = root
			h.Mana, p.Mana = 1, 200
			p.OrderSpell(spellbook.Spell{Name: "Fire Storm", Magic: data.ChaosMagic, CastCost: 150, Eligibility: spellbook.EligibilityOverlandOnly})
			p.CastingSpellProgress = 50
			g.inspectWizardTarget(h, p, 3)
			if len(root.GetHighestLayer()) != 0 {
				t.Fatal("disclosed an unknown rival")
			}
			h.AwarePlayer(p)
			p.AwarePlayer(h)
			g.doCastSpell(h, spellbook.Spell{Name: name})
			if len(g.Events) != 1 {
				t.Fatal("missing target screen")
			}
			choose := (<-g.Events).(*GameEventRunUI)
			root.AddGroup(choose.Group)
			controls := root.GetHighestLayer()
			target := controls[0]
			if target.RightClick == nil || target.Tooltip == nil {
				t.Fatal("no mirror action")
			}
			controls[1].RightClick(controls[1])
			p.Banished = true
			target.RightClick(target)
			p.Banished, p.Defeated = false, true
			target.RightClick(target)
			p.Defeated = false
			if root.GetHighestLayerValue() != target.Layer {
				t.Fatal("opened inactive wizard")
			}
			if name == "Spell Blast" {
				target.LeftClickRelease(target)
			}
			target.RightClick(target)
			top := root.GetHighestLayer()
			if len(top) != 1 || top[0].Layer <= target.Layer || top[0].Escape == nil || top[0].Tooltip == nil {
				t.Fatal("expected a modal mirror with retort help")
			}
			top[0].Escape(top[0])
			if len(root.Delays) != 1 {
				t.Fatal("mirror did not start closing")
			}
			root.Delays[0].Func()
			if root.GetHighestLayer()[0] != target || choose.Quit.Err() != nil || h.Mana != 1 || p.Mana != 200 || p.CastingSpellProgress != 50 || len(g.Events) != 0 {
				t.Fatal("inspecting a rival committed or cancelled the order")
			}
			for _, e := range controls {
				if e.Escape != nil {
					e.Escape(e)
					break
				}
			}
			if choose.Quit.Err() == nil {
				t.Fatal("second escape did not cancel spell targeting")
			}
		})
	}
}
