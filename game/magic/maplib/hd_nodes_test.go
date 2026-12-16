package maplib

import (
	"image"
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestNodeLightsFollowMeld(t *testing.T) {
	type light struct {
		offset image.Point
		phase  float32
	}
	read := func(n *ExtraMagicNode) []light {
		var result []light
		n.lights(func(p image.Point, phase float32) {
			result = append(result, light{p, phase})
		})
		return result
	}

	// Asymmetric footprint with the source in the middle of the list.
	zone := []image.Point{{-2, 1}, {0, 0}, {0, -2}, {1, 0}}
	n := ExtraMagicNode{Kind: MagicNodeNature, Zone: slices.Clone(zone)}
	wild := read(&n)
	if len(wild) != 1 || wild[0].offset != (image.Point{}) {
		t.Fatalf("wild node exposed its footprint: %v", wild)
	}
	if !n.Meld(nodeOwner(data.BannerPurple), units.MagicSpirit) {
		t.Fatal("could not meld the node")
	}
	lit := read(&n)
	if len(lit) != len(zone) || lit[0] != wild[0] {
		t.Fatalf("source moved or footprint changed on meld: %v", lit)
	}
	seen := make(map[image.Point]bool)
	phases := make(map[float32]bool)
	for _, l := range lit {
		if !slices.Contains(zone, l.offset) || seen[l.offset] || phases[l.phase] {
			t.Fatalf("aura should light each zone tile once with staggered timing: %v", lit)
		}
		seen[l.offset], phases[l.phase] = true, true
	}
	if !slices.Equal(lit, read(&n)) || !slices.Equal(zone, n.Zone) {
		t.Fatal("rendering changed the zone or its animation phases")
	}
	n.Zone = nil
	if got := read(&n); len(got) != 1 || got[0].offset != (image.Point{}) {
		t.Fatal("missing lights at a node with no recorded footprint")
	}
}

func TestNodeLightColors(t *testing.T) {
	// Compare dominant channels so artists can adjust the brightness.
	channels := func(n ExtraMagicNode) [3]bool {
		rgb := n.lightColor()
		return [3]bool{rgb[0] > .5, rgb[1] > .5, rgb[2] > .5}
	}
	for kind, wild := range map[MagicNode][3]bool{
		MagicNodeNature:  {false, true, false},
		MagicNodeSorcery: {false, true, true},
		MagicNodeChaos:   {true, false, false},
	} {
		n := ExtraMagicNode{Kind: kind}
		if channels(n) != wild {
			t.Errorf("wrong realm light for %s: %v", kind.Name(), n.lightColor())
		}
		for banner, want := range map[data.BannerType][3]bool{
			data.BannerGreen:  {false, true, false},
			data.BannerBlue:   {false, false, true},
			data.BannerRed:    {true, false, false},
			data.BannerPurple: {true, false, true},
			data.BannerYellow: {true, true, false},
		} {
			n.MeldingWizard = nodeOwner(banner)
			n.Warped, n.WarpedOwner = false, nil
			plain := n.lightColor()
			n.Warped, n.WarpedOwner = true, nodeOwner(data.BannerGreen)
			if channels(n) != want || n.lightColor() != plain {
				t.Errorf("%s should show its owner's %s banner even when warped, got %v", kind.Name(), banner, n.lightColor())
			}
		}
	}
}
