package combat

import (
	"embed"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/colorm"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/game/magic/unitview"
	"github.com/kazzmir/master-of-magic/game/magic/util"
)

// One transparent sheet for each pose. Rows are N, NE, E, SE and S, SW, W, NW.
// Regenerate with macos/art/figure/bake.py. Blender is a build-time tool.
//
//go:embed hdart/*-??.png
var guardSheets embed.FS

const (
	guardWidth   = 280
	guardHeight  = 210
	guardFoot    = 168
	guardDensity = 7
	guardPoses   = 12
)

// Animation timing is relative to each movement or exchange. The middle of
// the forward pose coincides with the combat model applying damage at tick 21.
func (combat *CombatScreen) guardPose(u *ArmyUnit) int {
	switch {
	case u == combat.shooter && combat.Counter-combat.releaseAt < 19:
		return [...]int{7, 8, 9, 10}[(combat.Counter-combat.releaseAt)/5]
	case u.Attacking:
		elapsed := combat.Counter - combat.meleeStart
		if elapsed >= 6 && elapsed < 34 {
			return [...]int{7, 8, 9, 10}[(elapsed-6)/7]
		}
	case u.Defending:
		if combat.Counter-combat.meleeStart < 36 {
			return 11
		}
	case u.Moving:
		return 1 + int((combat.Counter-combat.moveStart)/4%6)
	case u.Unit != nil:
		// A rooted or sleeping flier holds the rest pose. Active actions
		// above still take precedence (a webbed unit may defend).
		if u.IsAsleep() || u.IsWebbed() {
			return 0
		}
		switch rigFor(u.Unit).cycle {
		case "air", "hover":
			return 1 + int(combat.Counter/5%6)
		case "sea":
			return 1 + int(combat.Counter/8%6)
		}
	}
	return 0
}

// Each facet in the Blender mesh has its own material. Only cloth and
// enamel have green chroma, so the lighting and metallic detail survive a
// banner change. Preserve the luma variations and the alpha coverage.
var clothColors = map[data.BannerType]color.RGBA{
	data.BannerGreen:  {18, 161, 99, 255},
	data.BannerBlue:   {30, 112, 221, 255},
	data.BannerRed:    {213, 44, 52, 255},
	data.BannerYellow: {255, 181, 13, 255},
	data.BannerPurple: {164, 59, 224, 255},
	data.BannerBrown:  {151, 86, 47, 255},
}

func dyeGuard(sheet *image.NRGBA, banner data.BannerType) {
	dye := clothColors[banner]
	for i := 0; i < len(sheet.Pix); i += 4 {
		p := sheet.Pix[i : i+4]
		g := int(p[1])
		chroma := g - max(int(p[0]), int(p[2]))
		if p[3] == 0 || chroma <= 0 {
			continue
		}
		// A mixed edge still contains the neighbouring metal or leather.
		weight := min(g, chroma*10/7)
		for channel, pigment := range [...]uint8{dye.R, dye.G, dye.B} {
			p[channel] = uint8(min(255, int(p[channel])*(g-weight)/g+int(pigment)*weight/180))
		}
	}
}

func readGuardSheet(pose int, banner data.BannerType) (*image.NRGBA, error) {
	return readFormation("guard", pose, banner)
}

func readFormation(role string, pose int, banner data.BannerType) (*image.NRGBA, error) {
	f, err := guardSheets.Open(fmt.Sprintf("hdart/%s-%02d.png", role, pose))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	raw, err := png.Decode(f)
	if err != nil {
		return nil, err
	}
	sheet, ok := raw.(*image.NRGBA)
	if !ok || sheet.Rect != image.Rect(0, 0, 4*guardWidth, 2*guardHeight) {
		return nil, fmt.Errorf("unexpected formation sheet format %T %v", raw, raw.Bounds())
	}
	dyeGuard(sheet, banner)
	return sheet, nil
}

func guardCell(facing units.Facing) image.Rectangle {
	x, y := int(facing)%4*guardWidth, int(facing)/4*guardHeight
	return image.Rect(x, y, x+guardWidth, y+guardHeight)
}

// A card measures the visible pixels of the CPU copy during upload.
// Only the texture and measurements survive opening the card.
func uploadFormation(role string, pose int, banner data.BannerType) (*ebiten.Image, *image.NRGBA) {
	sheet, err := readFormation(role, pose, banner)
	if err != nil {
		log.Printf("Reading HD %s: %v", role, err)
		return nil, nil
	}
	return ebiten.NewImageFromImage(sheet), sheet
}

