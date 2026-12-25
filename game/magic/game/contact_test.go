package game

import (
    "testing"

    citylib "github.com/kazzmir/master-of-magic/game/magic/city"
    "github.com/kazzmir/master-of-magic/game/magic/data"
    herolib "github.com/kazzmir/master-of-magic/game/magic/hero"
    playerlib "github.com/kazzmir/master-of-magic/game/magic/player"
    "github.com/kazzmir/master-of-magic/game/magic/setup"
    "github.com/kazzmir/master-of-magic/game/magic/units"
)

func makeContactPlayers() (*playerlib.Player, *playerlib.Player) {
    names := make(map[herolib.HeroType]string)
    human := playerlib.MakePlayer(setup.WizardCustom{Name: "Merlin", Banner: data.BannerRed}, true, 8, 8, names, nil)
    enemy := playerlib.MakePlayer(setup.WizardCustom{Name: "Jafar", Banner: data.BannerGreen}, false, 8, 8, names, nil)
    return human, enemy
}

func TestMakeWizardContact(test *testing.T) {
    model := &GameModel{}
    human, enemy := makeContactPlayers()

    event := model.MakeWizardContact(human, enemy)
    if event == nil {
        test.Fatalf("first meeting with a wizard should produce a diplomacy event")
    }
    if event.Player != human || event.Enemy != enemy {
        test.Errorf("diplomacy event should introduce the human to the enemy")
    }
    if !human.IsAwareOf(enemy) || !enemy.IsAwareOf(human) {
        test.Errorf("contact should make both wizards aware of each other")
    }

    if model.MakeWizardContact(human, enemy) != nil {
        test.Errorf("a second meeting should not produce another intro")
    }
}

func TestMakeWizardContactIgnoresRaiders(test *testing.T) {
    model := &GameModel{}
    human, _ := makeContactPlayers()
    raider := playerlib.MakePlayer(setup.WizardCustom{Banner: data.BannerBrown}, false, 8, 8, make(map[herolib.HeroType]string), nil)

    if model.MakeWizardContact(human, raider) != nil {
        test.Errorf("neutral raiders should not create wizard contact")
    }
    if human.IsAwareOf(raider) {
        test.Errorf("human should not become aware of raiders")
    }
}

func TestDiscoverVisibleWizards(test *testing.T) {
    human, enemy := makeContactPlayers()
    city := &citylib.City{Name: "Enemy", X: 3, Y: 3, Plane: data.PlaneArcanus}
    enemy.AddCity(city)

    model := &GameModel{
        Players: []*playerlib.Player{human, enemy},
    }

    if meetings := model.DiscoverVisibleWizards(); len(meetings) != 0 {
        test.Errorf("should not meet a wizard hidden in the fog, got %v", len(meetings))
    }

    human.LiftFogSquare(3, 3, 0, data.PlaneArcanus)
    meetings := model.DiscoverVisibleWizards()
    if len(meetings) != 1 {
        test.Fatalf("seeing an enemy city should create one intro, got %v", len(meetings))
    }
    if meetings[0].Player != human || meetings[0].Enemy != enemy {
        test.Errorf("intro should be the human meeting the city owner")
    }

    if meetings := model.DiscoverVisibleWizards(); len(meetings) != 0 {
        test.Errorf("already-known wizards should not be introduced again")
    }
}

func TestDiscoverVisibleWizardsFromEnemySight(test *testing.T) {
    human, enemy := makeContactPlayers()
    city := &citylib.City{Name: "Capital", X: 5, Y: 5, Plane: data.PlaneArcanus}
    human.AddCity(city)

    model := &GameModel{
        Players: []*playerlib.Player{human, enemy},
    }

    enemy.LiftFogSquare(5, 5, 0, data.PlaneArcanus)
    meetings := model.DiscoverVisibleWizards()
    if len(meetings) != 0 || enemy.IsAwareOf(human) || human.IsAwareOf(enemy) {
        test.Fatal("rival's sight announced an unseen wizard")
    }
    enemy.AddEnchantment(data.EnchantmentNatureAwareness)
    if len(model.DiscoverVisibleWizards()) != 0 {
        test.Fatal("Nature Awareness requires a unit for a rival's global contact check")
    }
    soldier := units.MakeOverworldUnitFromUnit(units.OrcSpearmen, 1, 2, data.PlaneMyrror, human.GetBanner(), &units.NoExperienceInfo{}, &units.NoEnchantments{})
    human.AddUnit(soldier)
    soldier.AddEnchantment(data.UnitEnchantmentInvisibility)
    if len(model.DiscoverVisibleWizards()) != 0 {
        test.Fatal("an invisible unit triggered contact")
    }
    soldier.RemoveEnchantment(data.UnitEnchantmentInvisibility)
    if events := model.DiscoverVisibleWizards(); len(events) != 1 || events[0].Player != human || events[0].Enemy != enemy {
        test.Fatal("Nature Awareness missed a company on Myrror")
    }
}

