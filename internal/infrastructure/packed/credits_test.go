package packed

import (
	"regexp"
	"testing"
)

// leftover is what a page of Wikimedia Commons puts round a name that is no part of it.
var leftover = regexp.MustCompile(`(?i)creator:|user:|file:|\btalk\b|https?:|unidentified|unknown|\.(jpe?g|png|svg|tiff?)\b|\(\d{4}`)

// FR-011: a photograph names its maker and nothing else.
func TestAMakerIsAName(t *testing.T) {
	t.Parallel()
	for _, planted := range []string{"Woodenquaich Creator:Stewart McCarroll", "Unidentified", "Alfred Barnard (1837-1918)", "Oak-quaich.jpg"} {
		if !leftover.MatchString(planted) {
			t.Errorf("%q passes for a name", planted)
		}
	}
	held, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range held.Almanac.Gallery.All() {
		if maker := p.Picture.Maker; maker == "" || leftover.MatchString(maker) {
			t.Errorf("%s is credited to %q", p.ID, maker)
		}
	}
}
