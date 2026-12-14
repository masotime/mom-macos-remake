package ui

import (
	"strings"
	"unicode"
)

// FocusName makes a suggested HD name replaceable in one keystroke.
// Return accepts the suggestion, click edits its suffix, double-click
// selects it again. Other text fields retain their own editing behavior.
func (ui *UI) FocusName(element *UIElement, text string, suggested bool) {
	ui.FocusElement(element, text)
	element.GainFocus = func(e *UIElement) {
		e.nameEntry = make(chan nameEdit, 8)
		listenName(e.nameEntry)
	}
	element.LoseFocus = func(e *UIElement) {
		listenName(nil)
		e.nameEntry = nil
	}
	element.GainFocus(element)
	if suggested {
		ui.textField.SetSelection(0, len(text))
	}
	element.LeftClick = func(*UIElement) {
		n := len(ui.textField.Text())
		ui.textField.SetSelection(n, n)
	}
	element.DoubleLeftClick = func(*UIElement) {
		ui.textField.SetSelection(0, len(ui.textField.Text()))
	}
}

func (ui *UI) NameSelected() bool {
	if ui.focusedElement == nil || ui.focusedElement.nameEntry == nil || ui.textField.UncommittedTextLengthInBytes() != 0 {
		return false
	}
	start, end := ui.textField.Selection()
	return start != end
}

type nameEdit struct {
	all  bool
	text string
}

var listenName = func(chan nameEdit) {}

func (ui *UI) nameShortcut() bool {
	if ui.textField.UncommittedTextLengthInBytes() != 0 {
		return false
	}
	select {
	case command := <-ui.focusedElement.nameEntry:
		if command.all {
			ui.textField.SetSelection(0, len(ui.textField.Text()))
		} else {
			ui.insertName(command.text)
		}
		return true
	default:
		return false
	}
}

func (ui *UI) insertName(value string) {
	// The regular text handler treats a newline as Return. Pasting
	// from a document should never submit the wizard or the city.
	if i := strings.IndexAny(value, "\r\n\u2028\u2029"); i >= 0 {
		value = value[:i]
	}
	value = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, value)
	if strings.TrimSpace(value) == "" {
		return
	}
	text := ui.textField.Text()
	start, end := ui.textField.Selection()
	cursor := start + len(value)
	ui.textField.SetTextAndSelection(text[:start]+value+text[end:], cursor, cursor)
}
