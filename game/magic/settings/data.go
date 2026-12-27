package settings

import (
    "github.com/kazzmir/master-of-magic/lib/lbx"
    "github.com/kazzmir/master-of-magic/game/magic/keybinds"
)

// Settings is the single top-level holder for every user preference that
// needs to be readable/settable from both the main menu and an in-progress
// game (the same set of screens that already share Music). Bools and
// keybindings are stored in remake save files; music volume stays session-only.
type Settings struct {
    EndOfTurnWait bool
    StrategicCombatOnly bool
    WizardCastsOnAuto bool
    RandomEvents bool
    EnemySpells bool
    // AggressiveAI enables the more aggressive expansion and attack settings.
    AggressiveAI bool
    Keybindings *keybinds.Keybindings
}

func MakeSettings(cache *lbx.LbxCache) *Settings {
    return &Settings{
        EndOfTurnWait: true,
        StrategicCombatOnly: false,
        WizardCastsOnAuto: false,
        RandomEvents: true,
        EnemySpells: true,
        AggressiveAI: false,
        Keybindings: keybinds.MakeKeybindings(),
    }
}
