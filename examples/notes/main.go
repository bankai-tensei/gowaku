// Command notes is a notebook application: a
// folder of plain text notes with search, tabs and windows, vertical and
// horizontal writing, ruby in the notation of Aozora Bunko, autosave, menus,
// a command palette and file drops.
//
//	notes                      opens the windows of the last session, or the notebook
//	notes -config DIR          keeps the settings and the session in DIR, as tests do
//	notes -demo                runs on a sample notebook in memory, saving nothing
//	notes -quit-after 5s       quits on its own
//
// It uses only the public packages of gowaku, so a copy of this folder builds in
// a module of its own.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/bankai-tensei/gowaku"
	"github.com/bankai-tensei/gowaku/examples/notes/store"
)

func main() {
	config := flag.String("config", "", "the folder of the settings and the session; empty uses the usual one")
	demo := flag.Bool("demo", false, "run on a sample notebook in memory")
	quitAfter := flag.Duration("quit-after", 0, "quit after this long; 0 waits for the windows to close")
	flag.Parse()
	if *quitAfter > 0 {
		time.AfterFunc(*quitAfter, gowaku.Quit)
	}

	a := newDemoApp()
	if !*demo {
		var err error
		if a, err = openApp(*config); err != nil {
			log.Fatal(err)
		}
	}
	if err := run(a); err != nil {
		log.Fatal(err)
	}
}

// openApp opens the store in dir, or in the usual place.
func openApp(dir string) (*app, error) {
	if dir == "" {
		var err error
		if dir, err = store.DefaultDir(); err != nil {
			base, err := os.UserConfigDir()
			if err != nil {
				return nil, fmt.Errorf("notes: no folder for the settings: %w", err)
			}
			dir = filepath.Join(base, "gowaku-notes")
		}
	}
	st, err := store.Open(dir)
	if err != nil {
		return nil, err
	}
	d := disk{read: store.ReadDoc, write: store.WriteDoc}
	return newApp(st, d, gowakuShell{}, func(dir string) notebook { return store.Library{Dir: dir} }), nil
}

// run runs the windows of a until the last closes.
func run(a *app) error {
	first := a.restore()
	go func() {
		for range time.Tick(time.Second) {
			gowaku.Post(a.tick)
		}
	}()
	return gowaku.Run(gowaku.App{
		Title: first.windowTitle(), Width: windowWidth, Height: windowHeight,
		// The words of the library follow appLocale, not the OS.
		Locale:  appLocale,
		Home:    windowView{model: first},
		OnClose: func() { a.windowClosed(first) },
	})
}
