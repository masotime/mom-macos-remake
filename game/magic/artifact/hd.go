package artifact

import (
	"fmt"
	"image"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
)

// Artwork keeps the actual appearance chosen before the spell was cast.
func Artwork(item Artifact) *ebiten.Image {
	if pic := skin.Relic(item.Image); pic != nil {
		return pic
	}
	return ItemArt(item.Type)
}

func ItemArt(typ ArtifactType) *ebiten.Image {
	if typ < ArtifactTypeSword || typ > ArtifactTypePlate {
		return skin.Heirloom(10)
	}
	return skin.Heirloom(int(typ) - 1)
}

// Slot requirements describe what fits here, even if the hero has no gear.
func SlotArt(slot ArtifactSlot) (string, *ebiten.Image) {
	labels := [...]string{"Melee weapon", "Ranged weapon", "Magic weapon", "Any weapon", "Armor", "Jewelry"}
	if slot < 0 || int(slot) >= len(labels) {
		return "Equipment", skin.Heirloom(10)
	}
	return labels[slot], skin.Symbol([...]string{"Sword Slot", "Bow Slot", "Stave Slot", "Stave/Sword Slot", "Armor Slot", "Miscellaneous Slot"}[slot])
}

func powerDescription(p Power) string {
	if e := p.Ability.Enchantment(); e != data.UnitEnchantmentNone {
		name := p.Ability.Name()
		if !strings.EqualFold(name, e.Name()) {
			return fmt.Sprintf("%s, as %s spell", name, strings.ToLower(e.Name()))
		}
		return name
	}
	return powerLabel(p)
}

// The vault and the unit card can use the full canvas for inspection.
func detailBounds(count int) (image.Rectangle, int, int) {
	rows := max(4, min(count, 9))
	columns := max(1, (count+rows-1)/rows)
	height := 46 + rows*14
	width := 224
	if columns > 1 {
		width = 300
	}
	return image.Rect(160-width/2, 100-height/2, 160+width/2, 100+height/2), rows, columns
}

func drawItemDetail(dst *ebiten.Image, item Artifact, a float32) {
	box, rows, columns := detailBounds(len(item.Powers))
	skin.Fill(dst, image.Rect(0, 0, 320, 200), skin.Field, .56*a)
	uilib.DrawHDPanel(dst, box, a)
	top := box.Min.Y
	left := box.Min.X + 9
	portrait := image.Rect(left, top+10, left+61, top+77)
	skin.Inset(dst, portrait, false, a)
	skin.Image(dst, Artwork(item), portrait.Inset(3), a)
	skin.Center(dst, item.Type.Name(), image.Rect(left-3, top+77, left+65, top+92), 9, skin.Gold, a)
	x, right := left+70, box.Max.X-11
	skin.Text(dst, item.Name, image.Rect(x, top+9, right, top+26), 11, skin.Gold, a)
	skin.Line(dst, x, top+28, right-x, a)
	if len(item.Powers) == 0 {
		skin.Text(dst, "No enchantments", image.Rect(x, top+33, right, top+50), 8, skin.Quiet, a)
	}
	width := (right - x) / columns
	for i, p := range item.Powers {
		px, py := x+(i/rows)*width, top+32+(i%rows)*14
		skin.Icon(dst, powerImage(p), px, py, 12, a)
		skin.Text(dst, powerDescription(p), image.Rect(px+16, py, px+width-1, py+12), 8, skin.Cream, a)
	}
	skin.Center(dst, "Click or Esc to return", image.Rect(x, box.Max.Y-14, right, box.Max.Y-5), 6.6, skin.Quiet, a)
}

// DrawHDItem is the more compact panel inside a merchant's offer.
func DrawHDItem(dst *ebiten.Image, box image.Rectangle, item Artifact, a float32) {
	uilib.DrawHDPanel(dst, box, a)
	x, y := box.Min.X+7, box.Min.Y+4
	skin.Icon(dst, Artwork(item), x, y, 19, a)
	skin.Text(dst, item.Name, image.Rect(x+23, y, box.Max.X-7, y+12), 9, skin.Gold, a)
	skin.Text(dst, item.Type.Name(), image.Rect(x+23, y+11, box.Max.X-7, y+19), 6, skin.Quiet, a)
	y += 21
	skin.Line(dst, x, y, box.Dx()-14, a)
	y += 2
	rows := max(1, (box.Max.Y-y-4)/9)
	cols := (len(item.Powers) + rows - 1) / rows
	width := (box.Dx() - 14) / max(1, cols)
	for i, p := range item.Powers {
		name := powerDescription(p)
		px, py := x+(i/rows)*width, y+(i%rows)*9
		skin.Icon(dst, powerImage(p), px, py+1, 7, a)
		skin.Text(dst, name, image.Rect(px+9, py, px+width-1, py+9), 6, skin.Cream, a)
	}
}

// Archive item labels embed the original spelling. Keep the stored keys
// intact and use the book's displayed name everywhere a charge is listed.
func powerLabel(p Power) string {
	if p.Type == PowerTypeSpellCharges && p.Spell.Valid() && p.SpellCharges > 0 {
		if p.SpellCharges == 1 {
			return "1 charge of " + p.Spell.DisplayName()
		}
		return fmt.Sprintf("%d charges of %s", p.SpellCharges, p.Spell.DisplayName())
	}
	return p.Name
}

// Both imported and newly chosen charges show the spell they contain,
// even though the two sources format the number of charges differently.
func powerImage(p Power) *ebiten.Image {
	if p.Type == PowerTypeSpellCharges {
		if p.Spell.Name == "" {
			return skin.Emblem(1)
		}
		return skin.Symbol(p.Spell.Name)
	}
	if isAbilityPowerType(p.Type) && p.Ability.Name() != "" {
		return skin.Symbol(p.Ability.Name())
	}
	return skin.Symbol(p.Name)
}
