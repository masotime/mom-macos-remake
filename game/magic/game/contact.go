package game

import (
    playerlib "github.com/kazzmir/master-of-magic/game/magic/player"
)

// make two wizards mutually aware. returns a diplomacy event when the human
// is meeting the other wizard for the first time. raiders and defeated
// wizards are ignored.
func (model *GameModel) MakeWizardContact(a *playerlib.Player, b *playerlib.Player) *GameEventDiplomacy {
    if a == nil || b == nil || a == b {
        return nil
    }
    if a.IsNeutral() || b.IsNeutral() || a.Defeated || b.Defeated {
        return nil
    }

    knewA := a.IsAwareOf(b)
    knewB := b.IsAwareOf(a)
    if knewA && knewB {
        return nil
    }

    a.AwarePlayer(b)
    b.AwarePlayer(a)

    if a.IsHuman() && !knewA {
        a.PlayerRelations[b].Dialogue.Greeting = playerlib.ContactMade
        return &GameEventDiplomacy{Player: a, Enemy: b}
    }
    if b.IsHuman() && !knewB {
        b.PlayerRelations[a].Dialogue.Greeting = playerlib.ContactMade
        return &GameEventDiplomacy{Player: b, Enemy: a}
    }

    return nil
}

func (model *GameModel) DiscoverVisibleWizards() []*GameEventDiplomacy {
    var meetings []*GameEventDiplomacy

    if model == nil {
        return meetings
    }

    for _, observer := range model.Players {
        if observer.IsNeutral() || observer.Defeated {
            continue
        }

        for _, other := range model.Players {
            if other == observer || other.IsNeutral() || other.Defeated {
                continue
            }
            if observer.IsAwareOf(other) && other.IsAwareOf(observer) {
                continue
            }
            if observer.MakesContact(other) {
                if event := model.MakeWizardContact(observer, other); event != nil {
                    meetings = append(meetings, event)
                }
            }
        }
    }

    return meetings
}

// Contact updates visibility and movement immediately. The audience
// waits for turn-end diplomacy, even when contact happened during a move.
func (game *Game) discoverWizards() bool {
    return len(game.Model.DiscoverVisibleWizards()) > 0
}
