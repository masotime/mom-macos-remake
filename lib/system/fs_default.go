//go:build !js
package system

import (
    "io"
    "io/fs"
    "os"
    "path/filepath"
)

type StandardFS struct {
}

func (standard *StandardFS) Create(name string) (io.WriteCloser, error) {
    return os.Create(name)
}

// SaveAtomic preserves the old campaign until all compressed blocks have
// reached disk. Keep the temporary file beside its destination.
func (standard *StandardFS) SaveAtomic(name string, encode func(io.Writer) error) error {
    file, err := os.CreateTemp(filepath.Dir(name), ".saving-*.magic-save")
    if err != nil { return err }
    defer os.Remove(file.Name())
    if err = encode(file); err == nil { err = file.Sync() }
    closeErr := file.Close()
    if err != nil { return err }
    if closeErr != nil { return closeErr }
    return os.Rename(file.Name(), name)
}

func (standard *StandardFS) Open(name string) (fs.File, error) {
    return os.Open(name)
}

func (standard *StandardFS) Remove(name string) error {
    return os.Remove(name)
}

func (standard *StandardFS) MaybeDownload(name string) {
    // nothing
}

var _ WriteableFS = (*StandardFS)(nil)

func MakeFS() WriteableFS {
    return &StandardFS{}
    // return NewMemFS()
}
