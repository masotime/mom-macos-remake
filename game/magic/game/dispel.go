package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// Suppress Magic is resolved for all rivals before any realm counter.
// Stopping at the first success also identifies the wizard to notify.
func (m *GameModel) counterSpell(caster *player.Player, spell spellbook.Spell, cost int, roll func(int) int) (bool, FizzleReason) {
	checks := []data.Enchantment{data.EnchantmentSuppressMagic}
	switch spell.Magic {
	case data.ChaosMagic:
		checks = append(checks, data.EnchantmentTranquility)
	case data.DeathMagic:
		checks = append(checks, data.EnchantmentLifeForce)
	}
	chance := spellbook.ComputeDispelChance(500, cost, spell.Magic, &caster.Wizard)
	for _, e := range checks {
		for _, other := range m.Players {
			if other != caster && !other.Defeated && other.HasEnchantment(e) && roll(250) < chance {
				return true, FizzleReason{Owner: other, Enchantment: e}
			}
		}
	}
	return false, FizzleReason{}
}

func (g *Game) dispelGlobal(caster *player.Player, action spellbook.Spell, strength int, owner *player.Player, e data.Enchantment) bool {
	if owner == nil || owner == caster || !owner.HasEnchantment(e) {
		return false
	}
	target := g.Model.GetSpellByName(e.String())
	if !target.Valid() {
		return false
	}
	chance := spellbook.GlobalDispelChance(action, strength, caster.IsHuman(), &caster.Wizard, target, &owner.Wizard)
	if !spellbook.RollDispelChance(chance) {
		return false
	}
	owner.RemoveEnchantment(e)
	if action.Name == "Spell Binding" && !caster.HasEnchantment(e) {
		// Binding transfers the ongoing effect. Only a fresh cast causes
		// diplomatic reactions or replaces paid spells such as Holy Weapon.
		caster.AddEnchantment(e)
	}
	for _, p := range g.Model.Players {
		p.UpdateUnrest()
	}
	g.RefreshUI()
	return true
}

func (m *GameModel) canTargetDisenchant(p *player.Player, x, y int, plane data.Plane) bool {
	if !p.IsTileExplored(x, y, plane) {
		return false
	}
	city, _ := m.FindCity(x, y, plane)
	// Towns and armies qualify even without active spells. An empty
	// node qualifies only when Warp Node is active.
	if city != nil || p.FindStack(x, y, plane) != nil || m.visibleEnemyArmy(p, x, y, plane) != nil {
		return true
	}
	node := m.GetMap(plane).GetMagicNode(x, y)
	return node != nil && node.Warped
}

// The same spell can act on a warped node, a town, and several split
// stacks. Each eligible effect gets a separate roll on the 250 scale.
func (m *GameModel) disenchant(caster *player.Player, spell spellbook.Spell, x, y int, plane data.Plane, roll func(int) int) int {
	strength := spell.Cost(true)
	if spell.Name == "Disenchant True" {
		strength *= 3
	}
	if caster.Wizard.RetortEnabled(data.RetortRunemaster) {
		strength *= 2
	}
	removed := 0
	dispel := func(cost int, realm data.MagicType, owner spellbook.RetortOwner) bool {
		if cost > 0 && roll(250) < spellbook.ComputeDispelChance(strength, cost, realm, owner) {
			removed++
			return true
		}
		return false
	}
	node := m.GetMap(plane).GetMagicNode(x, y)
	if node != nil && node.Warped && dispel(m.GetSpellByName("Warp Node").CastCost, data.ChaosMagic, nil) {
		node.Warped = false
		node.WarpedOwner = nil
	}
	town, _ := m.FindCity(x, y, plane)
	if town != nil {
		for _, e := range town.EnchantmentsInSlotOrder() {
			if e.Owner == caster.GetBanner() {
				continue
			}
			target := m.GetSpellByName(e.Enchantment.SpellName())
			if dispel(target.CastCost, target.Magic, m.DispelOwner(e.Owner)) {
				town.CancelEnchantment(e.Enchantment, e.Owner)
			}
		}
	}
	for _, p := range m.Players {
		previous := removed
		for _, stack := range p.FindAllStacks(x, y, plane) {
			for _, u := range stack.Units() {
				if p == caster {
					if u.GetBusy() == units.BusyStatusStasis && dispel(m.GetSpellByName("Stasis").CastCost, data.SorceryMagic, &p.Wizard) {
						u.SetBusy(units.BusyStatusNone)
						u.SetWorkTurns(0)
					}
					continue
				}
				if u.HasEnchantment(data.UnitEnchantmentSpellLock) {
					if dispel(150, data.SorceryMagic, &p.Wizard) {
						u.RemoveEnchantment(data.UnitEnchantmentSpellLock)
					}
					continue
				}
				effects := u.GetUpkeepEnchantments()
				data.SortUnitEnchantments(effects)
				for _, e := range effects {
					// Mutations occupy a different field in the classic game.
					switch e {
					case data.UnitEnchantmentChaosChannelsDemonWings, data.UnitEnchantmentChaosChannelsDemonSkin, data.UnitEnchantmentChaosChannelsFireBreath:
						continue
					}
					target := m.GetSpellByName(e.SpellName())
					if dispel(5*target.CastCost, target.Magic, &p.Wizard) {
						u.RemoveEnchantment(e)
					}
				}
			}
		}
		if removed > previous {
			m.drown(p, x, y, plane)
		}
	}
	if town != nil && removed > 0 {
		town.UpdateUnrest()
	}
	return removed
}

func (g *Game) cancelArea(caster *player.Player, s spellbook.Spell, x, y int, plane data.Plane) {
	if g.Model.disenchant(caster, s, x, y, plane, dice.IntN) > 0 {
		g.ResolveStackAt(x, y, plane)
		g.RefreshUI()
	}
}
