// Command screenshot draws the app's screens on a computer, for the pictures
// in the README and on the project site:
//
//	go run ./cmd/screenshot -out docs
//	go run ./cmd/screenshot -out docs/screens -only pot,barnard
//
// The folder must exist.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"remarkablepro-common/infrastructure/clock"
	"remarkablepro-common/infrastructure/pngfile"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"

	"inkwhisky"
	"inkwhisky/internal/infrastructure/packed"
	"inkwhisky/internal/ui/shot"
)

func main() {
	out := flag.String("out", ".", "the folder the pictures are written to")
	day := flag.String("day", "", "the day they are drawn as on, such as 2026-12-28; today without one")
	only := flag.String("only", "", "the names of the pictures to draw, with commas between them; all without one")
	flag.Parse()
	names := strings.Split(*only, ",")
	wants := func(name string) bool { return *only == "" || slices.Contains(names, name) }
	if err := run(*out, *day, wants); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(out, day string, wants func(name string) bool) error {
	today, err := clock.On(day)
	if err != nil {
		return err
	}
	about, err := screens.NewAbout(inkwhisky.Manifest, inkwhisky.Logo)
	if err != nil {
		return fmt.Errorf("about: %w", err)
	}
	held, err := packed.Load()
	if err != nil {
		return err
	}
	shots, err := shot.Draw(held, today, about, atlas.Pictures{Read: packed.Picture, Log: log.Default()}, log.Default(), wants)
	if err != nil {
		return err
	}
	for _, sh := range shots {
		path := filepath.Join(out, sh.Name)
		if err := pngfile.Save(path, sh.Image); err != nil {
			return err
		}
		fmt.Println("wrote", path)
	}
	return nil
}
