package game

import (
	"fmt"
	"io"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/gamemenu"
)

// Native save storage can replace files without first truncating them.
// Never trigger a browser download on the user's behalf.
type atomicStorage interface {
	SaveAtomic(string, func(io.Writer) error) error
}

// RequestRecovery waits for the first playable frame after new-game setup,
// loading a named game from the title, or the fourth monthly settlement.
func (g *Game) RequestRecovery() {
	g.recoveryDue = true
}

// Input, move animations and paid spell targeting are not part of a save.
// Wait until the human has a playable turn with the queue drained. An AI
// Time Stop may postpone that boundary for several months.
func (g *Game) saveRecovery() {
	if !g.recoveryDue || g.State != GameStateRunning || g.Model.CurrentPlayer != 0 || len(g.Events) != 0 || g.movementAfterSpell != nil || g.MovingStack != nil {
		return
	}
	g.recoveryDue = false
	if err := g.writeRecovery(); err != nil {
		log.Printf("Could not write recovery save: %v", err)
		if !g.recoveryWarning {
			g.recoveryWarning = true
			g.Events <- &GameEventNotice{Message: "Autosave failed. The previous save is intact. Check available disk space and the save folder."}
		}
	}
}

// The overland shortcut and the four-turn timer share the Continue slot.
func (g *Game) quickSave() {
	g.recoveryWarning = false
	g.RequestRecovery()
	g.saveRecovery()
}

// Only the campaign's Game → Quit command saves here. Window close,
// quitting without saving, the title menu and the results screen do not.
func (saver *GameSaver) SaveOnQuit() error {
	return saver.Game.writeRecovery()
}

func (g *Game) writeRecovery() error {
	if g.GameLoader == nil || g.WatchMode || g.Sample || g.Model.conquestOver() {
		return nil
	}
	p := g.Model.GetHumanPlayer()
	if p.Skip || !p.IsHuman() || p.Defeated {
		return nil
	}
	fs := g.GameLoader.GetFS()
	if _, ok := fs.(atomicStorage); !ok {
		return nil
	}
	saver := GameSaver{Game: g, FS: fs}
	title := fmt.Sprintf("%s · %s", p.Wizard.Name, g.TurnDate())
	if err := saver.SaveToPath(gamemenu.RecoveryFile, title); err != nil {
		return err
	}
	g.recoveryWarning = false
	g.hd.savedUntil = g.Counter + 2*ebiten.DefaultTPS
	return nil
}
