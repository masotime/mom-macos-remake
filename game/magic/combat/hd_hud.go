package combat

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/game/magic/unitview"
	"github.com/kazzmir/master-of-magic/lib/font"
)

var (
	hudGold  = color.RGBA{239, 197, 117, 255}
	hudBrass = color.RGBA{153, 114, 54, 255}
	hudIvory = color.RGBA{255, 237, 197, 255}
	hudMint  = color.RGBA{164, 213, 195, 255}
	hudDark  = color.RGBA{7, 20, 24, 255}
)

func hudFill(dst *ebiten.Image, r image.Rectangle, tint color.Color) {
	vector.FillRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), tint, false)
}

func hudBorder(dst *ebiten.Image, r image.Rectangle, tint color.Color, width float32) {
	vector.StrokeRect(dst, float32(r.Min.X)+width/2, float32(r.Min.Y)+width/2, float32(r.Dx())-width, float32(r.Dy())-width, width, tint, false)
}

func hudImage(dst, src *ebiten.Image, r image.Rectangle) {
	op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(float64(r.Dx())/float64(src.Bounds().Dx()), float64(r.Dy())/float64(src.Bounds().Dy()))
	op.GeoM.Translate(float64(r.Min.X), float64(r.Min.Y))
	dst.DrawImage(src, &op)
}

func hudLabel(dst *ebiten.Image, s string, x, y, size, width int, ink color.Color) {
	if s == "" {
		return
	}
	face := &text.GoTextFace{Source: font.Alegreya(), Size: float64(size)}
	face.SetVariation(text.MustParseTag("wght"), 600)
	w, h := text.Measure(s, face, 0)
	k := math.Min(1, float64(width)/math.Max(1, w))
	var op text.DrawOptions
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(math.Round(float64(x)-w*k/2), math.Round(float64(y)-h*k/2)+2)
	op.ColorScale.ScaleWithColor(color.Black)
	text.Draw(dst, s, face, &op)
	op.GeoM.Translate(0, -2)
	op.ColorScale.Reset()
	op.ColorScale.ScaleWithColor(ink)
	text.Draw(dst, s, face, &op)
}

func drawHDAuto(dst *ebiten.Image) {
	box := image.Rect(1010, 1181, 1371, 1383)
	hudFill(dst, box, color.RGBA{19, 57, 61, 255})
	hudBorder(dst, box, hudGold, 2)
	hudBorder(dst, box.Inset(6), hudDark, 2)
	hudLabel(dst, "Auto combat", 1191, 1221, 41, 324, hudGold)
	hudFill(dst, image.Rect(1055, 1256, 1327, 1258), hudBrass)
	hudLabel(dst, "Click or press Esc", 1191, 1292, 36, 324, hudIvory)
	hudLabel(dst, "to take over", 1191, 1340, 36, 324, hudIvory)
}

// Keep all six original hitboxes. The single-step Auto command is available
// via the game's existing keyboard modifier and gets its own visual state.
func (combat *CombatScreen) drawHDCommand(dst *ebiten.Image, rect image.Rectangle, name string, pressed, spent, disabled bool) {
	r := scale.ScaleRect(rect)
	lit := image.Pt(inputmanager.MousePosition()).In(r)
	bg, border, ink := color.RGBA{19, 47, 51, 255}, hudBrass, hudIvory
	if name == "Done" {
		bg, border = color.RGBA{31, 78, 76, 255}, hudGold
	}
	if name == "Auto" && combat.ExtraControl {
		name, bg = "One step", color.RGBA{26, 52, 98, 255}
	}
	if lit {
		bg, border = color.RGBA{44, 102, 95, 255}, hudIvory
	}
	if pressed {
		bg, ink = hudDark, hudGold
	}
	if spent {
		name = "Cast used"
	}
	if disabled {
		bg, border, ink = hudDark, color.RGBA{83, 86, 69, 255}, color.RGBA{115, 129, 125, 255}
	}
	r = r.Inset(3)
	hudFill(dst, r, bg)
	hudBorder(dst, r, border, 2)
	hudBorder(dst, r.Inset(5), color.RGBA{0, 0, 0, 100}, 2)
	hudLabel(dst, name, r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2, 36, r.Dx()-24, ink)
}

