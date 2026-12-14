package setup

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io/fs"
	"strings"

	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

// StartingOrder holds the owner's preferred spell indices for the five realms.
// A missing or different edition retains the game's random defaults.
type StartingOrder []int

func ReadStartingOrder(cache *lbx.LbxCache) StartingOrder {
	if cache == nil || cache.Base == nil {
		return nil
	}
	const offset = 0x2717a
	const size = 5 * 13 * 2
	const digest = "fa1f97d68d8fb9fc4f60511624e709661173ee937c3e8a37a3767b27e2eb21f6"
	entries, _ := fs.ReadDir(cache.Base, ".")
	for _, entry := range entries {
		name := strings.ToUpper(entry.Name())
		if name != "START131.DAT" && name != "MAGIC.EXE" {
			continue
		}
		buf, err := fs.ReadFile(cache.Base, entry.Name())
		if err != nil {
			continue
		}
		if name == "MAGIC.EXE" && len(buf) >= offset+size {
			buf = buf[offset : offset+size]
		}
		if len(buf) != size || fmt.Sprintf("%x", sha256.Sum256(buf)) != digest {
			continue
		}
		out := make(StartingOrder, size/2)
		for i := range out {
			out[i] = int(binary.LittleEndian.Uint16(buf[i*2:]))
		}
		return out
	}
	return nil
}

func (order StartingOrder) StartingSpells(w *WizardCustom, all spellbook.Spells) spellbook.Spells {
	temp := WizardCustom{Books: w.Books}
	for _, book := range w.Books {
		info := MakeChooseSpellInfo(all, book.Magic, book.Count)
		info.order = order
		temp.hdSchoolDefaults(book.Magic, info)
	}
	return temp.StartingSpells
}
