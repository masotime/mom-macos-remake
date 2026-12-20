//go:build !js

package game

import (
	"bytes"
	"errors"
	"github.com/kazzmir/master-of-magic/game/magic/gamemenu"
	"github.com/kazzmir/master-of-magic/game/magic/serialize"
	"github.com/kazzmir/master-of-magic/lib/system"
	"io"
	"os"
	"testing"
)

type recoveryLoader struct{ DummyGameLoader }

func (*recoveryLoader) GetFS() system.WriteableFS { return system.MakeFS() }
func (*recoveryLoader) LoadMetadata(path string) (serialize.SaveMetadata, bool) {
	return serialize.LoadMetadata(system.MakeFS(), path)
}

func TestRecovery(t *testing.T) {
	t.Chdir(t.TempDir())
	g, _, _, _ := turnWorld()
	g.GameLoader = &recoveryLoader{}
	if err := os.WriteFile("file1.magic-save", []byte("manual"), 0600); err != nil {
		t.Fatal(err)
	}
	next := func() {
		g.EndOfTurn()
		for len(g.Events) > 0 {
			<-g.Events
		}
		g.saveRecovery()
	}
	for range 3 {
		next()
	}
	if _, ok := gamemenu.ContinueInfo(g.GameLoader); ok {
		t.Fatal("early save")
	}
	g.EndOfTurn()
	g.Model.GrandVizier = true
	g.Events <- &GameEventRefreshUI{}
	g.saveRecovery()
	if !g.recoveryDue {
		t.Fatal("saved with pending actions")
	}
	for len(g.Events) > 0 {
		<-g.Events
	}
	g.saveRecovery()
	if _, ok := gamemenu.ContinueInfo(g.GameLoader); !ok {
		t.Fatal("Continue didn't select recovery")
	}
	raw, err := os.ReadFile(gamemenu.RecoveryFile)
	if err != nil {
		t.Fatal(err)
	}
	var restored SerializedGame
	if err := serialize.Decode(bytes.NewReader(raw), &restored); err != nil || restored.Turn != 4 || restored.CurrentPlayer != 0 || restored.Sample || !restored.GrandVizier || len(restored.Players) != 3 {
		t.Fatal(err, restored.Turn, restored.CurrentPlayer)
	}
	g.Sample = true
	for range 4 {
		next()
	}
	g.Sample, g.WatchMode = false, true
	for range 4 {
		next()
	}
	after, err := os.ReadFile(gamemenu.RecoveryFile)
	if err != nil || !bytes.Equal(raw, after) {
		t.Fatal("sample or watch mode took a campaign slot")
	}
	manual, err := os.ReadFile("file1.magic-save")
	if err != nil || string(manual) != "manual" {
		t.Fatal("manual save modified")
	}
	for _, bad := range [][]byte{raw[:len(raw)-1], bytes.Clone(raw)} {
		bad[len(bad)-6] ^= 1
		if err := serialize.Decode(bytes.NewReader(bad), &restored); err == nil {
			t.Fatal("accepted damaged save")
		}
	}
}

func TestAtomicSaveFailure(t *testing.T) {
	t.Chdir(t.TempDir())
	fs := system.MakeFS().(atomicStorage)
	name := gamemenu.RecoveryFile
	if err := os.WriteFile(name, []byte("good"), 0600); err != nil {
		t.Fatal(err)
	}
	failure := errors.New("write failed")
	if err := fs.SaveAtomic(name, func(w io.Writer) error {
		_, _ = io.WriteString(w, "partial")
		return failure
	}); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(name)
	if err != nil || string(raw) != "good" {
		t.Fatal("overwrote previous save")
	}
	if files, err := os.ReadDir("."); err != nil || len(files) != 1 {
		t.Fatal("leaked staging file", files)
	}
}

func TestContinueSeedQuicksaveAndQuit(t *testing.T) {
	t.Chdir(t.TempDir())
	g, p, _, _ := turnWorld()
	g.GameLoader = &recoveryLoader{}
	check := func(turn uint64) {
		t.Helper()
		raw, err := os.ReadFile(gamemenu.RecoveryFile)
		if err != nil {
			t.Fatal(err)
		}
		var saved SerializedGame
		if err := serialize.Decode(bytes.NewReader(raw), &saved); err != nil || saved.Turn != turn {
			t.Fatal(err, saved.Turn, turn)
		}
	}
	g.RequestRecovery()
	g.saveRecovery()
	check(0)
	g.Model.TurnNumber = 1
	g.movementAfterSpell = p
	g.quickSave()
	check(0)
	g.movementAfterSpell = nil
	g.saveRecovery()
	check(1)
	g.Counter = 500
	g.Model.TurnNumber = 2
	g.quickSave()
	if g.hd.savedUntil <= g.Counter {
		t.Fatal("missing save feedback")
	}
	check(2)
	saver := &GameSaver{Game: g, FS: g.GameLoader.GetFS()}
	g.Model.TurnNumber = 3
	if err := saver.SaveToPath("file8.magic-save", "Named"); err != nil {
		t.Fatal(err)
	}
	check(2)
	if err := saver.SaveOnQuit(); err != nil {
		t.Fatal(err)
	}
	check(3)
	if meta, ok := g.GameLoader.LoadMetadata("file8.magic-save"); !ok || meta.Name != "Named" {
		t.Fatal(meta, ok)
	}
}
