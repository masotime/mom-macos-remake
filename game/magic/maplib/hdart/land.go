package hdart

import (
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
)

type Region struct {
	Slopes, HillAtlas                          *ebiten.Image
	Woods, Peaks, Marsh, Volcanoes, Sand, Snow []*ebiten.Image
	landmarks
}

// The first eleven slots follow maplib.EncounterType. The last is the
// same tower after the defenders have been cleared from both planes.
const OpenTower = 11

type landmarks struct {
	Sites, mapSites [OpenTower + 1]*ebiten.Image
}

// MapSite includes a transparent gutter for the soft edge. Keep the
// original cutouts in Sites for battle and large inspection panels.
func (r *Region) MapSite(i int) (*ebiten.Image, int) {
	return r.mapSites[i], sitePadding
}

// Assign the plain and outlined versions together. The two Arcanus sheets
// use different cell orders from the Myrror sheet and also contain terrain.
func (p plate) locations(r *landmarks, order ...int) [12]*ebiten.Image {
	src := p.pixels()
	cells := p.cutFrom(src)
	for cell, site := range order {
		if site < 0 {
			continue // keep the shared tower
		}
		edge := siteEdge
		if site >= 8 && site <= 10 {
			edge = fineEdge // the node already has a luminous halo
		}
		r.Sites[site] = cells[cell]
		r.mapSites[site] = p.upload(outlined(src, p.box(cell, src.Bounds()), sitePadding, edge))
	}
	return cells
}

var features = [...]plate{
	{file: "relief", three: true, ys: [2]int{418, 825}, xs: [3][3]int{2: {418, 830}}},
	{file: "sites", three: true, ys: [2]int{430, 831}},
	{file: "crossings", three: true, ys: [2]int{574, 916}, xs: [3][3]int{0: {418, 837}}},
	{file: "highlands", ys: [2]int{363, 724}, xs: [3][3]int{0: {362, 721, 1059}, 2: {362, 721, 1086}}},
	{file: "marshes", ys: [2]int{362, 724}},
	{file: "faewood", ys: [2]int{360, 724}},
	{file: "nether", ys: [2]int{362, 724}},
	{file: "rift", ys: [2]int{362, 722}},
}

// Both sides of a planar tower use the same violet spire, with a gold
// ring when open. Copy the arrays by value so Arcanus can substitute its
// other sites without changing the Myrror set or uploading a second tower.
var riftSites = sync.OnceValue(func() landmarks {
	var sites landmarks
	features[7].locations(&sites, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, OpenTower)
	return sites
})

func region(slopes, atlas string, uplands, lowlands [12]*ebiten.Image) *Region {
	p, a := plate{file: slopes}, plate{file: atlas}
	return &Region{
		Slopes:    p.upload(p.read()),
		HillAtlas: a.upload(a.read()),
		landmarks: riftSites(),
		Woods:     uplands[0:4:4], Peaks: uplands[4:8:8],
		Marsh: lowlands[0:4:4], Volcanoes: lowlands[4:8:8],
		Sand: lowlands[8:10:10], Snow: lowlands[10:12:12],
	}
}

var arcanus = sync.OnceValue(func() *Region {
	base := features[0].prepareRelief()
	r := region("downland", "arcanus_hills", features[3].prepareRelief(), features[4].cut())
	features[1].locations(&r.landmarks, 1, -1, 3, 4, 5, 6, 9, 10, 8)
	other := features[2].locations(&r.landmarks, 0, 7)
	r.Woods = append(r.Woods, base[:3]...)
	r.Peaks = append(r.Peaks, base[3:5]...)
	r.Marsh = append(r.Marsh, base[7])
	r.Volcanoes = append(r.Volcanoes, base[8])
	r.Sand = append(r.Sand, other[3:6]...)
	r.Snow = append(r.Snow, other[6:9]...)
	return r
})

var myrror = sync.OnceValue(func() *Region {
	return region("moorland", "myrror_hills", features[5].prepareRelief(), features[6].cut())
})

func Landscape(plane data.Plane) *Region {
	if plane == data.PlaneMyrror {
		return myrror()
	}
	return arcanus()
}
