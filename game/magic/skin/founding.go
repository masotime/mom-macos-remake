package skin

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/util"
)

// The two original grassland paintings also cover a preview with no map.
// Keep the Studio menu in the same order as the artwork here.
var foundingSites = [...]struct {
	kind                   terrain.TerrainType
	label, arcanus, myrror string
}{
	{terrain.Grass, "Grassland", "firstlight", "strangedawn"},
	{terrain.Forest, "Forest", "founding-arcanus-forest", "founding-myrror-forest"},
	{terrain.Hill, "Hills", "founding-arcanus-hill", "founding-myrror-hill"},
	{terrain.Mountain, "Mountain", "founding-arcanus-mountain", "founding-myrror-mountain"},
	{terrain.Volcano, "Volcano", "founding-arcanus-volcano", "founding-myrror-volcano"},
	{terrain.River, "River", "founding-arcanus-river", "founding-myrror-river"},
	{terrain.Swamp, "Swamp", "founding-arcanus-swamp", "founding-myrror-swamp"},
	{terrain.Desert, "Desert", "founding-arcanus-desert", "founding-myrror-desert"},
	{terrain.Tundra, "Tundra", "founding-arcanus-tundra", "founding-myrror-tundra"},
}

// FoundingTerrains lists the settlement sites available in Cutscene Studio.
func FoundingTerrains(yield func(terrain.TerrainType, string) bool) {
	for _, site := range foundingSites {
		if !yield(site.kind, site.label) {
			return
		}
	}
}

func foundingArt(plane data.Plane, kind terrain.TerrainType) string {
	site := foundingSites[0]
	for _, s := range foundingSites {
		if s.kind == kind {
			site = s
			break
		}
	}
	if plane == data.PlaneMyrror {
		return site.myrror
	}
	return site.arcanus
}

// FoundingLandscape shares the wagon's per-scene cache. A tour of the
// different terrains in Studio need only keep the current painting live.
func FoundingLandscape(cache *util.ImageCache, plane data.Plane, kind terrain.TerrainType) *ebiten.Image {
	name := foundingArt(plane, kind)
	if images := cache.Cache[name]; len(images) != 0 {
		return images[0]
	}
	background := sheet(name)
	cache.Cache[name] = []*ebiten.Image{background}
	return background
}