// The two banner panels double as spell-targeting prompts. Leave the
// appropriate side empty for the spell selector, which draws above this bar.
func (combat *CombatScreen) drawHDArmy(dst *ebiten.Image, player ArmyPlayer, army *Army, defending, active bool) {
	if army.Player == player && (combat.DoSelectTile || combat.DoSelectUnit) {
		return
	}
	wizard := army.Player.GetWizard()
	title, x, crest := "Attacker", 1900, 2134
	if defending {
		title, x, crest = "Defender", 340, 106
	}
	tint := hudIvory
	if active {
		title += "   ·   Active"
		tint = hudGold
	}

	// A hanging pennant in the exact unit dye, with a matching outer trim.
	for _, inset := range []int{0, 4} {
		pigment := hudBrass
		if active {
			pigment = hudGold
		}
		if inset > 0 {
			pigment = unitview.BannerCloth(wizard.Banner)
		}
		var path vector.Path
		path.MoveTo(float32(crest-64+inset), 1160)
		path.LineTo(float32(crest+64-inset), 1160)
		path.LineTo(float32(crest+64-inset), 1330-float32(inset))
		path.LineTo(float32(crest), 1365-float32(inset))
		path.LineTo(float32(crest-64+inset), 1330-float32(inset))
		path.Close()
		op := vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(pigment)
		vector.FillPath(dst, &path, nil, &op)
	}
	hudImage(dst, skin.Emblem(0), image.Rect(crest-54, 1202, crest+54, 1310))
	y, iconY, size := 1267, 1291, 54
	if len(army.Enchantments) > 0 {
		y -= 44
	}
	if place := combat.Model.Zone.Location(); defending && place != "" {
		y -= 22
		if len(army.Enchantments) > 0 {
			y, iconY, size = 1222, 1312, 43
		}
		hudLabel(dst, place, x, y+67, 34, 330, hudIvory)
	}
	hudLabel(dst, title, x, y-30, 33, 316, hudMint)
	hudLabel(dst, wizard.Name, x, y+20, size, 330, tint)
	if n := len(army.Enchantments); n > 0 {
		// Preserve every enchantment icon even if the list is unusually long.
		side := min(1370-iconY, 340/n)
		left := x - side*n/2
		for i, spell := range army.Enchantments {
			hudImage(dst, skin.Symbol(spell.Name()), image.Rect(left+i*side, iconY, left+(i+1)*side, iconY+side))
		}
	}
}

func (u *ArmyUnit) orderLabel() string {
	if u.Model.GetArmyForTeam(u.controller()).Player.IsHuman() {
		return "Your orders"
	}
	return "Their orders"
}

func (combat *CombatScreen) drawHDSelected(dst *ebiten.Image, u *ArmyUnit) {
	if u == nil || !combat.IsUnitVisible(u) {
		return
	}
	portrait := skin.UnitPortrait(u.Unit)
	box := image.Rect(580, 1188, 732, 1340)
	hudFill(dst, box, hudDark)
	if portrait != nil {
		hudImage(dst, portrait, box)
	}
	skin.DrawRank(dst, box.Min.X+10, box.Min.Y+10, 24, u.GetExperienceData().ToInt(), 1)
	badge := hudChargeBadge(u)
	if u.controller() != u.Team {
		badge = u.orderLabel()
	}
	if badge != "" {
		hudFill(dst, image.Rect(box.Min.X, box.Max.Y-41, box.Max.X, box.Max.Y), hudDark)
		hudLabel(dst, badge, box.Min.X+box.Dx()/2, box.Max.Y-23, 27, box.Dx()-13, hudGold)
	}
	hudBorder(dst, box, unitview.BannerCloth(u.Unit.GetBanner()), 5)
	hudBorder(dst, box.Inset(-2), hudBrass, 2)
	hudLabel(dst, units.DisplayName(u.Unit), 865, 1198, 41, 235, hudGold)
	ranged, supply := hudRanged(u)
	attackY, moveY := 1252, 1307
	if supply != "" {
		attackY, moveY = 1241, 1322
		tint := hudMint
		if ranged && !u.CanRangeAttack() {
			tint = hudGold
		}
		hudLabel(dst, supply, 865, 1280, 31, 233, tint)
	}
	hudLabel(dst, hudAttack(u, ranged), 865, attackY, 33, 233, hudIvory)
	movement, icon := unitview.Movement(u.IsFlying(), u.Unit.IsSailing(), u.IsSwimmer())
	hudImage(dst, icon, image.Rect(773, moveY-21, 815, moveY+21))
	hudLabel(dst, fmt.Sprintf("%s  %g", movement, u.MovesLeft.ToFloat()), 903, moveY, 33, 150, hudMint)

	hudHealth(dst, u, image.Rect(580, 1358, 887, 1372))
}

