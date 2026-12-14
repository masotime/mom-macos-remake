package player

import (
    "testing"

    "github.com/kazzmir/master-of-magic/game/magic/setup"
    "github.com/kazzmir/master-of-magic/game/magic/data"
)

func TestStartingRelation(test *testing.T) {
    ariel := setup.WizardCustom{
        Books: []data.WizardBook{
            data.WizardBook{
                Magic: data.LifeMagic,
                Count: 10,
            },
        },
    }

    tauron := setup.WizardCustom{
        Books: []data.WizardBook{
            data.WizardBook{
                Magic: data.ChaosMagic,
                Count: 10,
            },
        },
    }

    tlaloc := setup.WizardCustom{
        Books: []data.WizardBook{
            data.WizardBook{
                Magic: data.NatureMagic,
                Count: 4,
            },
            data.WizardBook{
                Magic: data.DeathMagic,
                Count: 5,
            },
        },
    }

    relation := computeStartingRelation(ariel, tauron)
    if relation != 0 {
        test.Errorf("expected 0, got %d", relation)
    }

    relation = computeStartingRelation(ariel, tlaloc)
    if relation != -75 {
        test.Errorf("expected -75, got %d", relation)
    }

    relation = computeStartingRelation(tauron, tlaloc)
    if relation != -35 {
        test.Errorf("expected -35, got %d", relation)
    }
}
