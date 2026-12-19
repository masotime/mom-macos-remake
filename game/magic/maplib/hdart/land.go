package hdart

import (
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
)

// The eleven locations are in maplib.EncounterType order. The twelfth
// is a tower after the defenders have been cleared from both planes.
type Region struct {
	Woods, Peaks, Hills, Marsh, Volcanoes, Sand, Snow []*ebiten.Image
	Sites                                             [12]*ebiten.Image
	lairs                                             [8]*ebiten.Image
}

// MapSite includes a transparent gutter for the soft edge. Keep the
// original cutouts in Sites for battle and large inspection panels.
func (r *Region) MapSite(i int) (*ebiten.Image, int) {
	if i < len(r.lairs) {
		return r.lairs[i], sitePadding
	}
	return r.Sites[i], 0
}

// Lairs occupy the first n cells of each sheet, ahead of nodes, open
// towers and terrain. Make both views while the painting is in memory.
func (p plate) locations(n int) ([12]*ebiten.Image, [8]*ebiten.Image) {
	src := p.pixels()
	var lairs [8]*ebiten.Image
	for i := range n {
		lairs[i] = p.upload(outlined(src, p.box(i, src.Bounds()), sitePadding, siteEdge))
	}
	return p.cutFrom(src), lairs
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

func region(hills, lowlands [12]*ebiten.Image) *Region {
	return &Region{
		Woods: hills[0:4:4], Peaks: hills[4:8:8], Hills: hills[8:12:12],
		Marsh: lowlands[0:4:4], Volcanoes: lowlands[4:8:8],
		Sand: lowlands[8:10:10], Snow: lowlands[10:12:12],
	}
}

var arcanus = sync.OnceValue(func() *Region {
	base := features[0].cut()
	sites, ruins := features[1].locations(6)
	other, gates := features[2].locations(2)
	r := region(features[3].cut(), features[4].cut())
	r.Woods = append(r.Woods, base[:3]...)
	r.Peaks = append(r.Peaks, base[3:5]...)
	r.Hills = append(r.Hills, base[5:7]...)
	r.Marsh = append(r.Marsh, base[7])
	r.Volcanoes = append(r.Volcanoes, base[8])
	r.Sand = append(r.Sand, other[3:6]...)
	r.Snow = append(r.Snow, other[6:9]...)
	r.Sites = [12]*ebiten.Image{
		other[0], sites[0], sites[1], sites[2],
		sites[3], sites[4], sites[5], other[1],
		sites[8], sites[6], sites[7], other[2],
	}
	r.lairs[0], r.lairs[7] = gates[0], gates[1]
	copy(r.lairs[1:7], ruins[:6])
	return r
})

var myrror = sync.OnceValue(func() *Region {
	r := region(features[5].cut(), features[6].cut())
	r.Sites, r.lairs = features[7].locations(8)
	return r
})

func Landscape(plane data.Plane) *Region {
	if plane == data.PlaneMyrror {
		return myrror()
	}
	return arcanus()
}
