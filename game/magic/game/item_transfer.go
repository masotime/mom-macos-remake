package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/player"
)

const itemTransferCost = 20

// The origin of an item held on the cursor changes on each swap. Returning
// it to storage is free. A newly pulled item starts at the fortress.
type carriedItem struct {
	Item     *artifact.Artifact
	Location data.PlanePoint
	origin   data.PlanePoint
	waiting  []*artifact.Artifact
}

func fortressPoint(p *player.Player) data.PlanePoint {
	if c := p.FindFortressCity(); c != nil {
		return c.GetPlanePoint()
	}
	return data.PlanePoint{X: -1, Y: -1}
}

func pickup(p *player.Player, item *artifact.Artifact, award *data.PlanePoint, more ...*artifact.Artifact) carriedItem {
	point := fortressPoint(p)
	if award != nil {
		point = *award
	}
	return carriedItem{Item: item, Location: point, origin: point, waiting: more}
}

// Swapping with a full slot puts the displaced piece on the cursor first.
// Each new trophy still starts at the award site, even after a vault swap.
func (c *carriedItem) advance() {
	if c.Item == nil && len(c.waiting) > 0 {
		c.Item, c.waiting = c.waiting[0], c.waiting[1:]
		c.Location = c.origin
	}
}

func (c carriedItem) transferCost(h *hero.Hero) int {
	if c.Item == nil || c.Location == h.GetPlanePoint() {
		return 0
	}
	return itemTransferCost
}

func (c *carriedItem) store(p *player.Player, index int) {
	c.Item, p.VaultEquipment[index] = p.VaultEquipment[index], c.Item
	c.Location = fortressPoint(p)
	c.advance()
}

// Evaluate the equipment after the swap on a copy. Enchantments can come
// from another item or a spell, and a different group may have a carrier.
func (m *GameModel) safeToSwap(p *player.Player, h *hero.Hero, slot int, incoming *artifact.Artifact) bool {
	if h.Equipment[slot] == nil {
		return true
	}
	x, y, plane := h.GetX(), h.GetY(), h.GetPlane()
	w := m.GetMap(plane)
	if w == nil || w.Data == nil || !w.IsWater(x, y) {
		return true
	}
	after, unit := *h, *h.OverworldUnit
	after.OverworldUnit = &unit
	after.SetParent(&after)
	after.Equipment[slot] = incoming
	roster := p.GetUnits(x, y, plane)
	for i, u := range roster {
		if u == h {
			roster[i] = &after
		}
	}
	return len(player.MakeUnitStackFromUnits(roster).Stranded()) == 0
}

// All validation is repeated on confirmation. A cancelled or rejected swap
// cannot take mana, detach equipment or change the held item's origin.
func (c *carriedItem) equip(m *GameModel, p *player.Player, h *hero.Hero, slot int) bool {
	price := c.transferCost(h)
	if p.Mana < price || c.Item != nil && !h.GetArtifactSlots()[slot].CompatibleWith(c.Item.Type) || !m.safeToSwap(p, h, slot, c.Item) {
		return false
	}
	defer m.watchTravel(p, h)()
	p.Mana -= price
	c.Item, h.Equipment[slot] = h.Equipment[slot], c.Item
	c.Location = h.GetPlanePoint()
	c.advance()
	return true
}
