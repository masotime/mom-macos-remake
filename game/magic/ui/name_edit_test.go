package ui

import "testing"

func TestEditSuggestedName(t *testing.T) {
	ui := &UI{}
	field := &UIElement{TextEntry: func(_ *UIElement, value string) string { return value }}
	ui.FocusName(field, "Freya", true)
	defer ui.UnfocusElement()
	if !ui.NameSelected() {
		t.Fatal("typing should replace a suggested name")
	}
	field.LeftClick(field)
	if ui.NameSelected() {
		t.Fatal("click should collapse the selection")
	}
	ui.insertName(" II")
	if got := ui.textField.Text(); got != "Freya II" {
		t.Fatalf("typed suffix produced %q", got)
	}
	field.DoubleLeftClick(field)
	if !ui.NameSelected() {
		t.Fatal("double-click should reselect the whole name")
	}
	ui.insertName("\n")
	if got := ui.textField.Text(); got != "Freya II" || !ui.NameSelected() {
		t.Fatal("an empty paste should not change the selection")
	}
	ui.insertName("Étoile\r\nother")
	if got := ui.textField.Text(); got != "Étoile" || ui.NameSelected() {
		t.Fatalf("single-line paste produced %q", got)
	}
	if start, end := ui.textField.Selection(); start != len("Étoile") || start != end {
		t.Fatalf("wrong insertion point for accented letters %d..%d", start, end)
	}
	ui.FocusName(field, "Étoile", false)
	if ui.NameSelected() {
		t.Fatal("returning to an edited name should not overwrite it")
	}
	ui.UnfocusElement()
	if ui.NameSelected() {
		t.Fatal("unfocused editor has visible selection")
	}
}

func TestPasteNameText(t *testing.T) {
	for _, tc := range []struct{ value, want string }{
		{"\tÉlise\u2029Oberic", "Élise"},
		{"A\x00ri\x1bel", "Ariel"},
		{"Luna\n", "Luna"},
		{"\t \n", "New"},
	} {
		ui := &UI{}
		ui.textField.SetTextAndSelection("New", 0, 3)
		ui.insertName(tc.value)
		if got := ui.textField.Text(); got != tc.want {
			t.Errorf("insertName(%q) returned %q, want %q", tc.value, got, tc.want)
		}
	}
}
