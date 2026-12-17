package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestPrivateViewer(t *testing.T) {
	for _, film := range []bool{false, true} {
		path := filepath.Join(t.TempDir(), "poses.html")
		a := actor{Name: "Someone's </script> test"}
		a.Classic[0] = []byte("synthetic")
		a.HD[0] = []byte("generated")
		c := comparison{Cast: []actor{a}, Ticks: ticks[:], Film: film}
		if err := c.write(path); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(b, []byte(a.Name)) || bytes.Contains(b, []byte("href=\"Banishment.mp4\"")) != film {
			t.Fatal("unsafe name or incorrect movie link")
		}
		_, after, ok := bytes.Cut(b, []byte("const data = "))
		if !ok {
			t.Fatal("no local data")
		}
		var rows []actor
		if err := json.NewDecoder(bytes.NewReader(after)).Decode(&rows); err != nil {
			t.Fatal(err)
		}
		if len(rows) != 1 || rows[0].Name != a.Name || !bytes.Equal(rows[0].Classic[0], a.Classic[0]) || !bytes.Equal(rows[0].HD[0], a.HD[0]) {
			t.Fatal("lost an image or wizard name")
		}
		if err := c.write(path); !errors.Is(err, os.ErrExist) {
			t.Fatal("existing comparison can be overwritten", err)
		}
	}
}
