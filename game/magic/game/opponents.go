package game

import (
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

// The original indexes a flag array in a different order from data.Retort.
var classicRetorts = [...]data.Retort{
	data.RetortAlchemy, data.RetortWarlord, data.RetortChaosMastery, data.RetortNatureMastery, data.RetortSorceryMastery,
	data.RetortInfernalPower, data.RetortDivinePower, data.RetortSageMaster, data.RetortChanneler, data.RetortMyrran,
	data.RetortArchmage, data.RetortManaFocusing, data.RetortNodeMastery, data.RetortFamous, data.RetortRunemaster,
	data.RetortConjurer, data.RetortCharismatic, data.RetortArtificer,
}

func profileCost(w *setup.WizardCustom) int {
	total := w.TotalBooks()
	for _, r := range w.Retorts {
		total += r.PickCost()
	}
	return total
}

func consolidateBooks(w *setup.WizardCustom, draw func(int) int) {
	for _, pair := range [][2]data.MagicType{
		{data.DeathMagic, data.ChaosMagic}, {data.DeathMagic, data.NatureMagic}, {data.DeathMagic, data.SorceryMagic},
		{data.LifeMagic, data.ChaosMagic}, {data.LifeMagic, data.NatureMagic}, {data.LifeMagic, data.SorceryMagic},
		{data.SorceryMagic, data.ChaosMagic}, {data.SorceryMagic, data.NatureMagic},
	} {
		a, b := pair[0], pair[1]
		if w.MagicLevel(a) == 0 || w.MagicLevel(b) == 0 {
			continue
		}
		if draw(2) == 1 {
			a, b = b, a
		}
		w.AddMagicLevel(a, w.MagicLevel(b))
		w.SetMagicLevel(b, 0)
	}
}

func replaceTrait(w *setup.WizardCustom, attempt, roll int) {
	realms := [...]data.MagicType{data.LifeMagic, data.DeathMagic, data.ChaosMagic, data.NatureMagic, data.SorceryMagic}
	if roll < len(realms) {
		m := realms[roll]
		if w.MagicLevel(m) > 1 {
			w.AddMagicLevel(m, -1)
		}
		return
	}
	// On a six, DOS clears only the flag indexed by the erasure attempt.
	w.Retorts = slices.DeleteFunc(w.Retorts, func(r data.Retort) bool { return r == classicRetorts[attempt] })
}

// The computer does not have to satisfy the human prerequisite grid. A
// realm-specific roll is reassigned with odds proportional to relevant books.
func rollProfileRetort(w *setup.WizardCustom, left int, roll func(int) int) {
	index := roll(len(classicRetorts))
	r := classicRetorts[index]
	if index >= 2 && index <= 6 {
		var eligible []data.Retort
		for _, option := range []struct {
			m data.MagicType
			r data.Retort
		}{
			{data.NatureMagic, data.RetortNatureMastery}, {data.SorceryMagic, data.RetortSorceryMastery},
			{data.ChaosMagic, data.RetortChaosMastery}, {data.LifeMagic, data.RetortDivinePower},
			{data.DeathMagic, data.RetortInfernalPower},
		} {
			if w.RetortEnabled(option.r) || option.r.PickCost() > left {
				continue
			}
			for range w.MagicLevel(option.m) {
				eligible = append(eligible, option.r)
			}
		}
		if len(eligible) == 0 {
			return
		}
		r = eligible[roll(len(eligible))]
	}
	// Rival profiles fill the classic flag array subject to picks alone.
	// The six-retort cap belongs to custom creation and treasure.
	if r.PickCost() <= left && !w.RetortEnabled(r) {
		w.Retorts = append(w.Retorts, r)
	}
}

func opponentProfile(slot setup.WizardSlot, difficulty data.DifficultySetting, draw func(int) int) setup.WizardCustom {
	w := setup.WizardCustom{Name: slot.Name, Base: slot.Base, Portrait: slot.Portrait, Books: slices.Clone(slot.Books)}
	w.EnableRetort(slot.ExtraRetort)
	if difficulty > data.DifficultyAverage && draw(5) == 0 {
		consolidateBooks(&w, draw)
	}
	attempts, limit := 0, 11
	switch difficulty {
	case data.DifficultyAverage:
		attempts = 1 + draw(3)
	case data.DifficultyHard:
		attempts, limit = 2+draw(3)+draw(3), 13
	case data.DifficultyExtreme:
		attempts, limit = 2+draw(4)+draw(4), 14
	case data.DifficultyImpossible:
		attempts, limit = 2+draw(5)+draw(5), 15
	}
	for i := range attempts {
		replaceTrait(&w, i, draw(6))
	}
	realms := [...]data.MagicType{data.LifeMagic, data.DeathMagic, data.NatureMagic, data.SorceryMagic, data.ChaosMagic}
	for {
		left := limit - profileCost(&w)
		if left <= 0 {
			break
		}
		roll := draw(8)
		n := min(2+draw(4), left, 12-w.TotalBooks())
		if roll >= len(realms) || n == 0 {
			rollProfileRetort(&w, left, draw)
			continue
		}
		m := realms[roll]
		if (m == data.LifeMagic && w.MagicLevel(data.DeathMagic) > 0) || (m == data.DeathMagic && w.MagicLevel(data.LifeMagic) > 0) {
			continue
		}
		w.AddMagicLevel(m, min(n, 11-w.MagicLevel(m)))
	}
	return w
}

func opponentBanner(w *setup.WizardCustom, free []data.BannerType, draw func(int) int) data.BannerType {
	for _, pref := range []struct {
		m    data.MagicType
		flag data.BannerType
	}{
		{data.NatureMagic, data.BannerGreen}, {data.ChaosMagic, data.BannerRed},
		{data.SorceryMagic, data.BannerBlue}, {data.DeathMagic, data.BannerPurple},
	} {
		if w.MagicLevel(pref.m) > 3 && slices.Contains(free, pref.flag) {
			return pref.flag
		}
	}
	// Unclaimed colors keep their index in the five-color DOS table.
	colors := [...]data.BannerType{data.BannerBlue, data.BannerGreen, data.BannerPurple, data.BannerRed, data.BannerYellow}
	for {
		flag := colors[draw(len(colors))]
		if slices.Contains(free, flag) {
			return flag
		}
	}
}

func opponentRace(myrran bool, difficulty data.DifficultySetting) data.Race {
	races := data.ArcanianRaces()
	if myrran {
		races = data.MyrranRaces()
	} else if difficulty > data.DifficultyAverage {
		races = []data.Race{data.RaceKlackon, data.RaceHighElf, data.RaceHalfling, data.RaceHighMen, data.RaceNomad}
	}
	return races[dice.IntN(len(races))]
}

// Roll all fourteen portraits again on a collision. A shuffle among
// the unused faces would lose the slight bias of the 1.31 die.
func rivalPortraits(slots []setup.WizardSlot, human data.WizardBase, count int, roll func(int) int) []setup.WizardSlot {
	taken := map[data.WizardBase]bool{human: true}
	var chosen []setup.WizardSlot
	for len(chosen) < count {
		slot := slots[roll(len(slots))]
		if !taken[slot.Base] {
			taken[slot.Base] = true
			chosen = append(chosen, slot)
		}
	}
	return chosen
}

func opponentRoster(human setup.WizardCustom, count int, difficulty data.DifficultySetting) []setup.WizardCustom {
	slots := slices.DeleteFunc(setup.DefaultWizardSlots(), func(s setup.WizardSlot) bool { return s.Name == "Custom" })
	available := slices.DeleteFunc(data.AllBanners(), func(flag data.BannerType) bool { return flag == data.BannerBrown || flag == human.Banner })
	rivals := make([]setup.WizardCustom, max(0, min(count, len(available))))
	for {
		chosen := rivalPortraits(slots, human.Base, len(rivals), dice.IntN)
		myrror := 0
		for i := range rivals {
			rivals[i] = opponentProfile(chosen[i], difficulty, dice.IntN)
			if rivals[i].RetortEnabled(data.RetortMyrran) {
				myrror++
			}
		}
		if difficulty <= data.DifficultyAverage || len(rivals) < 3 || (myrror >= 1 && myrror <= 2) {
			break
		}
	}
	for i := range rivals {
		w := &rivals[i]
		w.Banner = opponentBanner(w, available, dice.IntN)
		index := slices.Index(available, w.Banner)
		available = slices.Delete(available, index, index+1)
		w.Race = opponentRace(w.RetortEnabled(data.RetortMyrran), difficulty)
	}
	return rivals
}

// DOS tests the last placement coordinates for every High Elf. Here the
// forest requirement applies to that rival's actual capital, without
// discarding the entire world and rerolling everyone else's home.
func (g *Game) CheckRivalCapital(w *setup.WizardCustom, x, y int) {
	if w.Race != data.RaceHighElf || g.Model.ArcanusMap.GetTile(x, y).Tile.TerrainType() == terrain.Forest {
		return
	}
	for w.Race == data.RaceHighElf {
		w.Race = opponentRace(false, g.Model.GetDifficulty())
	}
}

// ChooseOpponents draws the whole roster before settlement. Above Average,
// three or four rivals must include one or two Myrran wizards.
func (g *Game) ChooseOpponents(human setup.WizardCustom, count int) []setup.WizardCustom {
	rivals := opponentRoster(human, count, g.Model.GetDifficulty())
	order := setup.ReadStartingOrder(g.Cache)
	for i := range rivals {
		rivals[i].StartingSpells = order.StartingSpells(&rivals[i], g.Model.allSpells)
	}
	return rivals
}

func addRivalSummons(p *player.Player, all spellbook.Spells, difficulty data.DifficultySetting) {
	if p.Wizard.TotalBooks() == 0 || p.GetBanner() == data.BannerBrown {
		return
	}
	var common, extra string
	gate := "Basilisk"
	switch player.PrimaryRealm(p.Wizard) {
	case data.NatureMagic:
		common, extra = "Sprites", "Basilisk"
	case data.SorceryMagic:
		common, extra = "Nagas", "Phantom Beast"
	case data.ChaosMagic:
		common, extra = "Hell Hounds", "Chimeras"
	case data.LifeMagic:
		common, extra, gate = "Guardian Spirit", "Unicorns", "Path Finding"
	case data.DeathMagic:
		common, extra = "Ghouls", "Shadow Demons"
	}
	summon := all.FindByName(common)
	p.KnownSpells.AddSpell(summon)
	p.ResearchPoolSpells.AddSpell(summon)
	// 1.31 checks Nature's research flags even for the other four realms.
	if difficulty >= data.DifficultyHard && !p.ResearchPoolSpells.HasSpell(all.FindByName(gate)) {
		p.ResearchPoolSpells.AddSpell(all.FindByName(extra))
	}
}
