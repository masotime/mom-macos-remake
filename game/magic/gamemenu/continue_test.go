package gamemenu

import (
	"testing"
	"time"

	"github.com/kazzmir/master-of-magic/game/magic/serialize"
)

type slotLoader struct {
	GameLoader
	slots map[string]serialize.SaveMetadata
}

func (loader slotLoader) LoadMetadata(path string) (serialize.SaveMetadata, bool) {
	meta, ok := loader.slots[path]
	return meta, ok
}

func TestContinueOnlyUsesTheNinthSlot(t *testing.T) {
	loader := slotLoader{slots: make(map[string]serialize.SaveMetadata)}
	for _, source := range []GameLoader{nil, loader} {
		if _, ok := ContinueInfo(source); ok {
			t.Fatal("a new profile shouldn't offer Continue")
		}
	}
	loader.slots["file8.magic-save"] = serialize.SaveMetadata{Date: time.Unix(200, 0)}
	if _, ok := ContinueInfo(loader); ok {
		t.Fatal("a named save alone should only be accessible via Load")
	}
	auto := serialize.SaveMetadata{Name: "Merlin", Date: time.Unix(100, 0)}
	loader.slots[RecoveryFile] = auto
	if got, ok := ContinueInfo(loader); !ok || got != auto {
		t.Fatal("a newer manual save displaced Continue", got)
	}
}
