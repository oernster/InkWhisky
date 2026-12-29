// Package speed times the pages; it holds no checks.
package speed

import (
	"fmt"
	"log"
	"testing"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/infrastructure/qtfb"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/leaf"
	"remarkablepro-common/ui/screens"

	"inkwhisky/internal/infrastructure/packed"
	"inkwhisky/internal/ui/look"
	"inkwhisky/internal/ui/shot"
	"inkwhisky/testkit"
)

// NFR-SPEED-001: from a tap to the frame handed to AppLoad, each picture read for the first time.
func BenchmarkPages(b *testing.B) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		b.Fatal(err)
	}
	size := look.Size()
	panel := make([]byte, qtfb.Bytes(size))
	for _, s := range shot.All(testkit.Book()) {
		d := s.Desk(testkit.Held(), testkit.Now, log.Default())
		for l, turn := range map[surface.Layout]qtfb.Turn{surface.Portrait: qtfb.TurnNone, surface.Landscape: qtfb.TurnLeft} {
			b.Run(fmt.Sprintf("%s/%s", s.Name, l), func(b *testing.B) {
				for b.Loop() {
					painters := look.Painters(fonts, screens.About{}, atlas.Pictures{Read: packed.Picture, Log: log.Default()})
					p := map[surface.Layout]*leaf.Painter{surface.Portrait: painters.Portrait, surface.Landscape: painters.Landscape}[l]
					if err := qtfb.Pack(panel, leaf.Shown(d, p, "").Frame, size, turn); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
