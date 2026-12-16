package studio

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
)

const (
	nodeWild = iota
	nodeMelded
	nodeGuardian
	nodeWarped
)

var nodeModes = [...]string{"Wild", "Melded", "Guardian", "Warped"}

// A temporary owner for the same influence shader that runs in a campaign.
// The actual nodes in the editor remain unclaimed.
type nodePreview struct {
	mode   int
	banner data.BannerType
}

func (v nodePreview) GetBanner() data.BannerType { return v.banner }

func (a *MapStudio) showMelds() bool {
	return a.brush.Layer == maplib.PaintSite && a.nodeView.mode != nodeWild
}

func (v *nodePreview) buttons() []mapButton {
	var buttons []mapButton
	for i, label := range nodeModes {
		c := button(box(922+170*i, 1294, 162, 68), label, func() { v.mode = i })
		c.selected = v.mode == i
		buttons = append(buttons, c)
	}
	for i, banner := range []data.BannerType{data.BannerGreen, data.BannerBlue, data.BannerRed, data.BannerPurple, data.BannerYellow} {
		c := button(box(1620+68*i, 1294, 60, 68), banner.String(), func() {
			v.banner = banner
			if v.mode == nodeWild {
				v.mode = nodeMelded
			}
		})
		c.selected = v.mode != nodeWild && v.banner == banner
		c.swatch = color.NRGBAModel.Convert(banner.Color()).(color.NRGBA)
		buttons = append(buttons, c)
	}
	return buttons
}

func (a *MapStudio) previewNode(src *maplib.ExtraMagicNode) maplib.ExtraMagicNode {
	node := *src
	if a.showMelds() {
		node.MeldingWizard = a.nodeView
		node.GuardianSpiritMeld = a.nodeView.mode == nodeGuardian
		node.Warped = a.nodeView.mode == nodeWarped
	}
	return node
}

func (a *MapStudio) drawNodeLights(dst *ebiten.Image, m *maplib.Map, left, top, cols, rows float64) {
	r := dst.Bounds()
	w, h := float64(r.Dx())/cols, float64(r.Dy())/rows
	tw, th := m.TileWidth(), m.TileHeight()
	for _, p := range m.GetMagicNodeLocations() {
		x, y := float64(p.X)-left, float64(p.Y)-top
		// The aura extends up to two squares beyond the landmark.
		if x < -3 || y < -3 || x > cols+2 || y > rows+2 {
			continue
		}
		node := a.previewNode(m.GetMagicNode(p.X, p.Y))
		var op ebiten.DrawImageOptions
		op.GeoM.Scale(scale.Unscale(w/float64(tw)), scale.Unscale(h/float64(th)))
		op.GeoM.Translate(scale.Unscale(float64(r.Min.X)+x*w), scale.Unscale(float64(r.Min.Y)+y*h))
		node.DrawLayer2(dst, nil, &op, a.tick, tw, th)
	}
}
