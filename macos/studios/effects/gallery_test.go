package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/studio"
)

func TestCatalog(t *testing.T) {
	var takes []studio.Take
	for _, e := range append(append(combat.SpellsForPreview(), combat.Abilities()...), combat.Statuses()...) {
		for v := range e.Variants() {
			takes = append(takes, studio.Take{Preview: combat.Preview{Effect: e, Variant: v}})
		}
	}
	entries := catalog(takes)
	i := 0
	for _, e := range entries {
		for _, v := range e.Variants {
			p := takes[i].Preview
			if e.Name != p.Name || e.Scope != p.Scope || v.Name != p.Variants()[p.Variant] || len(v.Stops) < 3 {
				t.Fatal("bad entry", e.Name, i)
			}
			for j, stop := range v.Stops {
				if stop.Key != frameKey(i, j) || stop.Frame != p.Moments()[j].Frame {
					t.Fatal("bad link", i, j)
				}
			}
			i++
		}
	}
	if i != len(takes) || len(entries) != 160 {
		t.Fatal(i, len(entries))
	}
	dir := t.TempDir()
	if err := publish(dir, takes); err != nil {
		t.Fatal(err)
	}
	if err := publish(dir, takes); !os.IsExist(err) {
		t.Fatal("overwrote previous page")
	}
	src, err := os.ReadFile(filepath.Join(dir, "index.html"))
	if err != nil || !strings.Contains(string(src), "\"Warp Creature\"") || !strings.Contains(string(src), "\"000-00\"") || strings.Contains(string(src), "ZgotmplZ") {
		t.Fatal("missing gallery data", err)
	}
}
