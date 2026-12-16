package main

import (
    "fmt"
    "io"
    "log"
    "os"
    "path/filepath"
    "strings"
)

func applicationSupport() (string, error) {
    return supportForEdition(edition)
}

func supportForEdition(edition string) (string, error) {
    root, err := os.UserConfigDir()
    if err != nil {
        return "", err
    }
    name := "Master of Magic"
    if edition == "HD" { name += " HD" }
    return filepath.Join(root, name), nil
}

// Finder launches an app with no useful working directory. Keep the existing
// relative save slots in Application Support. Command-line builds are unchanged.
func configureMacBundle(config *GameConfig) error {
    exe, err := os.Executable()
    if err != nil {
        return err
    }
    contents := filepath.Dir(filepath.Dir(exe))
    if filepath.Base(contents) != "Contents" || !strings.HasSuffix(filepath.Dir(contents), ".app") {
        return nil
    }

    support, err := applicationSupport()
    if err != nil {
        return err
    }
    saves := filepath.Join(support, "Saves")
    if err := os.MkdirAll(saves, 0700); err != nil {
        return err
    }
    // Keep one launch's diagnostics, including the driver actually in use.
    if file, err := os.OpenFile(filepath.Join(support, "Latest.log"), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600); err == nil {
        log.SetOutput(io.MultiWriter(os.Stderr, file))
    } else {
        log.Printf("Unable to open game log: %v", err)
    }

    if config.DataPath == "" {
        config.DataPath = filepath.Join(contents, "Resources", "GameData")
    } else if config.DataPath, err = filepath.Abs(config.DataPath); err != nil {
        return err
    }
    if config.LoadSave != "" && filepath.Dir(config.LoadSave) != "." {
        if config.LoadSave, err = filepath.Abs(config.LoadSave); err != nil {
            return err
        }
    }
    if err := os.Chdir(saves); err != nil {
        return fmt.Errorf("open save folder: %w", err)
    }
    log.Printf("Saves: %s", saves)
    return nil
}
