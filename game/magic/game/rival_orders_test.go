package game

import (
	"github.com/kazzmir/master-of-magic/lib/lbx"
	"image"
	"math/rand/v2"
	"os"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestRivalUtilityTargets(t *testing.T) {
	m, p, _ := raidWorld()
	p.Wizard.Banner = data.BannerGreen
	p.AIBehavior = ai.MakeEnemy2AI()
	g := &Game{Model: m, Events: make(chan GameEvent, 12)}
	w := m.ArcanusMap
	p.ExploreFogSquare(0, 4, 3, data.PlaneArcanus)
	w.Map.Terrain[13][4] = 0
	g.doCastSpell(p, spellbook.Spell{Name: "Floating Island"})
	if party := p.FindStack(13, 4, data.PlaneArcanus); party == nil || !party.Units()[0].IsTransport() {
		t.Fatal("no island across seam")
	}
	armyMember(p, units.OrcCavalry, 0)
	w.SetRoad(13, 4, false)
	g.doCastSpell(p, spellbook.Spell{Name: "Enchant Road"})
	if w.ExtraMap[image.Pt(13, 4)][maplib.ExtraKindRoad].(*maplib.ExtraRoad).Enchanted {
		t.Fatal("nearby road alone should not qualify the town")
	}
	w.SetRoad(1, 4, true)
	w.SetRoad(0, 4, false)
	g.doCastSpell(p, spellbook.Spell{Name: "Enchant Road"})
	if !w.ExtraMap[image.Pt(0, 4)][maplib.ExtraKindRoad].(*maplib.ExtraRoad).Enchanted || !w.ExtraMap[image.Pt(13, 4)][maplib.ExtraKindRoad].(*maplib.ExtraRoad).Enchanted {
		t.Fatal("garrison roads")
	}
	armyMember(p, units.OrcSettlers, 2)
	armyMember(p, units.OrcCavalry, 2)
	g.doCastSpell(p, spellbook.Spell{Name: "Plane Shift"})
	if s := p.FindStack(2, 4, data.PlaneMyrror); s == nil || s.Size() != 2 || m.Plane != data.PlaneArcanus {
		t.Fatal("should shift settler party and leave camera alone")
	}
	p.GetCities()[0].AddBuilding(building.BuildingFortress)
	dead := p.HeroPool[hero.HeroBrax]
	dead.Status = hero.StatusDead
	g.doCastSpell(p, spellbook.Spell{Name: "Resurrection"})
	if dead.Status != hero.StatusEmployed || p.FindStackByUnit(dead) == nil {
		t.Fatal("resurrection")
	}
	for len(g.Events) > 0 {
		switch e := (<-g.Events).(type) {
		case *GameEventSelectLocationForSpell, *GameEventRunUI:
			t.Fatalf("human target prompt %T", e)
		}
	}
}

func TestRivalOrderAndSalvage(t *testing.T) {
	m, p, _ := raidWorld()
	p.Wizard.Banner = data.BannerRed
	p.AIBehavior = ai.MakeEnemy2AI()
	g := &Game{Model: m, Events: make(chan GameEvent, 8)}
	p.Wizard.Retorts = append(p.Wizard.Retorts, data.RetortArtificer)
	m.ArtifactPool = artifact.MakeCatalog([]artifact.Artifact{{Name: "Major", Cost: 650, Major: true}})
	if a := g.rollArtifact(p.Wizard, 1000, "Enchant Item"); a != nil {
		t.Fatal("major item in minor pool")
	}
	if !m.ArtifactPool.Serialize()[0].Major {
		t.Fatal("lost class")
	}
	m.ArtifactPool = artifact.MakeCatalog([]artifact.Artifact{{Name: "Minor", Cost: 651}})
	g.orderRivalSpell(p, spellbook.Spell{Name: "Enchant Item", SpellType: 11})
	if p.CreateArtifact == nil || p.CastingCost != 326 || p.CastingSpell.OverrideCost != 651 || m.ArtifactPool.IsAvailable(0) {
		t.Fatal("incorrect item order", p.CreateArtifact, p.CastingCost)
	}
	g.orderRivalSpell(p, spellbook.Spell{Name: "Disjunction"})
	if p.CastingSpell.Name != "Enchant Item" {
		t.Fatal("overwrote active order")
	}
	mana := p.Mana
	g.doCastSpell(p, p.CastingSpell)
	g.ProcessEvents(nil)
	if p.VaultEquipment[0] != nil || p.Mana != mana+325 {
		t.Fatal("unclaimed computer item was not salvaged", p.Mana, mana)
	}
	if p.CreateArtifact != nil {
		t.Fatal("work in progress after completion")
	}
	p.InterruptCastingSpell()
	p.Wizard.Retorts = append(p.Wizard.Retorts, data.RetortRunemaster)
	spell := spellbook.Spell{Name: "Disenchant Area", Magic: data.ArcaneMagic, SpellType: 19, CastCost: 50, Eligibility: spellbook.EligibilityBothSameCost}
	g.orderRivalSpell(p, spell)
	if p.CastingSpell.OverrideCost != 150 || p.CastingCost != 114 {
		t.Fatal("infusion", p.CastingCost)
	}
}

func TestRetailRivalOrders(t *testing.T) {
	root := os.Getenv("MOM_DATA")
	if root == "" {
		t.Skip("set MOM_DATA for the retail spell list")
	}
	all, err := spellbook.ReadSpellsFromCache(lbx.CacheFromPath(root))
	if err != nil {
		t.Fatal(err)
	}
	m, p, _ := raidWorld()
	h := m.Players[0]
	p.Wizard.Banner = data.BannerGreen
	p.AIBehavior = ai.MakeEnemy2AI()
	p.AwarePlayer(h)
	h.AwarePlayer(p)
	p.DeclareWar(h)
	p.Mana = 5000
	town := p.GetCities()[0]
	town.AddBuilding(building.BuildingFortress)
	town.AddBuilding(building.BuildingSummoningCircle)
	armyMember(p, units.OrcCavalry, 0)
	armyMember(h, units.HighMenSwordsmen, 13)
	p.LiftFogAll(data.PlaneArcanus)
	p.RememberTown(h.GetCities()[0])
	m.TurnNumber = 150
	h.AddEnchantment(data.EnchantmentJustCause)
	town.AddEnchantment(data.CityEnchantmentCursedLands, h.GetBanner())
	h.OrderSpell(all.FindByName("Awareness"))
	rng := rand.New(rand.NewPCG(45, 77))
	known := func(names ...string) {
		p.KnownSpells = spellbook.Spells{}
		for _, name := range names {
			spell := all.FindByName(name)
			if !spell.Valid() {
				t.Fatal(name)
			}
			p.KnownSpells.AddSpell(spell)
		}
	}
	for _, s := range all.OverlandSpells().Spells {
		if s.IsSummoning() {
			u := units.GetUnitByName(s.Name)
			if u.IsNone() {
				t.Error("unknown summon", s.Name)
			}
		}
	}
	for _, name := range []string{"War Bears", "Chaos Spawn", "Enchant Item", "Summon Champion", "Holy Weapon", "Wall of Stone", "Disenchant True", "Disjunction", "Famine", "Fire Storm", "Cruel Unminding", "Awareness", "Spell of Mastery"} {
		known(name)
		got := false
		for range 300 {
			s := ai.ChooseOrder(p, m, rng.IntN)
			if s.Valid() && s.Name != name {
				t.Fatal("unknown spell", s.Name)
			}
			if s.Name == name {
				got = true
				break
			}
		}
		if !got {
			t.Error("no selection for", name)
		}
	}
	last := func(n int) int { return n - 1 }
	known("Spell of Mastery")
	p.Mana = 0
	if ai.ChooseOrder(p, m, last).Valid() {
		t.Fatal("unaffordable order")
	}
	p.Mana = 5000
	if s := ai.ChooseOrder(p, m, last); !s.IsSpellOfMastery() {
		t.Fatal("no mastery")
	}
	p.OrderSpell(all.FindByName("Fire Storm"))
	if s := ai.ChooseOrder(p, m, last); s.Valid() {
		t.Fatal("replaced open order")
	}
	p.InterruptCastingSpell()
	p.KnownSpells = all
	variety := map[string]bool{}
	for range 1500 {
		s := ai.ChooseOrder(p, m, rng.IntN)
		if s.Valid() {
			if !s.Eligibility.CanCastInOverland() {
				t.Fatal(s.Name)
			}
			variety[s.Name] = true
		}
	}
	if len(variety) < 60 {
		t.Fatal("narrow orders", variety)
	}
	t.Logf("Distinct orders with all spells and war fixture: %d", len(variety))
}

// Run the dispatch path with the actual spell metadata. This checks for
// unexpected human target prompts and panics. It does not imply a specific
// effect when the fixture has no legal target for a spell.
func TestRetailRivalDispatch(t *testing.T) {
	root := os.Getenv("MOM_DATA")
	if root == "" {
		t.Skip("set MOM_DATA for the retail spell list")
	}
	cache := lbx.CacheFromPath(root)
	all, err := spellbook.ReadSpellsFromCache(cache)
	if err != nil {
		t.Fatal(err)
	}
	ts := make([]terrain.TerrainTile, terrain.MyrrorStart*2)
	for i := range ts {
		ts[i] = terrain.TerrainTile{TileIndex: i, Tile: terrain.GetTile(i)}
	}
	td := terrain.MakeTerrainData(nil, ts)
	for _, s := range all.OverlandSpells().Spells {
		if !s.Valid() || s.Name == "Word of Recall" || s.Name == "Earth Lore" || s.Name == "Spell of Return" {
			continue
		}
		t.Run(s.Name, func(t *testing.T) {
			m, p, _ := raidWorld()
			m.allSpells = all
			h := m.Players[0]
			m.ArcanusMap.Data, m.MyrrorMap.Data = td, td
			p.Wizard.Banner = data.BannerGreen
			p.AIBehavior = ai.MakeEnemy2AI()
			p.AwarePlayer(h)
			h.AwarePlayer(p)
			p.DeclareWar(h)
			p.Mana = 5000
			m.Events = make(chan GameEvent, 100)
			g := &Game{Model: m, Events: m.Events, Cache: cache}
			town := p.GetCities()[0]
			town.AddBuilding(building.BuildingFortress)
			town.AddBuilding(building.BuildingSummoningCircle)
			armyMember(p, units.OrcCavalry, 0)
			armyMember(h, units.HighMenSwordsmen, 13)
			p.LiftFogAll(data.PlaneArcanus)
			h.AddEnchantment(data.EnchantmentJustCause)
			h.OrderSpell(all.FindByName("Awareness"))
			g.orderRivalSpell(p, s)
			if !p.CastingSpell.Valid() {
				t.Fatal("could not order", s.Name)
			}
			g.doCastSpell(p, p.CastingSpell)
			for len(g.Events) > 0 {
				switch e := (<-g.Events).(type) {
				case *GameEventSelectLocationForSpell, *GameEventRunUI, *GameEventHireHero:
					t.Fatalf("human prompt %T", e)
				case *GameEventCastGlobalEnchantment:
					if e.After != nil {
						t.Fatal("rival global spell still waiting for a cutscene")
					}
				}
			}
		})
	}
}

func TestWarpNodeOrderRequiresTownReport(t *testing.T) {
	g, h, p, _ := turnWorld()
	m := g.Model
	p.GetCities()[0].AddBuilding(building.BuildingFortress)
	p.DeclareWar(h)
	p.Mana, m.TurnNumber = 500, 150
	p.KnownSpells = spellbook.Spells{}
	p.KnownSpells.AddSpell(spellbook.Spell{Name: "Warp Node", Magic: data.DeathMagic, AiGroup: 41, CastCost: 75, Eligibility: spellbook.EligibilityOverlandOnly})
	node := &maplib.ExtraMagicNode{MeldingWizard: h, Zone: make([]image.Point, 3)}
	m.MyrrorMap.ExtraMap[image.Pt(2, 5)] = map[maplib.ExtraKind]maplib.ExtraTile{maplib.ExtraKindMagicNode: node}
	p.ExploreFogSquare(2, 5, 1, data.PlaneMyrror)
	canOrder := func() bool {
		rng := rand.New(rand.NewPCG(45, 77))
		for range 100 {
			if ai.ChooseOrder(p, m, rng.IntN).Name == "Warp Node" {
				return true
			}
		}
		return false
	}
	c := h.GetCities()[0]
	p.ExploreFogSquare(c.X, c.Y, 1, c.Plane)
	if canOrder() {
		t.Error("explored land counted as a town report")
	}
	p.RememberTown(c)
	if !canOrder() {
		t.Error("did not consider Warp Node after sighting a town on the other plane")
	}
	node.Warped = true
	if canOrder() {
		t.Error("ordered Warp Node on an already warped node")
	}
}
