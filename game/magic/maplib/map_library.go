package maplib

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Both apps use the Maps subdirectory of the HD profile, independently
// of the working directory and the game's save slots.
type MapLibrary string

const mapSuffix = ".mom-map"
const MapNameLimit = 40

func (lib MapLibrary) path(name string) (string, error) {
	if lib == "" {
		return "", errors.New("map folder unavailable")
	}
	if name == "" || strings.TrimSpace(name) != name || strings.HasPrefix(name, ".") || strings.ContainsAny(name, "/\\:") ||
		!utf8.ValidString(name) || utf8.RuneCountInString(name) > MapNameLimit || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return "", fmt.Errorf("use 1–%d characters without path separators or a leading dot", MapNameLimit)
	}
	return filepath.Join(string(lib), name+mapSuffix), nil
}

func (lib MapLibrary) Names() ([]string, error) {
	entries, err := os.ReadDir(string(lib))
	if errors.Is(err, os.ErrNotExist) && lib != "" {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, entry := range entries {
		if name, ok := strings.CutSuffix(entry.Name(), mapSuffix); ok && entry.Type().IsRegular() {
			if _, err := lib.path(name); err == nil {
				out = append(out, name)
			}
		}
	}
	return out, nil
}

func (lib MapLibrary) Load(name string) (*WorldLayout, error) {
	path, err := lib.path(name)
	if err != nil {
		return nil, err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	const limit = 2 << 20
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, errors.New("expected a regular map file under 2 MB")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	var w WorldLayout
	decoder := json.NewDecoder(bytes.NewReader(b))
	decoder.DisallowUnknownFields()
	if len(b) > limit || decoder.Decode(&w) != nil || decoder.Decode(new(any)) != io.EOF {
		return nil, errors.New("incomplete or unrecognized map file")
	}
	if err := w.Validate(); err != nil {
		return nil, err
	}
	return &w, nil
}

// Save publishes a complete file. A new name never replaces an existing
// file (including case-insensitive matches on the default macOS volume).
func (lib MapLibrary) Save(name string, w *WorldLayout, replace bool) error {
	path, err := lib.path(name)
	if err != nil {
		return err
	}
	if err := w.Validate(); err != nil {
		return err
	}
	if err := os.MkdirAll(string(lib), 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(string(lib), ".map-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	err = json.NewEncoder(tmp).Encode(w)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if !replace {
		return os.Link(tmp.Name(), path)
	}
	return os.Rename(tmp.Name(), path)
}
