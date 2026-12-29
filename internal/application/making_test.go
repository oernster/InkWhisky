package application_test

import (
	"regexp"
	"testing"

	"remarkablepro-common/application/leaves"

	"inkwhisky/internal/application"
	"inkwhisky/testkit"
)

// heat is a figure of degrees or of strength, which no page of the making may show.
var heat = regexp.MustCompile(`\d ?°|\d ?% (ABV|abv)`)

// FR-043, FR-044: eight steps with no temperature; Malting leads to Highland Park.
func TestTheSteps(t *testing.T) {
	t.Parallel()
	steps := ids("step")
	if len(steps) != 8 {
		t.Errorf("%d steps", len(steps))
	}
	for _, id := range steps {
		if hot := heat.FindString(see(t, "step/"+id).Says()); hot != "" {
			t.Errorf("%s says %q", id, hot)
		}
	}
	led := false
	for _, id := range steps {
		for _, a := range see(t, "step/"+id).Acts {
			led = led || a.Link == leads("distillery/highland-park-distillery")
		}
	}
	if !led {
		t.Error("no step leads to Highland Park")
	}
}

// FR-045, FR-046: ten grains for 2024 by harvest or by name; barley by year from 1961; two side by side.
func TestTheGrains(t *testing.T) {
	t.Parallel()
	if n := len(testkit.Held().Crops); n != 10 {
		t.Errorf("%d grains", n)
	}
	holds(t, see(t, "page/grains"), "2024", "Maize", "Barley")
	inOrder(t, see(t, "page/grains"), "Maize", "Barley")
	inOrder(t, see(t, "page/grains", to("grains.named", 1)), "Barley", "Maize")
	holds(t, see(t, "subject/barley"), "1961", "2024")
	last := len(testkit.Held().Crops) - 1
	for i := range last + 1 {
		see(t, "page/crops", to("crops.one", i), to("crops.other", last-i))
	}
}

// FR-047 to FR-049: each still cut open is a schematic with no measure, heat, time or strength.
func TestTheStills(t *testing.T) {
	t.Parallel()
	never := regexp.MustCompile(`\d ?(°|%|cm|mm|litres|L\b|minutes|hours)`)
	for _, ref := range []string{"page/pot", "page/column"} {
		p := see(t, ref)
		holds(t, p, "Schematic")
		if found := never.FindString(p.Says()); found != "" {
			t.Errorf("%s says %q", ref, found)
		}
	}
	goes(t, page(t, at(application.Stills, "")), "page/pot", "page/column", "page/safe-ardbeg")
	holds(t, see(t, "page/safe-ardbeg"), "Spirit safe")
	goes(t, see(t, "page/safe-ardbeg"), "distillery/ardbeg-distillery")
}

// FR-050 to FR-054: the butt with both of its sizes, the sum of the hogsheads, the oaks and no cask called a whole
// maturing.
func TestTheCasks(t *testing.T) {
	t.Parallel()
	holds(t, see(t, "cask/butt"), "477 to 491 litres", "600 litres for sherry on another page")
	holds(t, page(t, at(application.Casks, "")), "500 L or 600 L")
	holds(t, see(t, "page/hogshead"), "5 × 200 = 1,000 L", "4 × 250 = 1,000 L", "Both sizes are about")
	holds(t, see(t, "page/oaks"), "Quercus alba", "Quercus robur")
	if n := len(ids("cask")); n != 16 {
		t.Errorf("%d casks", n)
	}
	for _, id := range ids("cask") {
		see(t, "cask/"+id)
	}
	if len(every(t, leads("page/oakchem"))) < 2 {
		t.Error("the oaks have one page of compounds")
	}
}

// FR-055, FR-075: the cell of 20 °C and 60%; the page says that it is of rum in Cuba.
func TestTheAngelsShare(t *testing.T) {
	t.Parallel()
	holds(t, page(t, at(application.Time, "")), "6.25", "rum")
	if v, err := testkit.Held().Sets.Share(20, 60); err != nil || v != 6.25 {
		t.Errorf("the cell is %v, %v", v, err)
	}
}

// FR-056, FR-057, FR-058: eight years of what was measured, one thing at a time as well; what is left; the walls.
func TestEightYears(t *testing.T) {
	t.Parallel()
	years := see(t, "page/years")
	holds(t, years, "1908", "bourbon", "rye")
	for name := range years.Ways {
		if name == "" {
			t.Error("a button has no words")
		}
	}
	holds(t, see(t, "page/glow"), "Lovibond")
	holds(t, see(t, "page/left"), "65%", "52%")
	holds(t, see(t, "page/walls"), "Cognac")
	if _, has := testkit.Book().Leaf(leaves.At(application.Time, "years", "none"), nil); has {
		t.Error("a thing never measured has a page")
	}
}