// Keep the strength visible on the last shot. Magic attacks spend three
// points of unit casting skill first, then draw on any ordinary ammunition.
func hudRanged(u *ArmyUnit) (bool, string) {
	kind := u.GetRangedAttackDamageType()
	ranged := kind == units.DamageRangedMagical || kind == units.DamageRangedPhysical || kind == units.DamageRangedBoulder
	supply := ""
	if n := u.Unit.GetRangedAttacks(); n > 0 || u.GetRangedAttacks() > 0 {
		supply = fmt.Sprintf("Ammo  %d/%d", u.GetRangedAttacks(), max(n, u.GetRangedAttacks()))
	}
	if skill := u.GetCastingSkill(); skill > 0 || u.Unit.GetCastingSkill() > 0 {
		if supply != "" {
			supply += "  ·  "
		}
		supply += fmt.Sprintf("MP  %d", int(skill))
	}
	return ranged, supply
}

func hudChargeBadge(u *ArmyUnit) string {
	if len(u.SpellCharges) == 0 {
		return ""
	}
	total := 0
	for _, n := range u.SpellCharges {
		total += n
	}
	if total == 1 {
		return "1 charge"
	}
	return fmt.Sprintf("%d charges", total)
}

func hudCharges(u *ArmyUnit) []string {
	var lines []string
	for spell, n := range u.SpellCharges {
		lines = append(lines, fmt.Sprintf("%s  ×%d", spell.Name, n))
	}
	slices.Sort(lines)
	return lines
}

func hudAttack(u *ArmyUnit, ranged bool) string {
	melee := fmt.Sprintf("Melee  %d", u.GetMeleeAttackPower())
	if ranged {
		kind := "Shot"
		switch u.Unit.GetRangedAttackDamageType() {
		case units.DamageRangedMagical:
			kind = "Magic"
		case units.DamageRangedBoulder:
			kind = "Boulder"
		}
		melee += fmt.Sprintf("  ·  %s  %d", kind, u.GetRangedAttackPower())
	} else if u.gaze() {
		_, power := u.shortRange()
		melee += fmt.Sprintf("  ·  Gaze  %d", power)
	}
	return melee
}

func hudHealth(dst *ebiten.Image, u *ArmyUnit, bar image.Rectangle) {
	right := bar.Max.X
	maximum := max(1, u.GetMaxHealth())
	life := min(maximum, max(0, u.GetHealth()))
	health := skin.HealthColor(life, maximum)
	hudFill(dst, bar, hudDark)
	hudBorder(dst, bar.Inset(-2), hudBrass, 2)
	bar.Max.X = bar.Min.X + skin.HealthWidth(bar.Dx(), life, maximum)
	hudFill(dst, bar, health)
	hudLabel(dst, fmt.Sprintf("%d/%d", life, maximum), right+54, bar.Min.Y+3, 29, 86, hudIvory)
}

func fieldResult(state CombatState) string {
	switch state {
	case CombatStateStalemate:
		return "Stalemate"
	case CombatStateAttackerWin:
		return "Attackers won"
	case CombatStateDefenderWin:
		return "Defenders won"
	case CombatStateAttackerFlee:
		return "Attackers retreated"
	case CombatStateDefenderFlee:
		return "Defenders retreated"
	case CombatStateMutualLoss:
		return "Both armies lost"
	}
	return ""
}

// The whole region occupied by the painted command bar excludes tile input,
// including during direct control of a Magic Vortex.
const hdBarTop = 164