func TestAwarenessIsNotAnIntroduction(test *testing.T) {
    human, enemy := makeContactPlayers()
    enemy.AddCity(&citylib.City{Name: "Capital", X: 5, Y: 5, Plane: data.PlaneMyrror, ReignProvider: enemy})
    model := &GameModel{Players: []*playerlib.Player{human, enemy}}
    g := &Game{Model: model}
    human.AddEnchantment(data.EnchantmentAwareness)
    g.ApplyGlobalEnchantment(data.EnchantmentAwareness, human)
    if !human.IsExplored(5, 5, data.PlaneMyrror) || human.IsVisible(5, 5, data.PlaneMyrror) {
        test.Fatal("Awareness should reveal the town without live vision")
    }
    if len(model.DiscoverVisibleWizards()) != 0 || human.IsAwareOf(enemy) || enemy.IsAwareOf(human) {
        test.Fatal("revealing a town started negotiations")
    }
    human.LiftFogSquare(5, 5, 0, data.PlaneMyrror)
    if len(model.DiscoverVisibleWizards()) != 1 {
        test.Fatal("actual sight did not start negotiations")
    }
}

func TestRivalsMeetingByScout(test *testing.T) {
    _, a := makeContactPlayers()
    b := playerlib.MakePlayer(setup.WizardCustom{Banner: data.BannerBlue}, false, 8, 8, nil, nil)
    model := &GameModel{Players: []*playerlib.Player{a, b}}
    home := &citylib.City{X: 4, Y: 6, Plane: data.PlaneArcanus}
    b.AddCity(home)
    a.AddUnit(units.MakeOverworldUnitFromUnit(units.OrcSpearmen, 0, 3, data.PlaneArcanus, a.GetBanner(), &units.NoExperienceInfo{}, &units.NoEnchantments{}))
    model.DiscoverVisibleWizards()
    if a.IsAwareOf(b) {
        test.Fatal("scout made contact four squares away")
    }
    home.X = 5
    if len(model.DiscoverVisibleWizards()) != 0 || !a.IsAwareOf(b) || !b.IsAwareOf(a) || a.IsVisible(5, 6, home.Plane) {
        test.Fatal("a town three squares across the seam establishes contact without revealing its garrison")
    }
}

func TestScoutsMeetRivalArmies(test *testing.T) {
    _, a := makeContactPlayers()
    b := playerlib.MakePlayer(setup.WizardCustom{Banner: data.BannerBlue}, false, 8, 8, nil, nil)
    a.AddUnit(units.MakeOverworldUnitFromUnit(units.OrcSpearmen, 0, 3, data.PlaneMyrror, a.GetBanner(), &units.NoExperienceInfo{}, &units.NoEnchantments{}))
    enemy := units.MakeOverworldUnitFromUnit(units.OrcSpearmen, 6, 3, data.PlaneMyrror, b.GetBanner(), &units.NoExperienceInfo{}, &units.NoEnchantments{})
    b.AddUnit(enemy)
    if a.MakesContact(b) {
        test.Fatal("army received the town's extended detection range")
    }
    enemy.SetX(7)
    enemy.SetPlane(data.PlaneArcanus)
    if a.MakesContact(b) {
        test.Fatal("scout saw through to the other plane")
    }
    enemy.SetPlane(data.PlaneMyrror)
    if !a.MakesContact(b) {
        test.Fatal("adjacent company across the seam")
    }
}
