//go:build darwin && !ios && cgo

package ui

/*
#include <stdint.h>
#cgo LDFLAGS: -framework AppKit
void setNameShortcuts(uintptr_t target);
*/
import "C"

import "runtime/cgo"

func init() {
	listenName = func(ch chan nameEdit) {
		if ch == nil {
			C.setNameShortcuts(0)
			return
		}
		C.setNameShortcuts(C.uintptr_t(cgo.NewHandle(ch)))
	}
}

// The AppKit thread serializes delivery and disposal. An old editor's
// queued command can never be consumed by the editor on the next page.
//
//export gameNameCommand
func gameNameCommand(handle C.uintptr_t, value *C.char) {
	command := nameEdit{all: value == nil}
	if value != nil {
		command.text = C.GoString(value)
	}
	select {
	case cgo.Handle(handle).Value().(chan nameEdit) <- command:
	default: // Never block the window thread on an inactive game.
	}
}

//export releaseGameNameInput
func releaseGameNameInput(handle C.uintptr_t) {
	cgo.Handle(handle).Delete()
}