// Measurements are relative to the 2240×1400 tactical viewport. This keeps
// the map and spell hit tests on the original 320×200 layout at scale 7.
func (combat *CombatScreen) drawHDBar(dst *ebiten.Image, player ArmyPlayer) {
	bar := image.Rect(0, scale.Scale(hdBarTop), 2240, 1400)
	hudImage(dst, skin.Leather().SubImage(image.Rect(25, 630, 995, 735)).(*ebiten.Image), bar)
	hudBorder(dst, bar, hudBrass, 4)
	hudBorder(dst, bar.Inset(9), hudBrass, 1)
	if state := combat.Model.FinishState; state != CombatStateRunning {
		combat.drawHDArmy(dst, player, combat.Model.DefendingArmy, true, false)
		combat.drawHDArmy(dst, player, combat.Model.AttackingArmy, false, false)
		round := min(MAX_TURNS, max(1, combat.Model.CurrentTurn))
		hudLabel(dst, fmt.Sprintf("Final round  %d / %d", round, MAX_TURNS), 1120, 1235, 38, 920, hudMint)
		hudLabel(dst, fieldResult(state), 1120, 1304, 52, 920, hudGold)
		return
	}
	if combat.directingVortex {
		defender, attacker := combat.Model.DefendingArmy, combat.Model.AttackingArmy
		combat.drawHDArmy(dst, player, defender, true, player == defender.Player)
		combat.drawHDArmy(dst, player, attacker, false, player == attacker.Player)
		hudLabel(dst, "Direct Magic Vortex", 1120, 1212, 47, 1020, hudGold)
		hudLabel(dst, "Choose a highlighted tile", 1120, 1276, 41, 1020, hudIvory)
		hudLabel(dst, "The vortex and its lightning can hit either army.", 1120, 1337, 33, 1020, hudMint)
		return
	}
	for _, x := range []int{548, 994, 1387, 1692} {
		hudFill(dst, image.Rect(x, 1186, x+2, 1364), hudBrass)
	}
	combat.drawHDArmy(dst, player, combat.Model.DefendingArmy, true, combat.IsDefenderTurn())
	combat.drawHDArmy(dst, player, combat.Model.AttackingArmy, false, combat.IsAttackerTurn())
	combat.drawHDSelected(dst, combat.Model.SelectedUnit)
	army := combat.Model.GetHumanArmy()
	round := min(MAX_TURNS, max(1, combat.Model.CurrentTurn))
	hudLabel(dst, fmt.Sprintf("Round  %d / %d", round, MAX_TURNS), 1540, 1197, 33, 250, hudMint)
	for i, stat := range []struct {
		name  string
		icon  int
		value string
	}{
		{"Skill", 1, fmt.Sprint(army.ManaPool)},
		{"Mana", 8, fmt.Sprint(army.Player.GetMana())},
		{"Range", 6, fmt.Sprintf("%g×", army.Range.ToFloat())},
	} {
		y := 1247 + 52*i
		hudImage(dst, skin.Emblem(stat.icon), image.Rect(1411, y-25, 1461, y+25))
		hudLabel(dst, stat.name, 1523, y, 34, 108, hudIvory)
		hudLabel(dst, stat.value, 1630, y, 34, 96, hudGold)
	}
}

func hudRank(u *ArmyUnit) string {
	if unitview.HasRank(u) {
		return u.GetExperienceData().Name()
	}
	if realm := u.GetRealm().String(); realm != "" {
		return realm + "  ·  Fantastic"
	}
	return "Fantastic"
}

