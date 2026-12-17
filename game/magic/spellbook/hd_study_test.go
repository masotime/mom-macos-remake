package spellbook

import (
	"image"
	"math"
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/lib/set"
)

func TestStudySelection(t *testing.T) {
	for i := range 8 {
		box := studyBox(i/4, i%4)
		for _, point := range []image.Point{box.Min, box.Max.Sub(image.Pt(1, 1))} {
			if got := studyIndex(point); got != i {
				t.Fatalf("%v row %d selected %d", point, i, got)
			}
		}
	}
	for _, point := range []image.Point{{1, 40}, {298, 14}, {160, 55}, {205, 69}, {311, 110}, {125, 186}} {
		if studyIndex(point) != -1 {
			t.Fatalf("margin %v selected spell", point)
		}
	}
	pages := make([]Page, 5)
	shown := Spell{Name: "Ice Bolt"}
	learned := Spell{Name: "Disenchant"}
	hidden := Spell{Name: "Call the Void"}
	candidate := Spell{Name: "Nature's Eye"}
	pages[2].Spells.Spells = []Spell{shown, learned, hidden}
	pages[4].Spells.Spells = []Spell{candidate}
	pages[4].IsResearch = true
	known := Spells{Spells: []Spell{shown}}
	for i := -1; i <= 8; i++ {
		sp := studySpell(pages, 2, 3, i, known, learned)
		if i == 0 && sp != shown || i == 1 && sp != learned || (i < 0 || i > 1) && sp.Valid() {
			t.Fatal(i, sp)
		}
	}
	if studySpell(pages, 3, 4, 4, known, learned) != candidate || studySpell(pages, 4, 5, 4, known, learned).Valid() {
		t.Fatal("last spread")
	}
}

func TestExtraPower(t *testing.T) {
	for _, v := range []struct{ pos, width, max, extra int }{{-1, 20, 27, 0}, {0, 20, 27, 0}, {65, 105, 20, 13}, {67, 111, 20, 12}, {19, 20, 27, 27}, {55, 20, 27, 27}, {29, 20, 0, 0}} {
		n := powerAt(v.pos, v.width, v.max)
		if n != v.extra {
			t.Fatal(v, n)
		}
		s := Spell{CastCost: 5, Eligibility: EligibilityBoth}
		for _, world := range []bool{false, true} {
			priced := chargedSpell(s, world, n)
			if n == 0 && priced != s {
				t.Fatal("zero power lost the charge key")
			}
			if priced.SpentAdditionalCost(world) != n || priced.Cost(world) != s.BaseCost(world)+n || s.OverrideCost != 0 {
				t.Fatalf("%v %v", v, priced)
			}
		}
	}
}

func TestCastShelf(t *testing.T) {
	for i, m := range schoolOrder {
		if magicToOrder(m) != i {
			t.Fatalf("%v sorted out of order", m)
		}
	}
	a := Spell{Name: "Web", Index: 3, Magic: data.NatureMagic}
	b := Spell{Name: "Fire Bolt", Index: 7, Magic: data.ChaosMagic}
	c := Spell{Name: "Ice Bolt", Index: 9, Magic: data.SorceryMagic}
	d := Spell{Name: "Earthquake", Index: 11, Magic: data.NatureMagic}
	e := Spell{Name: "Flight", Index: 12, Magic: data.SorceryMagic}
	known := Spells{Spells: []Spell{a, b}}
	charges := map[Spell]int{a: 1, e: 0, d: 4, c: 2}
	on := set.NewSet[data.MagicType]()
	on.InsertMany(data.SorceryMagic, data.NatureMagic)
	for range 100 {
		all := castShelf(known, charges, true)
		if !slices.Equal(all.Spells, []Spell{a, b, c, d}) {
			t.Fatalf("unstable charges %v", all)
		}
		if !slices.Equal(filteredShelf(all, on).Spells, []Spell{a, c, d}) {
			t.Fatal("unstable filters")
		}
		if counts := schoolCounts(all); len(counts) != 3 || counts[a.Magic] != 2 || counts[c.Magic] != 1 {
			t.Fatal("incorrect counts")
		}
		on.Clear()
		if !slices.Equal(filteredShelf(all, on).Spells, []Spell{a, b, c, d}) {
			t.Fatal("unable to clear")
		}
		on.InsertMany(data.NatureMagic, data.SorceryMagic)
	}
	if len(known.Spells) != 2 || charges[d] != 4 {
		t.Fatal("mutated state")
	}
}

type referenceCaster struct{ testCaster }

func (referenceCaster) ComputeEffectiveSpellCost(s Spell, world bool) int { return s.Cost(world) }

func TestReferencePrice(t *testing.T) {
	for _, c := range []struct {
		s             Spell
		skill         int
		price, detail string
	}{
		{Spell{Name: "Enchant Item"}, 10, "Variable", "Depends on powers"},
		{Spell{Name: "Create Artifact"}, 10, "Variable", "Depends on powers"},
		{Spell{CastCost: 10, SpellType: 19, Eligibility: EligibilityCombatOnly}, 0, "10+ MP", "Combat only"},
		{Spell{CastCost: 9, Eligibility: EligibilityBoth}, 10, "Map  45 MP", "Combat  9 MP"},
		{Spell{CastCost: 8, Eligibility: EligibilityBothFriendlyCity}, 10, "Map  40 MP", "City defense  8 MP"},
		{Spell{CastCost: 26, Eligibility: EligibilityOverlandOnly}, 10, "26 MP", "3 turns at current skill"},
		{Spell{CastCost: 25, Eligibility: EligibilityOverlandOnly}, 0, "25 MP", "Needs skill"},
	} {
		if price, detail := referencePrice(c.s, referenceCaster{}, c.skill); price != c.price || detail != c.detail {
			t.Fatalf("%+v gave %q, %q", c, price, detail)
		}
	}
}

