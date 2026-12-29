// Command inkwhisky is the composition root: it builds every adapter, hands them to the run loop and owns nothing
// else.
package main

import (
	"context"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/infrastructure/awake"
	"remarkablepro-common/infrastructure/clock"
	"remarkablepro-common/infrastructure/launch"
	"remarkablepro-common/infrastructure/notebooks"
	"remarkablepro-common/infrastructure/records"
	"remarkablepro-common/infrastructure/shelf"
	"remarkablepro-common/infrastructure/statefile"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/leaf"
	"remarkablepro-common/ui/screens"

	"inkwhisky"
	"inkwhisky/internal/application"
	"inkwhisky/internal/infrastructure/packed"
	"inkwhisky/internal/ui/look"
)

const (
	appName         = "inkwhisky"
	stateFile       = "state.json"
	instrumentsFile = "instruments.json"
	notesDir        = "notes"
	journalFile     = "journal.json"
	// copiesDir is where copies of what the reader wrote are, in the home folder.
	copiesDir = "inkwhisky-journal"
	// stateFormat versions the state file and that of the instruments.
	stateFormat = 1
)

func main() {
	os.Exit(run())
}

func run() int {
	// The window keeps the portrait size, the panel's own shape (FR-008).
	session, ok := launch.Start(appName, inkwhisky.Version, look.Size())
	if !ok {
		return 1
	}
	defer session.End()
	log := session.Log

	// From here only what is built into the binary can end the run.
	info, err := screens.NewInfo(screens.Files{
		Manifest: inkwhisky.Manifest, Logo: inkwhisky.Logo, Subtitle: application.Motto, Version: inkwhisky.Version,
		Licence: inkwhisky.Licence, Address: inkwhisky.LicenceAddress, Credits: look.Credits,
	})
	if err != nil {
		log.Printf("about: %v", err)
	}
	fonts, err := canvas.NewFonts()
	if err != nil {
		log.Printf("%v", err)
		return 1
	}
	held, err := packed.Load()
	if err != nil {
		log.Printf("%v", err)
		return 1
	}
	pictures := atlas.Pictures{Read: packed.Picture, Log: log}
	home, err := os.UserHomeDir()
	if err != nil {
		log.Printf("the home folder: %v", err)
	}
	notes := notebooks.In(filepath.Join(session.Config, notesDir), log)
	book := application.New(held, diary.Deps{
		Store: records.At(filepath.Join(session.Config, journalFile)), Books: notes, Copies: records.CopiesIn(filepath.Join(home, copiesDir), application.Name, log), Today: clock.Today, Log: log,
	})
	desk := leaves.Open(book, statefile.New[application.Settings](filepath.Join(session.Config, instrumentsFile), stateFormat),
		statefile.New[worded.State[leaves.Page]](filepath.Join(session.Config, stateFile), stateFormat), notes, log)
	book.Unwrites(desk.Unwrite)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	leaf.Run(leaf.Deps{
		Tablet: loop.Tablet{
			Stock: shelf.Open(session.Cache, inkwhisky.Agent(), log), Has: atlas.Has(fonts), Log: log, Screen: session.Screen,
			After: time.After, Awake: awake.New(appName, log).Hold, Info: info,
		},
		Fault: "InkWhisky has a fault", Desk: desk, Painters: look.Painters(fonts, info.About, pictures),
	}).Run(ctx)
	return 0
}