// Retain the medals even when a status replaces the rank label.
func drawHDUnitInfo(dst *ebiten.Image, u *ArmyUnit) {
	charges := hudCharges(u)
	extra := 44 * len(charges)
	box := image.Rect(1755, 20, 2220, 329+extra)
	hudFill(dst, box, color.RGBA{4, 18, 22, 227})
	hudBorder(dst, box, hudBrass, 3)
	hudFill(dst, image.Rect(1761, 26, 1770, 323+extra), unitview.BannerCloth(u.Unit.GetBanner()))
	rank := u.GetExperienceData().ToInt()
	if rank > 0 {
		skin.DrawRank(dst, 1791, 42, 27, rank, 1)
		hudLabel(dst, units.DisplayName(u.Unit), 2033, 56, 42, 300, hudGold)
	} else {
		hudLabel(dst, units.DisplayName(u.Unit), 1990, 56, 42, 405, hudGold)
	}
	if status := statusLine(u, 1); status != "" {
		hudLabel(dst, status, 1990, 99, 32, 396, hudGold)
	} else {
		hudLabel(dst, hudRank(u), 1990, 99, 32, 396, hudMint)
	}
	withRanged, supply := hudRanged(u)
	hudLabel(dst, hudAttack(u, withRanged), 1990, 149, 34, 395, hudIvory)
	hudLabel(dst, fmt.Sprintf("Defense  %d   ·   Resistance  %d", u.GetDefense(), u.GetResistance()), 1990, 193, 34, 395, hudIvory)
	movement, _ := unitview.Movement(u.IsFlying(), u.Unit.IsSailing(), u.IsSwimmer())
	detail := fmt.Sprintf("%s  %g left", movement, u.MovesLeft.ToFloat())
	if label := u.orderHint(); label != "" {
		detail = label
	}
	if supply != "" {
		detail += "   ·   " + supply
	}
	hudLabel(dst, detail, 1990, 237, 34, 395, hudMint)
	for row, line := range charges {
		hudLabel(dst, line, 1990, 281+44*row, 34, 395, hudGold)
	}
	hudHealth(dst, u, image.Rect(1792, 282+extra, 2097, 296+extra))
}

// Draw under the troops so a potential target remains readable.
func (combat *CombatScreen) drawHDVortexTargets(dst *ebiten.Image, camera ebiten.GeoM) {
	for _, v := range combat.Model.MagicVortexes {
		if !v.Selected {
			continue
		}
		for y := v.Y - 1; y <= v.Y+1; y++ {
			for x := v.X - 1; x <= v.X+1; x++ {
				if combat.Model.vortexStepAllowed(v, x, y) {
					hover := combat.MouseState == CombatMoveOk && combat.MouseTileX == x && combat.MouseTileY == y
					combat.drawHDHighlight(dst, camera, x, y, hover)
				}
			}
		}
	}
}

// Project the exact four corners used for picking. A dark keyline keeps the
// gold selection and the mint pointer readable over both grass and snow.
func (combat *CombatScreen) drawHDHighlight(dst *ebiten.Image, camera ebiten.GeoM, x, y int, selected bool) {
	if !combat.Model.IsInsideMap(x, y) {
		return
	}
	ink := color.NRGBA{111, 252, 230, 43}
	if selected {
		ink = color.NRGBA{255, 214, 100, 78}
	}
	combat.highlightCell(dst, camera, x, y, ink)
}

func (combat *CombatScreen) highlightCell(dst *ebiten.Image, camera ebiten.GeoM, x, y int, ink color.NRGBA) {
	matrix := scale.ScaleGeom(camera)
	var path vector.Path
	corner := func(dx, dy float64) (float32, float32) {
		px, py := matrix.Apply(float64(x)+dx, float64(y)+dy)
		return float32(px), float32(py)
	}
	path.MoveTo(corner(-.5, -.5))
	path.LineTo(corner(.5, -.5))
	path.LineTo(corner(.5, .5))
	path.LineTo(corner(-.5, .5))
	path.Close()
	ink.A += uint8(16 * (1 + math.Sin(float64(combat.Counter)/12)))
	options := vector.DrawPathOptions{AntiAlias: true}
	options.ColorScale.ScaleWithColor(ink)
	vector.FillPath(dst, &path, nil, &options)
	options.ColorScale.Reset()
	options.ColorScale.ScaleWithColor(color.NRGBA{8, 28, 23, 147})
	vector.StrokePath(dst, &path, &vector.StrokeOptions{Width: 6}, &options)
	options.ColorScale.Reset()
	ink.A = 245
	options.ColorScale.ScaleWithColor(ink)
	vector.StrokePath(dst, &path, &vector.StrokeOptions{Width: 3}, &options)
}

// Keep the game's tint for the part of the path beyond the current turn.
func drawHDPathStep(dst *ebiten.Image, size image.Point, options ebiten.DrawImageOptions) {
	boot := skin.Emblem(10)
	var geom ebiten.GeoM
	geom.Scale(float64(size.X)/float64(boot.Bounds().Dx()), float64(size.Y)/float64(boot.Bounds().Dy()))
	geom.Concat(options.GeoM)
	options.GeoM = scale.ScaleGeom(geom)
	options.Filter = ebiten.FilterLinear
	dst.DrawImage(boot, &options)
}

