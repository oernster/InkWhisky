// Package fit goes everywhere in the app that a tap leads and holds what stands there to its place.
package fit

import (
	"testing"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/testkit/leafkit"
	"remarkablepro-common/ui/leaf"
	"remarkablepro-common/ui/screens"

	"inkwhisky"
	"inkwhisky/internal/application"
	"inkwhisky/internal/ui/look"
	"inkwhisky/testkit"
)

// leastPages is how many pages there are at the least, so that a way that was lost is seen.
const leastPages = 1000

// picked are the two comparisons from which another distillery is chosen in this walk: every comparison leads to
// such a list, so with all of them there would be millions of pages.
var picked = map[string]bool{"ardbeg-distillery,lagavulin-distillery": true, "ardbeg-distillery,lagavulin-distillery,laphroaig-distillery": true}

func overAgain(at leaves.Link) bool {
	return at.Subject == application.Distilleries && at.View == "pick" && !picked[at.ID]
}

// FR-005, FR-015, FR-018, NFR-LEGIBLE-001: every page in both layouts holds its words, none is a dead end and
// nothing leads to nowhere.
func TestEveryPageFits(t *testing.T) {
	leafkit.Crawl{Book: testkit.Book(), Name: application.Name, Motto: application.Motto, Kinds: []string{"Sources", "Measured", "Worked out", "Schematic", diary.Yours}, Least: leastPages, Fronts: testkit.Fronts(), Leaves: overAgain}.Everywhere(t)
}

// FR-004: what About says of the app and its sources ends above Back, with a blank strip between them.
func TestAboutEndsAboveBack(t *testing.T) {
	info, err := screens.NewInfo(screens.Files{
		Manifest: inkwhisky.Manifest, Logo: inkwhisky.Logo, Subtitle: application.Motto, Version: inkwhisky.Version,
		Licence: inkwhisky.Licence, Address: inkwhisky.LicenceAddress, Credits: look.Credits,
	})
	if err != nil {
		t.Fatal(err)
	}
	atlaskit.Over(t, 1, func(f atlaskit.Fit, l surface.Layout, _ int) {
		f.About(leaf.New(l, f.Fonts, info.About, application.Motto, leafkit.Grey).Painter, info.About)
	})
}
