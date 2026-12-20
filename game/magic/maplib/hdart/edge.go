package hdart

import (
	"image"
	"image/color"
	"image/draw"
)

// Distances are in thirds of a source pixel. At gameplay scale the
// parchment rim is about a pixel wide and fades into a soft shadow.
const sitePadding = 21
const edgeLimit = 3 * sitePadding

func siteEdge(d int) color.NRGBA {
	light := min(18, max(0, 30-d))
	return color.NRGBA{
		uint8(23 + 232*light/18), uint8(13 + 219*light/18), uint8(10 + 158*light/18),
		uint8(min(205, (edgeLimit-d)*6)),
	}
}

// Towns need to read over pale snow and dark trees. A narrow gilt line
// separates the roof colors from the dark ink around the silhouette.
func townEdge(d int) color.NRGBA {
	light := min(8, max(0, 13-d))
	return color.NRGBA{
		uint8(21 + 230*light/8), uint8(15 + 192*light/8), uint8(12 + 109*light/8),
		uint8(min(241, max(0, 42-d)*12)),
	}
}

// A shorter taper leaves gaps between antlers and branches. The fine
// cutouts have at least 11px of clear space inside their resource cell.
func fineEdge(d int) color.NRGBA {
	if d >= 33 {
		return color.NRGBA{}
	}
	c := siteEdge(d * 3 / 2)
	c.A = uint8(min(185, (33-d)*14))
	return c
}

// Two chamfer passes, baked once from the opaque part of the painting.
// Extend the cutout with empty pixels, never the adjacent cell's paint.
// An extra guard row and column keep the diagonal reads in bounds.
func outlined(src *image.NRGBA, box image.Rectangle, pad int, edge func(int) color.NRGBA) *image.NRGBA {
	w, h := box.Dx()+2*pad, box.Dy()+2*pad
	stride := w + 2
	dist := make([]uint8, stride*(h+2))
	for i := range dist {
		dist[i] = edgeLimit
	}
	for y := range h {
		for x := range w {
			i := (y+1)*stride + x + 1
			if x >= pad && x < w-pad && y >= pad && y < h-pad &&
				src.NRGBAAt(box.Min.X+x-pad, box.Min.Y+y-pad).A >= 136 {
				dist[i] = 0
			} else {
				dist[i] = min(dist[i], dist[i-1]+3, dist[i-stride]+3, dist[i-stride-1]+4, dist[i-stride+1]+4)
			}
		}
	}
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := h - 1; y >= 0; y-- {
		for x := w - 1; x >= 0; x-- {
			i := (y+1)*stride + x + 1
			d := min(dist[i], dist[i+1]+3, dist[i+stride]+3, dist[i+stride-1]+4, dist[i+stride+1]+4)
			dist[i] = d
			if d > 0 && d < edgeLimit {
				dst.SetNRGBA(x, y, edge(int(d)))
			}
		}
	}
	draw.Draw(dst, dst.Bounds().Inset(pad), src, box.Min, draw.Over)
	return dst
}