// Read the combat cursor after the existing target predicate has run.
// Never disclose an invisible unit through the rejection message.
// A legal target may be very well protected. Do not roll damage in Draw or
// reveal enemies through fog when updating the targeting prompt.
func spellDefenseHint(spell string, u *ArmyUnit) string {
	switch spell {
	case "Shatter", "Warp Creature":
		if u.IsMagicImmune(data.ChaosMagic) || u.HasAbility(data.AbilityCharmed) {
			return "Immune · no effect"
		}
	case "Banish", "Dispel Evil":
		if u.HasEnchantment(data.UnitEnchantmentSpellLock) {
			return "Blocked by Spell Lock"
		}
	case "Life Drain":
		if u.HasEnchantment(data.UnitEnchantmentRighteousness) {
			return "Righteousness · no drain"
		}
	}
	switch spell {
	case "Banish", "Dispel Evil", "Life Drain":
		if u.HasAbility(data.AbilityMagicImmunity) || u.HasAbility(data.AbilityCharmed) {
			return "Immune · no damage"
		}
		return ""
	}
	i, ok := directSpells[spell]
	if !ok {
		return ""
	}
	if u.IsMagicImmune(i.realm) {
		return "Immune · no damage"
	}
	if i.doom || u.IsAsleep() {
		return ""
	}
	var defense string
	switch {
	case i.kind == units.DamageCold && u.HasAbility(data.AbilityColdImmunity):
		defense = "Cold"
	case i.kind == units.DamageFire && u.HasAbility(data.AbilityFireImmunity):
		defense = "Fire"
	case i.illusion && u.HasAbility(data.AbilityIllusionsImmunity):
		defense = "Illusions"
	default:
		return ""
	}
	dice := defenseDice(u, i.kind, DamageSourceSpell, i.modifiers())
	if dice <= 0 {
		return ""
	}
	return fmt.Sprintf("%s · %d defense dice", defense, dice)
}

func revivalName(u *ArmyUnit) string {
	name := units.DisplayName(u.Unit)
	if u.GetRace() == data.RaceFantastic {
		return name
	}
	return fmt.Sprintf("%s  ·  %d XP", name, u.GetExperience())
}

func revivalSummary(u *ArmyUnit) string {
	// Removing Heroism or Lion Heart can change HP per figure. Display
	// the rule applied after the spells come off, never the old HP.
	detail := "Half HP, rounded up"
	if n := u.GetCount(); n > 1 {
		detail = fmt.Sprintf("%d of %d figures", n/2, n)
	}
	var lost []string
	for _, e := range u.Unit.GetUpkeepEnchantments() {
		lost = append(lost, e.Name())
	}
	switch {
	case len(lost) > 2:
		return fmt.Sprintf("%s  ·  Will lose %d unit spells", detail, len(lost))
	case len(lost) > 0:
		return detail + "  ·  Will lose " + strings.Join(lost, ", ")
	}
	return detail
}

func drawRevivalPreview(dst *ebiten.Image, u *ArmyUnit) {
	r := image.Rect(61, 4, 259, 29)
	// Leave every legal placement visible, even after panning.
	if _, y := inputmanager.MousePosition(); y < scale.Scale(34) {
		r = r.Add(image.Pt(0, 132))
	}
	skin.Inset(dst, r, false, 1)
	skin.Icon(dst, skin.UnitPortrait(u.Unit), r.Min.X+3, r.Min.Y+2, 21, 1)
	skin.Center(dst, revivalName(u), image.Rect(r.Min.X+26, r.Min.Y+1, r.Max.X-3, r.Min.Y+13), 9, skin.Gold, 1)
	skin.Center(dst, revivalSummary(u), image.Rect(r.Min.X+26, r.Min.Y+13, r.Max.X-3, r.Max.Y-2), 7, skin.Cream, 1)
}

func (indicator DamageIndicator) numberPosition(tx, ty float64) (float64, float64) {
	return tx + float64(indicator.Offset), ty - 12 - float64(indicator.Count)/5
}

