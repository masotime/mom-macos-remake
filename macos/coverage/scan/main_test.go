package main

import (
	"bytes"
	"encoding/csv"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strings"
	"testing"
)

func scanSource(t *testing.T, src string) [][]string {
	t.Helper()
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "ui.go", "package visual\n"+src, 0)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	ast.Walk(visit{both, "init", "game/magic/ui/ui.go", set, w}, file)
	w.Flush()
	if err := w.Error(); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(&buf).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func TestEditionBoundary(t *testing.T) {
	cases := []struct{ src, guards string }{
		{"if !scale.HD { p.Draw() } else { p.Draw() }", "classic hd"},
		{"if scale.HD { p.Draw(); return }; p.Draw()", "hd classic"},
		{"if scale.HD && available { p.Draw(); return }; p.Draw()", "hd shared"},
		{"if scale.HD || flag { return }; p.Draw()", "classic"},
		{"if scale.HD == false {return}; p.Draw()", "hd"},
		{"if scale.HD != false {return}; p.Draw()", "classic"},
		{"if !scale.HD || !available { p.Draw(); return }; p.Draw()", "shared hd"},
		{"if scale.HD { if alt {return} else {return} }; p.Draw()", "classic"},
		{"if scale.HD { if ready {return} }; p.Draw()", "shared"},
		{"if scale.HD { if !scale.HD {p.Draw()} }", "dead"},
		{"if yes:=p.Draw(); !scale.HD && yes {p.Draw()}", "shared classic"},
		{"_ = scale.HD && p.Draw() || !scale.HD && p.Draw()", "hd classic"},
		{"for {if scale.HD {continue}; p.Draw(); break}; p.Draw()", "classic shared"},
		{"if scale.HD { defer func(){p.Draw()}() }; ui.Add(func(){if scale.HD {return}; p.Draw()}); p.Draw()", "hd classic shared"},
		// Unknown control flow must stay eligible for manual review.
		{"switch {case scale.HD: p.Draw(); default: p.Draw()}", "shared shared"},
		{"if scale.HD && ready || alt {p.Draw()}", "shared"},
		{"if config.HD {p.Draw()}", "shared"},
	}
	for _, tc := range cases {
		rows := scanSource(t, "func (m *Menu) Open(){ "+tc.src+" }")
		var got []string
		for _, row := range rows {
			if row[2] != "Menu.Open" {
				t.Fatalf("%s bad owner %s", tc.src, row[2])
			}
			got = append(got, row[3])
		}
		if !slices.Equal(got, strings.Fields(tc.guards)) {
			t.Errorf("%s got %v want %s", tc.src, got, tc.guards)
		}
	}
}

func TestRegistration(t *testing.T) {
	long := strings.Repeat("x", 240)
	rows := scanSource(t, "var frames = util.MakeAnimation([]int{}, true)\n"+
		"func paintView() { log.Print(2); (cache.GetImages[T])(raw); DrawUI[A,B](); dst.DrawImage(img.SubImage(r),nil); img.DrawRectShader(w,h,s,opts); icon:=skin.Symbol(\""+long+"\"); img.Print(icon); png.DecodeConfig(f); vector.FillRect(dst,1,1,1,1,white,false) }")
	want := []string{"animation", "source", "dispatch", "draw", "region", "draw", "art", "type", "source", "vector"}
	var got []string
	for _, row := range rows {
		got = append(got, row[4])
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if rows[0][2] != "init" || !strings.Contains(rows[6][6], long) || rows[5][5] != "img.DrawRectShader" {
		t.Fatalf("wrong registration %+v", rows)
	}
}

func TestDebugTextIsNeverScalableText(t *testing.T) {
	rows := scanSource(t, "func draw(){ ebitenutil.DebugPrint(dst, caption); ebitenutil.DebugPrintAt(dst, caption, x, y); text.Draw(dst, caption, face, opts) }")
	if len(rows) != 3 || rows[0][4] != "debug type" || rows[1][4] != "debug type" || rows[2][4] != "type" {
		t.Fatalf("debug labels lost their bitmap classification: %v", rows)
	}
}
