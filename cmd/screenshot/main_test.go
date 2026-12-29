package main

import (
	"strings"
	"testing"

	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"

	"inkwhisky"
	"inkwhisky/internal/ui/shot"
	"inkwhisky/testkit"
)

// Every screen in both layouts over what is built in, each inspected against
// its drawing before it was kept (FR-001 to FR-003).
func TestTheScreensMatchTheirGoldens(t *testing.T) {
	about, err := screens.NewAbout(inkwhisky.Manifest, inkwhisky.Logo)
	if err != nil {
		t.Fatal(err)
	}
	shots, err := shot.Draw(testkit.Held(), testkit.Now, about, atlas.Pictures{Read: commonkit.Picture, Log: &commonkit.Log{}}, &commonkit.Log{})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range shots {
		t.Run(s.Name, func(t *testing.T) {
			t.Parallel()
			commonkit.Golden(t, strings.TrimSuffix(s.Name, ".png"), s.Image)
		})
	}
}

// Every screen opens its own page and not the front page in its place.
func TestEveryScreenHasItsPage(t *testing.T) {
	t.Parallel()
	for _, s := range shot.All(testkit.Book()) {
		if _, has := testkit.Book().Leaf(s.At, nil); has == (s.Name == "front") {
			t.Errorf("%s opens %v: %v", s.Name, s.At, has)
		}
	}
}