// A successful save can coincide with a damaging strike. Reserve the
// floating numbers first, regardless of the order the cues were added.
func damageBoxes(indicators []DamageIndicator, tilePosition func(float64, float64) (float64, float64)) []image.Rectangle {
	var boxes []image.Rectangle
	if slices.ContainsFunc(indicators, func(i DamageIndicator) bool { return i.Caption != "" }) {
		for _, i := range indicators {
			if i.Caption != "" {
				continue
			}
			x, y := i.numberPosition(tilePosition(float64(i.X), float64(i.Y)))
			boxes = append(boxes, image.Rect(-8, -1, 8, 8).Add(image.Pt(int(math.Round(x)), int(math.Round(y)))))
		}
	}
	return boxes
}

// Neighbouring rows are only half a caption apart in the isometric view.
// Stay over the original tile and use the nearest free vertical space.
func outcomeBox(tx, ty float64, indicator DamageIndicator, taken []image.Rectangle) image.Rectangle {
	half := 21
	if strings.HasPrefix(indicator.Caption, "+") {
		half = 13
	} else if strings.HasSuffix(indicator.Caption, " resisted") {
		half = min(34, max(half, (skin.LabelWidth(indicator.Caption, 5.8)+5)/2))
	}
	x := max(half+1, min(319-half, int(math.Round(tx))))
	y := max(6, min(159, int(math.Round(ty))-16-indicator.Count/6))
	base := image.Rect(x-half, y-5, x+half, y+5)
	for dy := 0; dy < 154; dy++ {
		for _, delta := range []int{-dy, dy} {
			if y+delta < 6 || y+delta > 159 {
				continue
			}
			box := base.Add(image.Pt(0, delta))
			if !slices.ContainsFunc(taken, box.Inset(-1).Overlaps) {
				return box
			}
		}
	}
	return base
}

func drawOutcome(dst *ebiten.Image, box image.Rectangle, indicator DamageIndicator) {
	alpha := min(float32(1), float32(indicator.Life)/16)
	skin.Inset(dst, box, false, alpha)
	ink := skin.Gold
	if strings.HasPrefix(indicator.Caption, "+") {
		ink = skin.Positive
	}
	box.Min.X += 2
	box.Max.X -= 2
	skin.Center(dst, indicator.Caption, box, 7.3, ink, alpha)
}

func (combat *CombatScreen) cracksCallHint(x, y int) string {
	u := combat.Model.GetUnit(x, y)
	if u == nil || !combat.IsUnitVisible(u) {
		return ""
	}
	if immunity := u.cracksCallImmunity(); immunity != "" {
		if combat.Model.ContainsWall(x, y) {
			return "Wall only · " + immunity
		}
		return immunity + " · no effect"
	}
	if combat.Model.ContainsWall(x, y) {
		return "Wall falls · 1 in 4 for unit"
	}
	return "1 in 4 chance to destroy"
}

func (combat *CombatScreen) drawHDTarget(dst *ebiten.Image, x int, spell string, caster, target Team, tile, available bool) {
	name, hint := image.Rect(x, 166, x+65, 175), image.Rect(x, 175, x+65, 182)
	message, ink := "Choose a unit", skin.Cream
	switch {
	case tile:
		message = "Choose a tile"
	case target == caster:
		message = "Choose a friendly unit"
	case target != TeamEither:
		message = "Choose an enemy"
	}
	if !available {
		message, ink = "No valid target", skin.Negative
	} else if combat.MouseState == CombatNotOk {
		if tile {
			message, ink = "Invalid location", skin.Negative
		} else if u := combat.Model.HighlightedUnit; u != nil && combat.IsUnitVisible(u) {
			message, ink = "Cannot target "+units.DisplayName(u.Unit), skin.Negative
			switch {
			case (spell == "Shatter" || spell == "Possession") && u.hasFantasticRace():
				message = "Normal units only"
			case spell == "Shatter" && u.HasCurse(data.UnitCurseShatter):
				message = "Already shattered"
			case spell == "Warp Wood" && u.GetRangedAttackDamageType() == units.DamageRangedPhysical && u.GetRangedAttacks() == 0:
				message = "No ammunition left"
			}
		}
	} else if tile && spell == "Cracks Call" && combat.MouseState == CombatCast {
		if warning := combat.cracksCallHint(combat.MouseTileX, combat.MouseTileY); warning != "" {
			message, ink = warning, skin.Gold
		}
	} else if u := combat.Model.HighlightedUnit; !tile && combat.MouseState == CombatCast && u != nil && combat.IsUnitVisible(u) {
		if warning := spellDefenseHint(spell, u); warning != "" {
			message, ink = warning, skin.Gold
		}
	}
	skin.Center(dst, spell, name, 8, skin.Gold, 1)
	skin.Center(dst, message, hint, 6.4, ink, 1)
}

