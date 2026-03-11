package web

import (
    "encoding/json"
    "os"
    "path/filepath"
)

type ViteManifest map[string]struct {
    File string `json:"file"`
}

var Manifest ViteManifest

func LoadViteManifest() error {
    f, err := os.ReadFile(filepath.Join("web/static/.vite/manifest.json"))
    if err != nil {
        return err
    }
    var m ViteManifest
    if err := json.Unmarshal(f, &m); err != nil {
        return err
    }
    Manifest = m
    return nil
}

func ViteAsset(file string) string {
    if entry, ok := Manifest[file]; ok {
        return "/static/" + entry.File
    }
    return "/static/" + file
}
