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

func TestLatestSave(t *testing.T) {
    loader := slotLoader{slots: make(map[string]serialize.SaveMetadata)}
    if LatestSave(nil) != "" || LatestSave(loader) != "" {
        t.Fatal("a new profile shouldn't offer Continue")
    }
    loader.slots["file8.magic-save"] = serialize.SaveMetadata{Date: time.Unix(200, 0)}
    loader.slots["file3.magic-save"] = serialize.SaveMetadata{Date: time.Unix(100, 0)}
    if got := LatestSave(loader); got != "file8.magic-save" {
        t.Fatalf("unexpected slot %q", got)
    }
    loader.slots[RecoveryFile] = serialize.SaveMetadata{Date: time.Unix(250, 0)}
    if got := LatestSave(loader); got != RecoveryFile { t.Fatalf("expected recovery, got %q", got) }
    loader.slots["file1.magic-save"] = serialize.SaveMetadata{Date: time.Unix(300, 0)}
    if got := LatestSave(loader); got != "file1.magic-save" {
        t.Fatalf("unexpected slot after saving again: %q", got)
    }
}