// Cache by pose and banner in the battle's existing image cache. Sheets for
// unused poses and other teams are never loaded. If an embedded sheet is
// damaged, log it once. The caller uses the matching painted portrait.
func guardImage(cache *util.ImageCache, u *ArmyUnit, facing units.Facing, pose int) *ebiten.Image {
	if !scale.HD || facing < units.FacingUp || facing > units.FacingUpLeft {
		return nil
	}
	role := formationFor(u.Unit)
	if role == "" {
		return nil
	}
	banner := u.Unit.GetBanner()
	key := fmt.Sprintf("hd/formation/%s/%d/%d", role, banner, pose)
	frames, ok := cache.Cache[key]
	if !ok {
		if atlas, _ := uploadFormation(role, pose, banner); atlas != nil {
			for direction := units.FacingUp; direction <= units.FacingUpLeft; direction++ {
				frames = append(frames, atlas.SubImage(guardCell(direction)).(*ebiten.Image))
			}
		}
		cache.Cache[key] = frames
	}
	if len(frames) == 0 {
		return nil
	}
	return frames[facing]
}

// The formation is still measured in world units. Anchor the larger texture
// at the same point on the ground before applying the camera and UI scale.
func guardTransform(x, y float64, camera ebiten.GeoM) ebiten.GeoM {
	var geom ebiten.GeoM
	geom.Translate(-guardWidth/2, -guardFoot)
	geom.Scale(1.0/guardDensity, 1.0/guardDensity)
	geom.Translate(x, y)
	geom.Concat(camera)
	return scale.ScaleGeom(geom)
}

func (combat *CombatScreen) drawGuardFormation(screen *ebiten.Image, unit *ArmyUnit, options ebiten.DrawImageOptions, dying colorm.ColorM, enchantment data.UnitEnchantment) bool {
	if unit.Height <= -mergeDepth {
		return true
	}
	pose := combat.guardPose(unit)
	sprite := guardImage(&combat.ImageCache, unit, unit.Facing, pose)
	if sprite == nil {
		return false
	}

	// The legacy selection pulse doubles two RGB channels. The new artwork
	// has bright metal already, so leave headroom for specular highlights.
	soften := func(v float32) float32 {
		if v > 1 {
			return 1 + (v-1)*.28
		}
		return v
	}
	options.ColorScale.SetR(soften(options.ColorScale.R()))
	options.ColorScale.SetG(soften(options.ColorScale.G()))
	// Scale the whole company around the tile origin. Casualties change
	// placement but must never change the relative height of survivors.
	if unit.GetVisibleCount() > 1 {
		var footprint ebiten.GeoM
		size := .63
		if unit.GetVisibleCount() <= 3 {
			size = .80
		}
		footprint.Scale(size, size)
		footprint.Concat(options.GeoM)
		options.GeoM = footprint
	}
	// Offset the two wing beats, keeping the actual strike synchronized.
	var second *ebiten.Image
	if unit.GetVisibleCount() == 2 && rigFor(unit.Unit).cycle == "air" && pose >= 1 && pose <= 6 {
		second = guardImage(&combat.ImageCache, unit, unit.Facing, 1+pose%6)
	}
	drawGuardGroup(screen, unit, sprite, second, options, unit.VisibleFigures(), unit.LostUnits, dying, enchantment, combat.Counter)
	return true
}

type guardInspection struct {
	sprite  *ebiten.Image
	outline image.Rectangle // sprite pixels, relative to the foot anchor
}

func inspectionOutline(sheet *image.NRGBA, cell image.Rectangle) image.Rectangle {
	var box image.Rectangle
	for y := cell.Min.Y; y < cell.Max.Y; y++ {
		row := sheet.Pix[sheet.PixOffset(cell.Min.X, y):]
		for x := range cell.Dx() {
			if row[4*x+3] != 0 {
				box = box.Union(image.Rect(x, y-cell.Min.Y, x+1, y-cell.Min.Y+1))
			}
		}
	}
	return box.Sub(image.Pt(guardWidth/2, guardFoot))
}

func makeGuardInspection(unit *ArmyUnit) guardInspection {
	role := formationFor(unit.Unit)
	if role == "" {
		return guardInspection{}
	}
	atlas, sheet := uploadFormation(role, 0, unit.Unit.GetBanner())
	if atlas == nil {
		return guardInspection{}
	}
	cell := guardCell(units.FacingDownRight)
	return guardInspection{atlas.SubImage(cell).(*ebiten.Image), inspectionOutline(sheet, cell)}
}

