package maplib

import (
	"embed"
	"fmt"
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"slices"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib/hdart"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

//go:embed hdart/*.kage
var landscapeAssets embed.FS

type landscapeArt struct {
	surface                          *ebiten.Shader
	meadow, ocean, variation, shadow *ebiten.Image
	ranges                           rangeLayer
	foothills                        rangeMesh
	corruption                       corruptionLayer
}

// The shader and two base textures are shared by the planes.
var getLandscape = sync.OnceValue(func() *landscapeArt {
	art, err := loadLandscape()
	if err != nil {
		panic(fmt.Errorf("HD landscape: %w", err))
	}
	return art
})

// OceanTexture is the shared, read-only HD wave painting for overland
// and tactical water. Callers must not modify or dispose of it.
func OceanTexture() *ebiten.Image { return getLandscape().ocean }

// Kage has no imports. Link the shared sampling and shoreline functions
// here so the ground and the foothills cannot disagree on the waterline.
func mapShaderCode(name string) ([]byte, error) {
	files := []string{name}
	switch name {
	case "landscape":
		files = append(files, "coastline")
	case "ranges":
		files = append(files, "ground")
	case "foothills":
		files = append(files, "ground", "coastline")
	}
	var code []byte
	for _, part := range files {
		source, err := landscapeAssets.ReadFile("hdart/" + part + ".kage")
		if err != nil {
			return nil, err
		}
		code = append(code, source...)
		code = append(code, '\n')
	}
	return code, nil
}

func mapShader(name string) func() *ebiten.Shader {
	return sync.OnceValue(func() *ebiten.Shader {
		code, err := mapShaderCode(name)
		if err != nil {
			panic(err)
		}
		shader, err := ebiten.NewShader(code)
		if err != nil {
			panic(err)
		}
		return shader
	})
}

func loadLandscape() (*landscapeArt, error) {
	code, err := mapShaderCode("landscape")
	if err != nil {
		return nil, err
	}
	shader, err := ebiten.NewShader(code)
	if err != nil {
		return nil, err
	}
	art := &landscapeArt{surface: shader}
	images := map[string]*ebiten.Image{}
	for _, name := range []string{"meadow", "ocean"} {
		img, err := hdart.BaseTexture(name)
		if err != nil {
			return nil, fmt.Errorf("decode %s: %w", name, err)
		}
		images[name] = ebiten.NewImageFromImage(img)
	}
	art.meadow = images["meadow"]
	art.ocean = images["ocean"]
	art.variation = ebiten.NewImageFromImage(landscapeNoise())
	// Only raised markers (sites and resources) cast a shadow. Terrain
	// feathers directly into the ground and neighboring slopes.
	shadow := image.NewNRGBA(image.Rect(0, 0, 96, 96))
	for y := range shadow.Bounds().Dy() {
		for x := range shadow.Bounds().Dx() {
			dx, dy := (float64(x)-47.5)/48, (float64(y)-47.5)/48
			fade := max(0, 1-dx*dx-dy*dy)
			shadow.SetNRGBA(x, y, color.NRGBA{R: 8, G: 20, B: 21, A: byte(fade * fade * 144)})
		}
	}
	art.shadow = ebiten.NewImageFromImage(shadow)
	return art, nil
}

// Three independent, periodic value-noise fields. The shader uses the first
// two for winding rivers and the third for finer shoreline detail. Never
// consume game RNG state when drawing.
func landscapeNoise() *image.RGBA {
	const n = 512
	out := image.NewRGBA(image.Rect(0, 0, n, n))
	random := rand.New(rand.NewPCG(300, 147))
	for channel := range 3 {
		field := make([]float32, n*n)
		for frequency, amplitude := range []float32{.51, .25, .13, .07, .04} {
			count := 8 << frequency
			step := n / count
			values := make([]float32, count*count)
			for i := range values {
				values[i] = random.Float32() * amplitude
			}
			at := func(x, y int) float32 { return values[(y%count)*count+x%count] }
			interpolate := func(a, b, t float32) float32 { return a + (b-a)*t*t*(3-2*t) }
			for y := range n {
				cy := y / step
				fy := float32(y%step) / float32(step)
				for x := range n {
					cx := x / step
					fx := float32(x%step) / float32(step)
					s := interpolate(at(cx, cy), at(cx+1, cy), fx)
					t := interpolate(at(cx, cy+1), at(cx+1, cy+1), fx)
					field[y*n+x] += interpolate(s, t, fy)
				}
			}
		}
		for i, v := range field {
			out.Pix[4*i+channel] = byte(v * 255)
			out.Pix[4*i+3] = 255
		}
	}
	return out
}

// The terrain grid occupies one texel per tile. Use the live map, so a
// terrain-changing spell is visible immediately even after a save reload.
type landscapeGrid struct {
	texture *ebiten.Image
	pixels  []byte
	styles  map[int][]byte
	columns [][]int
	inset   minimapLayer
}

func terrainColor(kind terrain.TerrainType) (byte, byte, byte) {
	switch kind {
	case terrain.Ocean:
		return 255, 0, 128
	case terrain.Shore, terrain.Lake:
		return 210, 0, 128
	case terrain.River:
		return 0, 255, 128
	case terrain.Tundra:
		return 0, 0, 0
	default:
		return 0, 0, 128
	}
}

func (m *Map) landform(x, y int) terrain.TerrainType {
	return terrain.GetTile(m.Map.Terrain[m.WrapX(x)][y]).TerrainType()
}

func (m *Map) landscapeTexture() *ebiten.Image {
	w, h := m.Width(), m.Height()
	if m.landscape == nil || m.landscape.texture.Bounds().Size() != image.Pt(w, h) {
		m.landscape = &landscapeGrid{
			texture: ebiten.NewImage(w, h), pixels: make([]byte, 4*w*h),
			styles: make(map[int][]byte), columns: make([][]int, w),
		}
	}
	pixels := m.landscape.pixels
	dirty := false
	for x, col := range m.Map.Terrain {
		// Even edits that leave the ground color unchanged (e.g. grass to
		// forest) require new relief. Check the live IDs, including direct
		// edits that bypass the terrain-changing spell and Studio helpers.
		if slices.Equal(m.landscape.columns[x], col) {
			continue
		}
		m.landscape.columns[x] = append(m.landscape.columns[x][:0], col...)
		m.landscape.inset.valid = false
		for y, tile := range col {
			i := 4 * (y*w + x)
			depth, river, climate := terrainColor(terrain.GetTile(tile).TerrainType())
			if pixels[i] != depth || pixels[i+1] != river || pixels[i+2] != climate || pixels[i+3] != 255 {
				pixels[i], pixels[i+1], pixels[i+2], pixels[i+3] = depth, river, climate, 255
				dirty = true
			}
		}
	}
	if dirty {
		m.landscape.texture.WritePixels(pixels)
	}
	return m.landscape.texture
}

// DrawHDLandscape renders the projected terrain. Insets can skip thousands
// of unseen features on large planes. The caller still applies the fog mask
// over the continuous ground and water shader.
func (m *Map) DrawHDLandscape(screen *ebiten.Image, geom ebiten.GeoM, counter uint64, fog data.FogMap) {
	m.drawHDLandscape(screen, geom, counter, fog, false)
}

// DrawHDMinimap draws the fixed whole-plane sidebar projection. Scrolling
// views and the full-size atlas use DrawHDLandscape and never evict it.
func (m *Map) DrawHDMinimap(screen *ebiten.Image, geom ebiten.GeoM, counter uint64, fog data.FogMap) {
	m.drawHDLandscape(screen, geom, counter, fog, true)
}

func (m *Map) drawHDLandscape(screen *ebiten.Image, geom ebiten.GeoM, counter uint64, fog data.FogMap, minimap bool) {
	art := getLandscape()

	// Original tile geometry stays authoritative for placements, cursor
	// coordinates, fog, units, zoom and all sprite overlays.
	var transform ebiten.GeoM
	transform.Scale(float64(m.TileWidth()), float64(m.TileHeight()))
	transform.Concat(geom)
	transform.Concat(scale.ScaledGeom)
	if !transform.IsInvertible() {
		return
	}
	inverse := transform
	inverse.Invert()
	viewport := screen.Bounds()
	l, t := inverse.Apply(float64(viewport.Min.X), float64(viewport.Min.Y))
	r, b := inverse.Apply(float64(viewport.Max.X), float64(viewport.Max.Y))
	minX, maxX := int(math.Floor(l))-1, int(math.Ceil(r))+1
	minY, maxY := max(0, int(math.Floor(t))-1), min(m.Height(), int(math.Ceil(b))+1)
	if minY >= maxY {
		return
	}
	// Pass map coordinates independently of the source texture. An undo or
	// reload can place the grid elsewhere in the atlas, losing precision
	// if the shader has to subtract its origin after interpolation.
	vertex := func(x, y int) ebiten.Vertex {
		dx, dy := transform.Apply(float64(x), float64(y))
		return ebiten.Vertex{DstX: float32(dx), DstY: float32(dy), ColorR: float32(x), ColorG: float32(y)}
	}
	vertices := [4]ebiten.Vertex{vertex(minX, minY), vertex(maxX, minY), vertex(minX, maxY), vertex(maxX, maxY)}
	myrror := float32(0)
	if m.Plane == data.PlaneMyrror {
		myrror = 1
	}
	opts := ebiten.DrawTrianglesShaderOptions{
		Images:   [4]*ebiten.Image{m.landscapeTexture(), art.meadow, art.ocean, art.variation},
		Uniforms: map[string]any{"Time": float32(counter) * (.13 / 8), "OtherPlane": myrror},
	}
	screen.DrawTrianglesShader(vertices[:], []uint16{0, 1, 2, 1, 2, 3}, art.surface, &opts)
	region := hdart.Landscape(m.Plane)
	art.corruption.tiles = art.corruption.tiles[:0]
	drawExtras := func(target *ebiten.Image, x, y int) {
		extras := m.ExtraMap[image.Pt(m.WrapX(x), y)]
		if len(extras) == 0 {
			return
		}
		for _, kind := range ExtraDrawOrder {
			if extra := extras[kind]; extra != nil {
				if kind == ExtraKindCorruption {
					art.corruption.tiles = append(art.corruption.tiles, image.Pt(x, y))
				} else {
					art.drawExtra(target, transform, region, x, y, extra, counter)
				}
			}
		}
	}
	// Paint landmarks north to south for consistent overlap above the terrain.
	visit := func(draw func(int, int)) {
		for y := minY; y < maxY; y++ {
			for x := minX; x < maxX; x++ {
				if fog == nil || fog.GetFog(m.WrapX(x), y) != data.FogTypeUnexplored {
					draw(x, y)
				}
			}
		}
	}
	paintRelief := func(target *ebiten.Image) {
		tiles := image.Rect(minX, minY, maxX, maxY)
		art.foothills.drawFoothills(target, transform, m, tiles, fog, art, region)
		art.ranges.draw(target, transform, m, tiles, fog, art, region)
	}
	if minimap {
		cache := &m.landscape.inset
		if cache.refresh(m, viewport, transform, fog) {
			paintRelief(cache.layer)
			visit(func(x, y int) {
				mark, ok := cache.markers[image.Pt(m.WrapX(x), y)]
				if !ok {
					return
				}
				if mark.live {
					cache.positions = append(cache.positions, image.Pt(x, y))
				} else {
					drawExtras(cache.layer, x, y)
				}
			})
		}
		var op ebiten.DrawImageOptions
		op.GeoM.Translate(float64(viewport.Min.X), float64(viewport.Min.Y))
		screen.DrawImage(cache.layer, &op)
		for _, p := range cache.positions {
			drawExtras(screen, p.X, p.Y)
		}
	} else {
		paintRelief(screen)
		visit(func(x, y int) { drawExtras(screen, x, y) })
	}
	// Weather the finished terrain and its resources together. Settlements,
	// armies, node lights and the fog mask still draw above this pass.
	art.corruption.draw(screen, transform, m, fog, art.variation)
}

func placeFeature(transform ebiten.GeoM, feature *ebiten.Image, x, y, w, h float64) ebiten.DrawImageOptions {
	var opts ebiten.DrawImageOptions
	opts.Filter = ebiten.FilterLinear
	opts.GeoM.Scale(w/float64(feature.Bounds().Dx()), h/float64(feature.Bounds().Dy()))
	opts.GeoM.Translate(x-w/2, y-h)
	opts.GeoM.Concat(transform)
	return opts
}

func paintFeature(screen *ebiten.Image, transform ebiten.GeoM, feature *ebiten.Image, x, y, w, h, brightness float64) {
	opts := placeFeature(transform, feature, x, y, w, h)
	v := float32(brightness)
	opts.ColorScale.Scale(v, v, v, 1)
	screen.DrawImage(feature, &opts)
}

// Lay down fixed variations once per map size. Neighbours get different
// silhouettes on large sheets, even at the seam. Terrain changes, camera
// motion, loading a save and inspecting a tile never advance game RNG.
func placement(w, h, n int) []byte {
	rng := rand.New(rand.NewPCG(uint64(n+314), 0xceda))
	result := make([]byte, w*h)
	for i := range result {
		col := i % w
		start := rng.IntN(n)
		for j := range n {
			k := byte((start + j) % n)
			if n >= 4 && ((col > 0 && k == result[i-1]) || (i >= w && k == result[i-w]) || (col == w-1 && k == result[i-col])) {
				continue
			}
			// Up to five positions can already be assigned (above and
			// to either side, left and the wrapping right neighbor).
			if n >= 6 && i >= w {
				row := i - col - w
				if k == result[row+(col+w-1)%w] || k == result[row+(col+1)%w] {
					continue
				}
			}
			result[i] = k
			break
		}
	}
	return result
}

func (m *Map) brush(x, y int, variants []*ebiten.Image) *ebiten.Image {
	return variants[m.brushIndex(x, y, len(variants))]
}

func (m *Map) brushIndex(x, y, n int) int {
	choices := m.landscape.styles[n]
	if choices == nil {
		choices = placement(m.Width(), m.Height(), n)
		m.landscape.styles[n] = choices
	}
	return int(choices[m.WrapX(x)+y*m.Width()])
}

func (art *landscapeArt) drawRelief(screen *ebiten.Image, geo ebiten.GeoM, m *Map, r *hdart.Region, detail reliefDetail) {
	x, y, k := detail.x, detail.y, detail.kind
	// Wrapped coordinates keep all variation stable at the world's seam.
	seed := uint32(m.WrapX(x))*295075153 + uint32(y)*1664525
	seed = (seed ^ (seed >> 16)) * 2246822519
	seed ^= seed >> 13
	f := float64(seed%251) / 251
	g := float64((seed>>10)%251) / 251
	cx, cy := float64(x)+.5+.17*(f-.5), float64(y)+.98+.12*(g-.5)
	switch k {
	case terrain.Tundra:
		// Leave open spaces between snowdrifts.
		if (seed>>14)%10 < 6 {
			return
		}
		var op ebiten.DrawImageOptions
		op.Filter = ebiten.FilterLinear
		img := m.brush(x, y, r.Snow)
		w, h := .70+.35*g, .60+.34*f
		op.GeoM.Scale(w/float64(img.Bounds().Dx()), h/float64(img.Bounds().Dy()))
		op.GeoM.Translate(cx-w/2, cy-.46-h/2)
		op.GeoM.Concat(geo)
		op.ColorScale.ScaleAlpha(float32(.46 + .28*f))
		screen.DrawImage(img, &op)
		return
	case terrain.NatureNode, terrain.SorceryNode, terrain.ChaosNode:
		// While guarded, draw the landmark once in the encounter layer.
		if m.GetEncounter(m.WrapX(x), y) != nil {
			return
		}
		site := EncounterTypeNatureNode
		if k == terrain.SorceryNode {
			site = EncounterTypeSorceryNode
		}
		if k == terrain.ChaosNode {
			site = EncounterTypeChaosNode
		}
		art.landmark(screen, geo, r, site, float64(x)+.5, float64(y)+.94)
	}
}

func (art *landscapeArt) landmark(screen *ebiten.Image, geo ebiten.GeoM, r *hdart.Region, kind EncounterType, cx, cy float64) {
	paintFeature(screen, geo, art.shadow, cx+.04, cy+.075, 1.29, .58, 1)
	// Fit the original painting so adding a rim never moves or shrinks it.
	feature, pad := r.MapSite(int(kind))
	size := feature.Bounds().Size()
	ratio := math.Min(1/float64(size.X-2*pad), 1.15/float64(size.Y-2*pad))
	paintFeature(screen, geo, feature, cx, cy+ratio*float64(pad), ratio*float64(size.X), ratio*float64(size.Y), 1)
}

func (art *landscapeArt) drawExtra(screen *ebiten.Image, geo ebiten.GeoM, r *hdart.Region, x, y int, extra ExtraTile, counter uint64) {
	cx, cy := float64(x)+.5, float64(y)+.94
	switch e := extra.(type) {
	case *ExtraMagicNode, *ExtraVolcano:
		// The relief is part of the live grid. Node lights follow the
		// terrain pass on the gameplay map and in Map Studio.
	case *ExtraEncounter:
		if e.Type >= EncounterTypeLair && e.Type <= EncounterTypeSorceryNode {
			art.landmark(screen, geo, r, e.Type, cx, cy)
		}
	case *ExtraOpenTower:
		art.landmark(screen, geo, r, hdart.OpenTower, cx, cy)
	case *ExtraBonus:
		if img := hdart.MapBonus(e.Bonus); img != nil {
			paintFeature(screen, geo, art.shadow, cx+.03, cy, .84, .45, 1)
			paintFeature(screen, geo, img, cx, cy-.1, .62, .70, 1)
		}
	case *ExtraRoad:
		e.paintRoad(screen, geo, cx, float64(y)+.5, counter)
	}
}

// EncounterArtOn shares the map landmark with its confirmation panel and battle.
func EncounterArtOn(plane data.Plane, kind EncounterType) *ebiten.Image {
	if kind < EncounterTypeLair || kind > EncounterTypeSorceryNode {
		return nil
	}
	return hdart.Landscape(plane).Sites[kind]
}

func EncounterArt(kind EncounterType) *ebiten.Image { return EncounterArtOn(data.PlaneArcanus, kind) }

// DrawHDRegion projects a fog-free rectangle of the live map into the
// destination, including non-zero-origin subimages used by Studio and setup.
// The origin is in tiles so zooming never needs a resampled screenshot.
func (m *Map) DrawHDRegion(dst *ebiten.Image, left, top, columns, rows float64, tick uint64) {
	r := dst.Bounds()
	tw, th := float64(m.TileWidth()), float64(m.TileHeight())
	var geo ebiten.GeoM
	geo.Translate(-left*tw, -top*th)
	geo.Scale(float64(r.Dx())/(columns*scale.Scale(tw)), float64(r.Dy())/(rows*scale.Scale(th)))
	geo.Translate(scale.Unscale(float64(r.Min.X)), scale.Unscale(float64(r.Min.Y)))
	m.DrawHDLandscape(dst, geo, tick, nil)
}
