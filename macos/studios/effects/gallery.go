package main

import (
	_ "embed"
	"fmt"
	"html/template"
	"os"
	"path/filepath"

	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/studio"
)

//go:embed gallery.html
var page string

type stop struct {
	Key, Label string
	Frame      int
}
type outcome struct {
	Name  string
	Stops []stop
}
type entry struct {
	Name, Tab, School string
	Scope             combat.EffectScope
	Variants          []outcome
}

func frameKey(take, mark int) string { return fmt.Sprintf("%03d-%02d", take, mark) }

// Use the exact same sequence as the renderer, including filtered runs.
// Only labels and thumbnail IDs go into the page. It opens via file://.
func catalog(takes []studio.Take) []entry {
	var list []entry
	for i, t := range takes {
		p := t.Preview
		if p.Variant == 0 {
			e := entry{Name: p.Name, Tab: "Spells", School: p.Realm.String(), Scope: p.Scope}
			switch p.Scope {
			case combat.Technique:
				e.Tab, e.School = "Abilities", ""
			case combat.Persistent:
				e.Tab = "Status"
			}
			list = append(list, e)
		}
		e := &list[len(list)-1]
		v := outcome{Name: p.Variants()[p.Variant]}
		for j, m := range p.Moments() {
			v.Stops = append(v.Stops, stop{frameKey(i, j), m.Label, m.Frame})
		}
		e.Variants = append(e.Variants, v)
	}
	return list
}

func publish(dir string, takes []studio.Take) error {
	layout, err := template.New("studio").Parse(page)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "index.html")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	err = layout.Execute(f, catalog(takes))
	closed := f.Close()
	if err != nil {
		return err
	}
	if closed == nil {
		fmt.Println(path)
	}
	return closed
}
