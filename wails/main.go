package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"

	"github.com/maxachis/book-tracker/wails/service"
	"github.com/maxachis/book-tracker/wails/store"
	"github.com/maxachis/book-tracker/wails/update"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

// version is the release version baked in at build time:
// -ldflags "-X main.version=X.Y.Z". Local builds report "dev" and never self-update.
var version = "dev"

// resolveExecutable returns the running exe's real path, so the update swap
// targets the file itself rather than a symlink to it.
func resolveExecutable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(exe)
}

func main() {
	dbPath, err := store.DefaultDBPath()
	if err != nil {
		log.Fatalf("resolve db path: %v", err)
	}
	s, err := store.Open(dbPath)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer s.Close()

	app := NewApp(service.New(s))

	exe, err := resolveExecutable()
	if err != nil {
		// Without our own path we cannot swap the exe; run without updates.
		log.Printf("updates disabled: resolve executable: %v", err)
	} else {
		update.CleanupLeftovers(exe)
		app.setupUpdates(update.Options{
			Running:  version,
			Exe:      exe,
			Releases: update.NewClient(update.ClientOptions{Repo: update.Repo}),
		})
	}

	err = wails.Run(&options.App{
		Title:            "Book Tracker",
		Width:            1024,
		Height:           768,
		AssetServer:      &assetserver.Options{Assets: assets},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.startup,
		Bind:             []interface{}{app},
	})
	if err != nil {
		log.Fatalf("wails run: %v", err)
	}
}