// Center the actual silhouettes, including asymmetric wings and the rear
// rank. Keep small companies at native density. This camera is local to the
// card, so damage does not change the battlefield scale.
func inspectionTransform(outline image.Rectangle, count int, enchanted bool) ebiten.GeoM {
	if enchanted {
		// Include the pulsing ring, stroke and motes at each foot.
		outline = outline.Union(image.Rect(-40, -88, 40, 21))
	}
	var box image.Rectangle
	for _, p := range formationPoints(count) {
		box = box.Union(outline.Add(p.Mul(guardDensity)))
	}
	var camera ebiten.GeoM
	const pad = 12
	const span = 36*guardDensity - 2*pad
	k := min(1.0, float64(span)/float64(max(1, box.Dx(), box.Dy())))
	// Keep native-size figures on whole pixels. The unscaled inset spans
	// y=-23..13 around the original anchor.
	camera.Scale(k, k)
	dx := -math.Round(k * float64(box.Min.X+box.Max.X) / 2)
	dy := -math.Round(k * float64(box.Min.Y+box.Max.Y) / 2)
	camera.Translate(dx/guardDensity, dy/guardDensity-5)
	return camera
}

func (preview guardInspection) draw(screen *ebiten.Image, unit *ArmyUnit, options ebiten.DrawImageOptions, counter uint64) {
	x, y := options.GeoM.Apply(0, 0)
	skin.Inset(screen, image.Rect(int(x)-18, int(y)-23, int(x)+18, int(y)+13), false, options.ColorScale.A())
	first := util.First(unit.GetEnchantments(), data.UnitEnchantmentNone)
	n := unit.VisibleFigures()
	fit := inspectionTransform(preview.outline, n, first != data.UnitEnchantmentNone)
	fit.Concat(options.GeoM)
	options.GeoM = fit
	drawGuardGroup(screen, unit, preview.sprite, nil, options, n, 0, colorm.ColorM{}, first, counter)
}

func drawGuardGroup(screen *ebiten.Image, unit *ArmyUnit, sprite, second *ebiten.Image, options ebiten.DrawImageOptions, count, lost int, dying colorm.ColorM, enchantment data.UnitEnchantment, counter uint64) {
	// Only the caller decides whether a unit is visible to this player.
	// Match the classic sleep and partial-visibility cues on the HD sheet.
	hidden, asleep := unit.IsInvisible(), unit.IsAsleep()
	var status colorm.ColorM
	if hidden {
		options.ColorScale.ScaleAlpha(.45)
		enchantment = data.UnitEnchantmentNone
	} else if asleep {
		status.ChangeHSV(0, 0, 1)
		status.Scale(1, 1, 1, float64(options.ColorScale.A()))
	}
	camera := options.GeoM
	options.Filter = ebiten.FilterLinear
	for i, point := range formationPoints(count + lost) {
		if i == 1 && second != nil {
			sprite = second
		}
		frame := sprite
		drop := guardDrop(unit.Height)
		if drop > 0 {
			r := sprite.Bounds()
			r.Max.Y = r.Min.Y + guardFoot - drop
			if r.Empty() {
				continue
			}
			frame = sprite.SubImage(r).(*ebiten.Image)
		}
		options.GeoM = guardTransform(float64(point.X), float64(point.Y)+float64(drop)/guardDensity, camera)
		if i >= count {
			colorm.DrawImage(screen, frame, dying, &colorm.DrawImageOptions{GeoM: options.GeoM, Filter: ebiten.FilterLinear})
			continue
		}
		if enchantment != data.UnitEnchantmentNone && drop == 0 {
			drawEnchantedFeet(screen, options, enchantment, counter)
		}
		if asleep && !hidden {
			colorm.DrawImage(screen, frame, status, &colorm.DrawImageOptions{GeoM: options.GeoM, Filter: ebiten.FilterLinear})
		} else {
			screen.DrawImage(frame, &options)
		}
	}
}

// Merging descends 15 game steps. Summoning starts three steps lower.
// Keep the top part of the model at its natural scale, moving the cut
// edge along the ground and never sampling outside this direction's cell.
const mergeDepth = 15

func guardDrop(height int) int {
	return min(mergeDepth, max(0, -height)) * guardFoot / mergeDepth
}

// Model selection and the Blender batch use exactly the same identity table.
// The two resource files have independent indexes. Custom names, banners,
// transformed heroes and experience levels do not change a model.
//
//go:embed hdart/roster.tsv
var rigList string

type rigID struct {
	file  string
	index int
}
type figureRig struct{ name, cycle string }