func TestInscribedRow(t *testing.T) {
	sp := Spell{Name: "Found spell"}
	pages := []Page{{IsResearch: true, Spells: Spells{Spells: []Spell{sp}}}, {}, {}, {}}
	if left, _ := inscribedRow(pages, sp); left != -1 {
		t.Fatal("revealed a candidate before its section entry")
	}
	for i := range 8 {
		side, row := 2+i/4, i%4
		pages[side].Spells.Spells = make([]Spell, row+1)
		pages[side].Spells.Spells[row] = sp
		left, box := inscribedRow(pages, sp)
		if left != 2 || box != studyBox(i/4, row) {
			t.Fatalf("index %d in %v on %d", i, box, left)
		}
		pages[side].Spells.Spells = nil
	}
}

func TestLeafProfile(t *testing.T) {
	dist := func(a, b leafPoint) float64 { return math.Hypot(math.Hypot(a.x-b.x, a.y-b.y), a.z-b.z) }
	for _, paper := range []image.Rectangle{castPaper, studyPaper} {
		for tick := 0; tick <= 100; tick++ {
			c := curlAt(paper, float64(tick)/100)
			for row := 0; row <= leafRows; row++ {
				v := float64(row) / leafRows
				for col := 0; col <= leafCols; col++ {
					u := float64(col) / leafCols
					p := c.point(u, v)
					x, y := c.project(p)
					if p.z < -1e-6 || x < 0 || x > 320 || y < 0 || y > 200 {
						t.Fatalf("page %v, tick %d: paper outside book at %v, projected %f,%f", paper, tick, p, x, y)
					}
					if col == 0 && (math.Abs(x-c.spine) > 1e-6 || math.Abs(y-(c.top+c.height*v)) > 1e-6) {
						t.Fatal("detached leaf")
					}
					// Orthogonal unit steps remain unit length, including diagonally
					// across the moving crease. Neither text nor paper can stretch.
					const delta = .0001
					du := c.point(u+delta/c.width, v)
					dv := c.point(u, v+delta/c.height)
					if math.Abs(dist(p, du)/delta-1) > 1e-5 || math.Abs(dist(p, dv)/delta-1) > 1e-5 || math.Abs(dist(du, dv)/delta-math.Sqrt2) > 1e-5 {
						t.Fatalf("stretched page at tick %d near %v", tick, p)
					}
					if col == leafCols && (tick == 0 && math.Abs(x-float64(paper.Max.X)) > 1e-6 || tick == 100 && math.Abs(x-float64(paper.Min.X)) > 1e-6 || tick == 50 && p.z < .75*c.width) {
						t.Fatalf("incomplete turn, tick %d tip %+v", tick, p)
					}
				}
			}
		}
	}
}

type inkCaster struct{ testCaster }

func (inkCaster) ComputeEffectiveResearchPerTurn(float64, Spell) int { return 0 }

func TestStudyPagesPreservePools(t *testing.T) {
	old := Spell{Name: "Fire", Section: SectionSpecial, Magic: data.ChaosMagic, CastCost: 20}
	found := Spell{Name: "Rain", Section: SectionSpecial, Magic: data.NatureMagic}
	a, b := Spell{Name: "A", ResearchCost: 45}, Spell{Name: "B", ResearchCost: 20}
	pool := Spells{Spells: []Spell{old}}
	offers := Spells{Spells: []Spell{a, b}}
	pages := StudyPages(pool, offers, found, false, 0, inkCaster{})
	if len(pages) != 4 || !slices.Equal(pages[0].Spells.Spells, []Spell{found, old}) || pages[2].Spells.Spells[0] != b {
		t.Fatalf("unexpected page order: %+v", pages)
	}
	if !slices.Equal(pool.Spells, []Spell{old}) || !slices.Equal(offers.Spells, []Spell{a, b}) {
		t.Fatal("changed campaign spell order")
	}
	if len(StudyPages(pool, offers, Spell{}, true, 0, inkCaster{})) != 2 {
		t.Fatal("expected just the research spread")
	}
}

func TestInscriptionRoutes(t *testing.T) {
	learned := Spell{Name: "Spell"}
	for _, tc := range []struct {
		n               int
		pick, available bool
		want            []int
	}{
		{2, true, true, []int{0, 2}},
		{4, true, true, []int{0, 2, 4}},
		{26, true, true, []int{0, 2, 26}},
		{4, false, true, []int{0}},
		{4, true, false, []int{0}},
	} {
		pages := make([]Page, tc.n+2)
		pages[1].Spells.AddSpell(learned)
		pages[tc.n].IsResearch = true
		if tc.available {
			pages[tc.n].Spells.AddSpell(Spell{Name: "Next"})
		}
		seq := NewInscription(pages, Spells{}, learned, tc.pick, 0, 0, nil, nil)
		if !slices.Equal(seq.pages, tc.want) {
			t.Fatalf("%+v -> %v", tc, seq.pages)
		}
		if seq.Turns() == 0 && seq.Duration() != 120 || seq.Turns() > 0 && seq.Duration() != 96+22*(len(tc.want)-1) {
			t.Fatal("incorrect reveal duration")
		}
		seq.Close()
	}
	if decodeFraction(30) != 0 || decodeFraction(43) < .5 || decodeFraction(54) >= 1 || decodeFraction(55) != 1 {
		t.Fatal("ink leaked before the spiral or failed to settle")
	}
	for i := 1; i < SpiralEnd; i++ {
		if decodeFraction(i) < decodeFraction(i-1) {
			t.Fatal("ink reversed")
		}
	}
}
