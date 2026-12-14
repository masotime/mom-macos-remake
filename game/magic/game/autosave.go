package game

import (
	"fmt"
	"io"
	"log"

	"github.com/kazzmir/master-of-magic/game/magic/gamemenu"
)

// Native save storage can replace files without first truncating them.
// Never trigger a browser download on the user's behalf.
type atomicStorage interface {
	SaveAtomic(string, func(io.Writer) error) error
}

// Input, move animations and paid spell targeting are not part of a save.
// Wait until the human has a playable turn with the queue drained. An AI
// Time Stop may postpone that boundary for several months.
func (g *Game) saveRecovery() {
	if !g.recoveryDue || g.State != GameStateRunning || g.Model.CurrentPlayer != 0 || len(g.Events) != 0 {
		return
	}
	g.recoveryDue = false
	if g.GameLoader == nil || g.WatchMode || g.Sample || g.Model.conquestOver() {
		return
	}
	p := g.Model.GetHumanPlayer()
	if p.Skip || !p.IsHuman() || p.Defeated {
		return
	}
	fs := g.GameLoader.GetFS()
	if _, ok := fs.(atomicStorage); !ok {
		return
	}
	saver := GameSaver{Game: g, FS: fs}
	title := fmt.Sprintf("%s · %s", p.Wizard.Name, g.TurnDate())
	if err := saver.SaveToPath(gamemenu.RecoveryFile, title); err != nil {
		log.Printf("Could not write recovery save: %v", err)
		if !g.recoveryWarning {
			g.recoveryWarning = true
			g.Events <- &GameEventNotice{Message: "Autosave failed. The previous save is intact. Check available disk space and the save folder."}
		}
		return
	}
	g.recoveryWarning = false
}
