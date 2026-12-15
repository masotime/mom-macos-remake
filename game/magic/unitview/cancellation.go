package unitview

import (
	"fmt"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
)

// A unit card can be opened outside a campaign. Campaign callers also
// know what other troops depend on the selected unit for transport.
type CardSafety struct {
	Risk    func(data.UnitEnchantment) int
	Resolve func() bool
}

func (c CardSafety) warn(text string, e data.UnitEnchantment) string {
	if c.Risk == nil {
		return text
	}
	switch lost := c.Risk(e); lost {
	case 0:
		return text
	case 1:
		return text + " One unit will drown."
	default:
		return fmt.Sprintf("%s %d units will drown.", text, lost)
	}
}

type cardAbilities struct {
	UnitView
	safety CardSafety
	close  func()
}

func (c cardAbilities) RemoveEnchantment(e data.UnitEnchantment) {
	c.UnitView.RemoveEnchantment(e)
	if c.safety.Resolve != nil && c.safety.Resolve() {
		c.close()
	}
}

func removable(u UnitAbilities, e data.UnitEnchantment) bool {
	// Items, permanent mutations and Holy Arms can contribute visible
	// effects that cannot be cancelled as individual upkeep spells.
	switch e {
	case data.UnitEnchantmentNone, data.UnitEnchantmentChaosChannelsDemonSkin, data.UnitEnchantmentChaosChannelsDemonWings, data.UnitEnchantmentChaosChannelsFireBreath:
		return false
	}
	unit, ok := u.(UnitView)
	return !ok || slices.Contains(unit.GetUpkeepEnchantments(), e)
}

func cancelPrompt(u UnitAbilities, e data.UnitEnchantment, name string) string {
	if !removable(u, e) {
		return ""
	}
	text := fmt.Sprintf("Do you wish to turn off the %s spell?", name)
	if c, ok := u.(cardAbilities); ok {
		return c.safety.warn(text, e)
	}
	return text
}
