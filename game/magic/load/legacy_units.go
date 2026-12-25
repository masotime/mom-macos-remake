package load

import (
	"image"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/game"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

// DOS reserves slot 137 for the human and 135 through 132 for rivals.
// Slot 136 is the random item workspace. Its price can leak into the
// human's initial cost, so trust the saved balance for the amount owed.
func restoreForge(p *player.Player, owner int, items []*artifact.Artifact, remaining int) {
	if p.CastingSpell.Name != "Enchant Item" && p.CastingSpell.Name != "Create Artifact" {
		return
	}
	slot := 136 - owner
	if owner == 0 {
		slot = 137
	}
	if owner < 0 || owner > 4 || slot >= len(items) || items[slot] == nil {
		// Never award another wizard's design from a damaged record.
		p.InterruptCastingSpell()
		return
	}
	p.CreateArtifact = items[slot]
	p.CastingSpell.OverrideCost = p.CreateArtifact.Cost
	p.CastingCost = max(remaining, spellbook.ComputeSpellCost(&p.Wizard, p.CastingSpell, true, false))
	p.CastingSpellProgress = p.CastingCost - remaining
}

// The DOS unit record holds one 32-bit enchantment mask. Read it in
// bit order for normal troops, neutral guards and heroes alike.
var unitFlags = [32]data.UnitEnchantment{
	data.UnitEnchantmentImmolation,
	data.UnitEnchantmentGuardianWind,
	data.UnitEnchantmentBerserk,
	data.UnitEnchantmentCloakOfFear,
	data.UnitEnchantmentBlackChannels,
	data.UnitEnchantmentWraithForm,
	data.UnitEnchantmentRegeneration,
	data.UnitEnchantmentPathFinding,
	data.UnitEnchantmentWaterWalking,
	data.UnitEnchantmentResistElements,
	data.UnitEnchantmentElementalArmor,
	data.UnitEnchantmentStoneSkin,
	data.UnitEnchantmentIronSkin,
	data.UnitEnchantmentEndurance,
	data.UnitEnchantmentSpellLock,
	data.UnitEnchantmentInvisibility,
	data.UnitEnchantmentWindWalking,
	data.UnitEnchantmentFlight,
	data.UnitEnchantmentResistMagic,
	data.UnitEnchantmentMagicImmunity,
	data.UnitEnchantmentFlameBlade,
	data.UnitEnchantmentEldritchWeapon,
	data.UnitEnchantmentTrueSight,
	data.UnitEnchantmentHolyWeapon,
	data.UnitEnchantmentHeroism,
	data.UnitEnchantmentBless,
	data.UnitEnchantmentLionHeart,
	data.UnitEnchantmentGiantStrength,
	data.UnitEnchantmentPlanarTravel,
	data.UnitEnchantmentHolyArmor,
	data.UnitEnchantmentRighteousness,
	data.UnitEnchantmentInvulnerability,
}

const (
	orderPatrol = 1
	orderRoad   = 2
	orderTravel = 3
	orderPurify = 8
	orderMove   = 16
)

func restoreCondition(u units.StackUnit, rec UnitData) {
	flags := uint8(rec.Mutations)
	switch flags & 3 {
	case 1:
		u.SetWeaponBonus(data.WeaponMagic)
	case 2:
		u.SetWeaponBonus(data.WeaponMythril)
	case 3:
		u.SetWeaponBonus(data.WeaponAdamantium)
	}
	if flags&4 != 0 {
		u.AddEnchantment(data.UnitEnchantmentChaosChannelsDemonSkin)
	}
	if flags&8 != 0 {
		u.AddEnchantment(data.UnitEnchantmentChaosChannelsDemonWings)
	}
	if flags&16 != 0 {
		u.AddEnchantment(data.UnitEnchantmentChaosChannelsFireBreath)
	}
	if flags&32 != 0 {
		u.SetUndead()
	}
	for bit, spell := range unitFlags {
		if rec.Enchantments&(1<<bit) != 0 {
			u.AddEnchantment(spell)
		}
	}

	// Load damage only after the equipment, level and figure HP bonuses
	// are known. Preserve the surviving front figure when a save differs.
	if rec.Damage > 0 {
		u.AdjustHealth(-min(int(rec.Damage), max(0, u.GetMaxHealth()-1)))
	}
	moves := fraction.Make(max(0, int(rec.Moves)), 2)
	if rec.Finished == 1 {
		moves = fraction.Zero()
	}
	switch {
	case flags&0xc0 != 0:
		moves = fraction.Zero()
		u.SetBusy(units.BusyStatusStasis)
		if flags&0x40 != 0 {
			u.SetWorkTurns(1)
		}
	case rec.Status == orderPatrol:
		u.SetBusy(units.BusyStatusPatrol)
	case rec.Status == orderTravel && rec.RoadTurns >= 0 && u.HasAbility(data.AbilityConstruction):
		// The current square is complete on the next processing pass
		// at zero. Native zero means an older save with no timer.
		u.SetBusy(units.BusyStatusBuildRoad)
		u.SetWorkTurns(max(1, int(rec.RoadTurns)))
	case rec.Status == orderPurify:
		u.SetBusy(units.BusyStatusPurify)
		u.SetWorkTurns(int(rec.RoadTurns))
	}
	u.SetMovesLeft(true, moves)
}

// Keep the unit table order. It breaks ties in upkeep and recovery.
// A hero slot points into that same table and must not create a second unit.
func (save *SaveGame) restoreArmy(p *player.Player, owner int, artifacts []*artifact.Artifact) savedOrders {
	paths := make(savedOrders)
	for i, rec := range save.Units[:min(max(0, int(save.NumUnits)), len(save.Units))] {
		if int(rec.Owner) != owner {
			continue
		}
		var u units.StackUnit
		kind := getHeroType(rec.TypeIndex)
		if kind != hero.HeroNone {
			slot := int(rec.HeroSlot)
			if owner == neutralSlot || slot < 0 || slot >= len(p.Heroes) || slot >= len(save.PlayerData[owner].HeroData) || int(rec.TypeIndex) >= len(save.HeroData[owner]) {
				continue
			}
			officer := save.PlayerData[owner].HeroData[slot]
			if int(officer.Unit) != i {
				continue
			}
			h := makeHero(p, officer, &rec)
			setHeroData(h, &save.HeroData[owner][rec.TypeIndex])
			for k, item := range officer.Items {
				if item >= 0 && int(item) < len(artifacts) && k < len(h.Equipment) {
					h.Equipment[k] = artifacts[item]
				}
			}
			p.HeroPool[kind] = h
			p.Heroes[slot] = h
			u = h
		} else {
			u = makeUnit(&rec, p)
			u.AddExperience(int(rec.Experience))
		}
		restoreCondition(u, rec)
		p.AddUnit(u)
		if u.GetBusy() == units.BusyStatusStasis {
			continue
		}
		route := savedRoute{end: image.Pt(int(rec.DestinationX), int(rec.DestinationY))}
		switch {
		case u.GetBusy() == units.BusyStatusBuildRoad:
			route.road = true
			route.origin = image.Pt(int(rec.RoadX), int(rec.RoadY))
			route.work = int(rec.RoadTurns)
		case rec.Status == orderRoad && u.HasAbility(data.AbilityConstruction):
			route.road, route.queued = true, true
		case rec.Status != orderTravel && rec.Status != orderMove:
			continue
		}
		paths[u] = route
	}
	for _, s := range p.Stacks {
		s.ResetActive()
	}
	return paths
}

type savedRoute struct {
	end, origin  image.Point
	road, queued bool
	work         int
}

type savedOrders map[units.StackUnit]savedRoute

// DOS stores orders per unit. Group the movers by destination and work
// counter before assigning HD stack paths. A transport at sea takes its
// passengers, but sailing from a town must not empty the garrison.
func (orders savedOrders) resume(g *game.Game, p *player.Player) {
	for _, stack := range p.Stacks {
		var ship units.StackUnit
		for _, u := range stack.Units() {
			if _, going := orders[u]; going && u.IsTransport() {
				ship = u
				break
			}
		}
		atSea := ship != nil && !g.Model.ContainsCity(stack.X(), stack.Y(), stack.Plane())
		var routes []savedRoute
		groups := make(map[savedRoute][]units.StackUnit)
		for _, u := range stack.Units() {
			order, going := orders[u]
			if atSea && !u.IsTransport() && u.GetBusy() != units.BusyStatusStasis {
				order, going = orders[ship]
			}
			if going {
				if _, seen := groups[order]; !seen {
					routes = append(routes, order)
				}
				groups[order] = append(groups[order], u)
			}
		}
		for _, r := range routes {
			party := p.SplitStack(stack, groups[r])
			party.ResetActive()
			if r.road {
				r.resumeRoad(g, p, party)
			} else {
				fog := p.GetFog(party.Plane())
				party.CurrentPath, _ = g.Model.FindPath(party.X(), party.Y(), r.end.X, r.end.Y, p, party, fog)
			}
		}
	}
}

// Start a queued order underfoot. For an active road, retain the work
// here and store only the steps still to travel. The slope of the
// player's unfinished line depends on the original starting square.
func (r savedRoute) resumeRoad(g *game.Game, p *player.Player, party *player.UnitStack) {
	here := image.Pt(party.X(), party.Y())
	from := here
	if p.IsHuman() && !r.queued {
		from = r.origin
	}
	world := g.GetMap(party.Plane())
	if from.X < 0 || from.X >= world.Width() || r.end.X < 0 || r.end.X >= world.Width() {
		return
	}
	path := g.FindRoadPath(from.X, from.Y, r.end.X, r.end.Y, p, party, p.GetFog(party.Plane()))
	i := slices.Index(path, here)
	if i < 0 {
		return
	}
	if !r.queued {
		i++
	}
	party.SetBuildRoadPath(path[i:])
}
