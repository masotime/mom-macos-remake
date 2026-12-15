package cityview

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	citylib "github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// Do not disclose a recent capture outside sight, identify a wizard before
// first contact or create a diplomatic relation just to draw the panel.
func scoutRelation(viewer, owner *player.Player, visible bool) *player.Relationship {
	if !visible || owner.IsNeutral() {
		return nil
	}
	r, _ := viewer.GetDiplomaticRelation(owner)
	return r
}

func scoutRuler(viewer, owner *player.Player, visible bool) string {
	if !visible {
		return ""
	}
	if owner.IsNeutral() {
		return "Independent"
	}
	r := scoutRelation(viewer, owner, visible)
	if r == nil {
		return "Unknown wizard"
	}
	name := owner.Wizard.Name
	switch r.Treaty {
	case data.TreatyPact:
		return name + " · Pact"
	case data.TreatyAlliance:
		return name + " · Alliance"
	case data.TreatyWar:
		return name + " · At war"
	}
	if r.PeaceCounter > 0 {
		return fmt.Sprintf("%s · Peace (%d)", name, r.PeaceCounter)
	}
	return name + " · No treaty"
}

// Do not fill a new outpost with a mature town's random houses. Keep the
// normal scenery, roads and shore. Add one dwelling per hundred residents.
func scoutBuildings(c *citylib.City, visible bool) []BuildingSlot {
	if !c.Outpost {
		return makeBuildingSlots(c)
	}
	if !visible {
		return nil
	}
	house := BuildingNormalHouse1
	switch c.Race.HouseType() {
	case data.HouseTypeTree:
		house = BuildingTreeHouse1
	case data.HouseTypeHut:
		house = BuildingHutHouse1
	}
	// Draw from back to front. The first residents cluster near the center.
	var slots []BuildingSlot
	for _, plot := range []struct{ x, y, order int }{
		{71, 24, 7}, {119, 25, 5}, {157, 25, 9},
		{54, 42, 4}, {96, 42, 1}, {140, 42, 3},
		{42, 64, 8}, {80, 64, 2}, {117, 64, 6},
	} {
		if plot.order <= c.GetOutpostHouses() {
			kind := house + building.Building((plot.order-1)%3)
			slots = append(slots, BuildingSlot{Building: kind, Point: image.Pt(plot.x, plot.y)})
		}
	}
	return slots
}

func scoutPopulation(c *citylib.City, visible bool) string {
	if c.Outpost {
		if !visible {
			return ""
		}
		return fmt.Sprintf("%d / 1,000 residents", c.Population)
	}
	return fmt.Sprintf("Population  %d", c.Citizens()*1000)
}

func scoutTitle(c *citylib.City, visible bool) string {
	title := c.String()
	if visible && !c.Outpost {
		if c.HasFortress() {
			title += "  ·  Fortress"
		}
		if c.HasSummoningCircle() {
			title += "  ·  Summoning Circle"
		}
	}
	return title
}

