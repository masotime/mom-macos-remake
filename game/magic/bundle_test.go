package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSessionLogRetainsOnePreviousLaunch(t *testing.T) {
	dir := t.TempDir()
	for _, text := range []string{"first", "second", "third"} {
		f, err := openSessionLog(dir)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.WriteString(text); err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 2 {
		t.Fatalf("expected two log files, got %v, err %v", files, err)
	}
	for name, want := range map[string]string{"Latest.log": "third", "Previous.log": "second"} {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || string(got) != want {
			t.Fatalf("%s = %q, err %v, want %q", name, got, err, want)
		}
	}
}
