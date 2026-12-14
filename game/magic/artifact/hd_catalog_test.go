package artifact

import (
	"image"
	"os"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestCatalogBrowsing(t *testing.T) {
	original := sampleSword("Relic", 1)
	original.Cost = 3100
	original.Requirements = []Requirement{{}}
	loaded := CloneArtifact(&original)
	loaded.Powers[0].Name = "Normalized"
	item := CloneArtifact(loaded)
	if prepareCatalogEdit(item, loaded, &original, original.Name, nil) {
		t.Error("browsing writes the normalized copy")
	}
	item.Image++
	if !prepareCatalogEdit(item, loaded, &original, original.Name, nil) ||
		item.Cost != original.Cost || !slices.Equal(item.Powers, original.Powers) ||
		!slices.Equal(item.Requirements, original.Requirements) {
		t.Error("a cosmetic edit changed the design")
	}
	name := itemNameInput(strings.Repeat("É", 26))
	if !utf8.ValidString(name) || utf8.RuneCountInString(name) != 25 {
		t.Errorf("name truncated at a byte boundary: %q", name)
	}
}

func TestHDWorkshop(t *testing.T) {
	path := os.Getenv("MOM_DATA")
	if path == "" {
		t.Skip("set MOM_DATA to the game archives")
	}
	cache := lbx.MakeLbxCache(os.DirFS(path))
	powers, costs, compat, err := ReadPowers(cache)
	if err != nil {
		t.Fatal(err)
	}
	items, err := ReadArtifacts(cache)
	if err != nil {
		t.Fatal(err)
	}
	check := func(p Power) {
		pic := powerImage(p)
		if pic == nil || pic == skin.Badge(skin.Staff) || pic.Bounds().Dx() < 128 {
			t.Errorf("missing artwork for %q (%s)", p.Name, p.Ability.Name())
		}
	}
	for _, p := range powers {
		check(p)
	}
	for _, item := range items {
		for _, p := range item.Powers {
			check(p)
		}
	}
	for kind := ArtifactTypeSword; kind <= ArtifactTypePlate; kind++ {
		for _, mode := range []CreationScreen{CreationEnchantItem, CreationCreateArtifact} {
			available, _ := forgeChoices(powers, costs, mode, spellbook.Spells{})
			layout := attributeLayout(groupPowers(available, compat, kind))
			var boxes []image.Rectangle
			for _, group := range layout {
				for _, box := range group {
					if box.Dy() < 6 || !box.In(image.Rect(10, 55, 176, 171)) {
						t.Errorf("%v attribute bounds %v", kind, box)
					}
					for _, seen := range boxes {
						if box.Overlaps(seen) {
							t.Errorf("%v overlapping attributes", kind)
						}
					}
					boxes = append(boxes, box)
				}
			}
		}
	}
}