// Rival towns use a separate, read-only layout. Leave the garrison and
// enchantment hit areas in their model positions, including during faders.
func drawScoutTown(dst *ebiten.Image, city *citylib.City, box image.Rectangle, unit, ruler string, visible, guarded bool, a float32) {
	uilib.DrawHDPanel(dst, box, a)
	at := func(l, t, r, b int) image.Rectangle { return image.Rect(l, t, r, b).Add(box.Min) }
	w := box.Dx() - 6
	skin.Center(dst, scoutTitle(city, visible), at(9, 2, w-4, 17), 11, skin.Gold, a)
	skin.Text(dst, fmt.Sprintf("%v", city.Race), at(7, 16, 54, 26), 7.3, skin.Cream, a)
	skin.Center(dst, ruler, at(55, 16, 139, 26), 6.7, skin.Gold, a)
	skin.Text(dst, scoutPopulation(city, visible), at(141, 16, w, 26), 6.4, skin.Quiet, a)
	skin.Inset(dst, at(5, 26, w, 42), false, a)
	if city.Outpost {
		skin.Center(dst, "An outpost becomes a hamlet at 1,000 residents.", at(8, 27, w-3, 41), 6.8, skin.Cream, a)
	} else {
		// Keep the three roles in order. Reduce spacing for large late-game cities.
		counts := [...]int{city.Farmers, city.Workers, city.Rebels}
		gap := min(10., float64(w-12)/float64(max(1, counts[0]+counts[1]+counts[2])))
		col := 0
		for role, n := range counts {
			for range n {
				l := 8 + int(float64(col)*gap)
				skin.Image(dst, citizenArt(city.Race, role), at(l, 27, l+min(9, int(gap)), 40), a)
				col++
			}
		}
	}
	skin.Text(dst, "Garrison", at(6, 42, 47, 51), 6.8, skin.Gold, a)
	skin.Text(dst, unit, at(48, 42, 137, 51), 6.3, skin.Quiet, a)
	skin.Text(dst, "Enchantments", at(141, 42, w, 51), 6.3, skin.Gold, a)
	skin.Inset(dst, at(5, 51, 137, 91), false, a)
	if !visible {
		skin.Center(dst, "Outside scouting range", at(6, 51, 136, 91), 6, skin.Quiet, a)
	} else if !guarded {
		skin.Center(dst, "No visible garrison", at(6, 51, 136, 91), 6, skin.Quiet, a)
	}
	skin.Inset(dst, at(139, 51, w, 91), false, a)
	if city.Outpost {
		skin.Text(dst, "A successful attack destroys the outpost.", at(6, 91, w, 101), 6.5, skin.Gold, a)
	} else {
		skin.Text(dst, "Buildings", at(6, 91, w, 101), 7, skin.Gold, a)
	}
}

// The ten ticks represent hundreds of inhabitants until town status.
// The picture grows along with the outpost, including the inspection view.
func DrawOutpost(dst *ebiten.Image, box image.Rectangle, city *citylib.City, rename, guarded bool) {
	uilib.DrawHDPanel(dst, box, 1)
	at := func(l, t, r, b int) image.Rectangle { return image.Rect(l, t, r, b).Add(box.Min) }
	name := city.String()
	if rename {
		name = "New outpost founded"
	}
	skin.Text(dst, name, at(8, 4, 178, 20), 10, skin.Gold, 1)
	skin.Text(dst, fmt.Sprintf("%s  ·  %d / 1,000 residents", city.Race, city.Population), at(8, 19, 178, 29), 6.5, skin.Cream, 1)
	count := city.GetOutpostHouses()
	for i := range 10 {
		x := 7 + i*17
		skin.Inset(dst, at(x, 30, x+16, 45), i < count, 1)
		a := float32(.22)
		if i < count {
			a = 1
		}
		skin.Image(dst, OutpostDwelling(city.Race, i), at(x+1, 31, x+15, 44), a)
	}
	skin.Text(dst, "Garrison", at(7, 45, 99, 54), 6.5, skin.Gold, 1)
	skin.Text(dst, "Enchantments", at(111, 45, 179, 54), 6.5, skin.Gold, 1)
	skin.Inset(dst, at(6, 54, 106, box.Dy()-6), false, 1)
	skin.Inset(dst, at(109, 54, 177, box.Dy()-6), false, 1)
	if !guarded {
		skin.Center(dst, "No garrison", at(9, 60, 103, 86), 6.5, skin.Quiet, 1)
	}
	land := at(182, 8, box.Dx()-7, box.Dy()-6)
	plate := cityArt().meadow
	if city.Plane == data.PlaneMyrror {
		plate = moonlitLandscape()
	}
	drawArt(dst, plate, ebiten.DrawImageOptions{}, float64(land.Min.X), float64(land.Min.Y), float64(land.Dx()), float64(land.Dy()))
	for i, pos := range []image.Point{{17, 30}, {41, 33}, {5, 45}, {27, 48}, {48, 50}, {14, 60}, {34, 64}, {51, 66}, {1, 66}, {27, 67}} {
		if i >= count {
			break
		}
		r := image.Rectangle{Min: land.Min.Add(pos)}
		r.Max = r.Min.Add(image.Pt(19, 19))
		skin.Image(dst, OutpostDwelling(city.Race, i), r, 1)
	}
	skin.Outline(dst, land, skin.Brass, 1)
}
func DrawOutpostGuard(dst *ebiten.Image, r image.Rectangle, u units.StackUnit) {
	drawGarrison(dst, r, u)
}