// Keep the enchantment flash behind the message and above the play field.
// Commands and health remain readable even at the peak of a Life spell.
func drawCastingRibbon(dst *ebiten.Image, spell, text string, tint color.RGBA) {
	skin.Fill(dst, image.Rect(0, 0, 320, 166), color.NRGBA{tint.R, tint.G, tint.B, tint.A}, .45)
	width := min(262, max(108, 26+len([]rune(text))*5))
	r := image.Rect(160-width/2, 4, 160+(width+1)/2, 22)
	skin.Inset(dst, r, false, 1)
	skin.Icon(dst, skin.Symbol(spell), r.Min.X+3, r.Min.Y+2, 14, 1)
	skin.Center(dst, text, image.Rect(r.Min.X+18, r.Min.Y, r.Max.X-3, r.Max.Y), 9, skin.Gold, 1)
}

// Holding Shift shows the two armies. Summoned units can raise the troop
// count past the normal nine. Both columns use the same row height.
func (combat *CombatScreen) drawHDOverview(dst *ebiten.Image) {
	alpha := float32(combat.ShowInfoLevel) / 100
	m := combat.Model
	columns := [2][]*ArmyUnit{combat.overviewUnits(m.AttackingArmy), combat.overviewUnits(m.DefendingArmy)}
	rows := max(1, len(columns[0]), len(columns[1]))
	step := min(22, 146/rows)
	cols := 1
	if step < 10 {
		cols = 2
		step = max(1, 146/((rows+1)/2))
	}
	skin.Fill(dst, image.Rect(0, 0, 320, 200), color.NRGBA{1, 8, 13, 174}, alpha)
	for j, army := range []*Army{m.AttackingArmy, m.DefendingArmy} {
		x := 8 + 154*j
		panel := image.Rect(x, 5, x+150, 179)
		skin.Cover(dst, skin.Leather(), panel, alpha)
		skin.Outline(dst, panel, skin.Brass, alpha)
		role := []string{"Attacker", "Defender"}[j]
		skin.Text(dst, role, image.Rect(x+5, 10, x+48, 23), 7, skin.Quiet, alpha)
		skin.Center(dst, army.Player.GetWizard().Name, image.Rect(x+49, 8, x+144, 24), 10, skin.Gold, alpha)
		skin.Line(dst, x+4, 25, 142, alpha)
		for i, u := range columns[j] {
			x0, y := x+4+(i%cols)*142/cols, 28+(i/cols)*step
			x1 := x0 + 142/cols - 1
			side := step - 2
			skin.Inset(dst, image.Rect(x0, y, x1, y+step-1), u == m.SelectedUnit, alpha)
			skin.Icon(dst, skin.UnitPortrait(u.Unit), x0+1, y+1, side, alpha)
			if len(u.GetEnchantments()) != 0 {
				skin.Outline(dst, image.Rect(x0+1, y+1, x0+side+1, y+side+1), skin.Gold, alpha)
			}
			left := x0 + side + 3
			hp, maximum := u.GetHealth(), max(1, u.GetMaxHealth())
			w := min(35, (x1-left)*3/10)
			size := min(7., float64(step)*.62)
			skin.Text(dst, units.DisplayName(u.Unit), image.Rect(left, y, x1-w-3, y+step-3), size, skin.Cream, alpha)
			skin.Center(dst, fmt.Sprintf("%d / %d", hp, maximum), image.Rect(x1-w-2, y, x1-2, y+step-3), size*.93, skin.Quiet, alpha)
			c := skin.HealthColor(hp, maximum)
			skin.Fill(dst, image.Rect(left, y+step-3, x1-2, y+step-2), skin.Ink, alpha)
			skin.Fill(dst, image.Rect(left, y+step-3, left+skin.HealthWidth(x1-left-2, hp, maximum), y+step-2), c, alpha)
		}
	}
}
