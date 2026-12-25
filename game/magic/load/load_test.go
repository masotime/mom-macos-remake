package load

import (
    "os"
    "testing"
    "bytes"
    "io"
)

func BenchmarkGzipLoadFunction(bench *testing.B) {
    file, err := os.Open("files/save1.gam.gz")
    if err != nil {
        bench.Fatal(err)
    }
    defer file.Close()

    var buffer bytes.Buffer
    _, err = io.Copy(&buffer, file)
    if err != nil {
        bench.Fatal(err)
    }

    bench.ResetTimer()
    for bench.Loop() {
        _, err = LoadSaveGame(bytes.NewReader(buffer.Bytes()))
        if err != nil {
            bench.Fatal(err)
        }
    }
}

/*
func BenchmarkUncompressedLoadFunction(bench *testing.B) {
    file, err := os.Open("files/save1.gam")
    if err != nil {
        bench.Fatal(err)
    }

    var buffer bytes.Buffer
    _, err = io.Copy(&buffer, file)
    if err != nil {
        bench.Fatal(err)
    }

    bench.ResetTimer()
    for bench.Loop() {
        _, err = LoadSaveGame(bytes.NewReader(buffer.Bytes()))
        if err != nil {
            bench.Fatal(err)
        }
    }
}
*/

func TestSignedFameInWizardRecord(t *testing.T) {
    for _, fame := range []int{-3, -1, 0, 21, 301} {
        record := make([]byte, 1224)
        record[0x24], record[0x25] = byte(fame), byte(fame >> 8)
        wizard, err := loadPlayerData(bytes.NewReader(record))
        if err != nil || int(wizard.Fame) != fame {
            t.Fatalf("fame %d read as %d, %v", fame, wizard.Fame, err)
        }
        var out bytes.Buffer
        if err := writePlayerData(&out, &wizard); err != nil || !bytes.Equal(out.Bytes(), record) {
            t.Fatal("failed to round-trip synthetic wizard record", fame, err)
        }
    }
}
