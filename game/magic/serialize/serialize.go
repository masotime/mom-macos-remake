package serialize

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"time"
)

type SaveMetadata struct {
	Version int       `json:"version"`
	Date    time.Time `json:"date"`
	Name    string    `json:"name"`
}

// Read through EOF. The JSON decoder can return a complete campaign
// before gzip has verified the final block or the checksum.
func Decode(src io.Reader, dst any) error {
	r, err := gzip.NewReader(bufio.NewReader(src))
	if err != nil {
		return err
	}
	defer r.Close()
	decoder := json.NewDecoder(r)
	if err = decoder.Decode(dst); err != nil {
		return err
	}
	if err = decoder.Decode(new(json.RawMessage)); err == nil {
		return errors.New("extra data after campaign")
	}
	if err != io.EOF {
		return err
	}
	return nil
}

func LoadMetadata(where fs.FS, path string) (SaveMetadata, bool) {
	file, err := where.Open(path)
	if err != nil {
		return SaveMetadata{}, false
	}
	defer file.Close()
	var header struct {
		Metadata *SaveMetadata `json:"metadata"`
	}
	if err := Decode(file, &header); err != nil || header.Metadata == nil {
		return SaveMetadata{}, false
	}
	return *header.Metadata, true
}