var rigs = func() map[rigID]figureRig {
	result := make(map[rigID]figureRig)
	for i, row := range strings.Split(strings.TrimSpace(rigList), "\n") {
		if i == 0 {
			continue
		}
		col := strings.Split(row, "\t")
		if len(col) != 7 {
			panic("invalid HD formation row " + row)
		}
		n, err := strconv.Atoi(col[1])
		k := rigID{col[0], n}
		if err != nil || n < 0 || result[k].name != "" || col[4] == "" {
			panic("invalid or duplicate HD formation " + row)
		}
		result[k] = figureRig{col[4], col[6]}
	}
	return result
}()

func rigFor(u units.StackUnit) figureRig {
	return rigs[rigID{u.GetLbxFile(), u.GetLbxIndex()}]
}

func formationFor(u units.StackUnit) string { return rigFor(u).name }

// Each point is a foot position inside the tile, back rank first for
// painter ordering. Spread large mounts and paired creatures symmetrically.
func formationPoints(count int) []image.Point {
	switch count {
	case 2:
		return []image.Point{{-7, -1}, {7, 1}}
	case 3:
		return []image.Point{{0, -5}, {-8, 1}, {8, 1}}
	case 4:
		return []image.Point{{0, -6}, {-10, 0}, {10, 0}, {0, 5}}
	case 5:
		return []image.Point{{-5, -4}, {5, -4}, {-11, 0}, {11, 0}, {0, 5}}
	case 6:
		return []image.Point{{-4, -5}, {4, -5}, {-10, 0}, {10, 0}, {-4, 5}, {4, 5}}
	case 7:
		return []image.Point{{-4, -5}, {4, -5}, {-10, 0}, {0, 0}, {10, 0}, {-4, 5}, {4, 5}}
	case 8:
		return []image.Point{{0, -7}, {-6, -4}, {6, -4}, {-11, 0}, {11, 0}, {-6, 4}, {6, 4}, {0, 7}}
	}
	return unitview.CombatPoints(count)
}

// A one-texel outline on a transparent 3D render produced intermittent
// specks on feather tips and shadows. Anchor the effect to the foot plane.
func drawEnchantedFeet(dst *ebiten.Image, opt ebiten.DrawImageOptions, e data.UnitEnchantment, tick uint64) {
	m := opt.GeoM
	cx, cy := m.Apply(guardWidth/2, guardFoot)
	dx, dy := m.Apply(guardWidth/2+guardDensity, guardFoot)
	k := math.Hypot(dx-cx, dy-cy)
	c := color.NRGBAModel.Convert(e.Color()).(color.NRGBA)
	c.R, c.G, c.B = max(88, c.R), max(88, c.G), max(88, c.B)
	t := float64(tick) * .042
	var ring vector.Path
	for i := range 41 {
		theta := float64(i) * math.Pi / 20
		x, y := float32(cx+4.87*k*math.Cos(theta)), float32(cy+2.16*k*math.Sin(theta))
		if i == 0 {
			ring.MoveTo(x, y)
		} else {
			ring.LineTo(x, y)
		}
	}
	for i, alpha := range []float32{.23, .86} {
		c.A = uint8(alpha * opt.ColorScale.A() * 255)
		op := vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(c)
		vector.StrokePath(dst, &ring, &vector.StrokeOptions{Width: float32(k) * []float32{1.28, .36}[i]}, &op)
	}
	for j := range 5 {
		theta := float64(j)*2.4 + t
		phase := math.Mod(float64(j)*.2+t*.35, 1)
		c.A = uint8(245 * opt.ColorScale.A() * float32(math.Sin(math.Pi*phase)))
		vector.FillCircle(dst, float32(cx+4.8*k*math.Cos(theta)), float32(cy+(2.16*math.Sin(theta)-10*phase)*k), float32(.24*k), c, true)
	}
}

// Never swap in a low-resolution formation if a mod ships damaged sheets.
func (combat *CombatScreen) drawReservePortrait(screen *ebiten.Image, u *ArmyUnit, opt ebiten.DrawImageOptions) {
	pic := skin.UnitPortrait(u.Unit)
	if pic == nil {
		return
	}
	geom := opt.GeoM
	opt.GeoM.Reset()
	opt.GeoM.Scale(15/float64(pic.Bounds().Dx()), 15/float64(pic.Bounds().Dy()))
	opt.GeoM.Translate(-7.5, -13)
	opt.GeoM.Concat(geom)
	opt.GeoM = scale.ScaleGeom(opt.GeoM)
	if u.IsInvisible() {
		opt.ColorScale.ScaleAlpha(.45)
	}
	opt.Filter = ebiten.FilterLinear
	screen.DrawImage(pic, &opt)
}
