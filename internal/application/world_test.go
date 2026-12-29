package application_test

import (
	"strconv"
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/testkit/leafkit"

	"inkwhisky/internal/application"
	"inkwhisky/internal/domain/trade"
	"inkwhisky/testkit"
)

// FR-024: the 23 numbers of the list add up to 339.
func TestTheMapOfTheWorld(t *testing.T) {
	t.Parallel()
	sum, lands := 0, testkit.Held().Distilleries.Countries()
	said := ""
	for _, p := range every(t, at(application.World, "")) {
		said += p.Says()
	}
	for _, c := range lands {
		sum += c.N
		if !strings.Contains(said, c.Name) || !strings.Contains(said, strconv.Itoa(c.N)) {
			t.Errorf("%s with %d is not on the page", c.Name, c.N)
		}
	}
	if len(lands) != 23 || sum != 339 {
		t.Errorf("%d countries with %d distilleries", len(lands), sum)
	}
	for i := range 2 {
		page(t, at(application.World, ""), to("world.named", i))
	}
}

// FR-025, FR-026, FR-027: six names beside six numbers at every scale; the line is a schematic, the Islands a custom.
func TestScotland(t *testing.T) {
	t.Parallel()
	for closer := range testkit.Book().Rack()["scotland.closer"].Most + 1 {
		for marks := range 2 {
			p := see(t, "page/scotland", to("scotland.closer", closer), to("scotland.marks", marks))
			if marks == 0 {
				holds(t, p, "Speyside", "Highland", "Lowland", "Islay", "Campbeltown", "Islands", "59", "54", "33", "11", "15", "Schematic")
			} else {
				holds(t, p, "working", "closed", "not known", "Schematic")
			}
		}
	}
	for _, d := range testkit.Held().Distilleries.Of("Islands") {
		holds(t, see(t, "distillery/"+d.ID), "Islands")
	}
	holds(t, see(t, "region/islands"), "15", "Highland")
}

// FR-028, FR-029: Islay has 11, Japan 12 with Karuizawa closed; each number on a map has its name on the same page.
func TestRegionsAndCountries(t *testing.T) {
	t.Parallel()
	for ref, n := range map[string]int{"region/islay": 11, "country/japan": 12} {
		p := see(t, ref)
		held := testkit.Held().Distilleries.Of("Islay")
		if n == 12 {
			held = testkit.Held().Distilleries.In("Japan")
		}
		if len(held) != n {
			t.Errorf("%s has %d", ref, len(held))
		}
		for _, d := range held {
			goes(t, p, "distillery/"+d.ID)
		}
	}
	holds(t, see(t, "country/japan"), "Karuizawa", "closed")
	for i := range 3 {
		for _, r := range ids("region") {
			see(t, "region/"+r, to("region.sort", i))
		}
	}
	inOrder(t, see(t, "region/islay", to("region.sort", 2)), "Ardbeg", "Bowmore", "Laphroaig")
}

// FR-030: what has no position that can be used is listed and stands on no map.
func TestNoPositionNoMark(t *testing.T) {
	t.Parallel()
	of := testkit.Held().Distilleries
	if n := len(of) - len(of.Placed()); n != 7 {
		t.Errorf("%d without a position", n)
	}
	if bowman := of.One("a-smith-bowman-distillery"); bowman == nil || bowman.Lat != nil {
		t.Errorf("A. Smith Bowman is %+v", bowman)
	}
	said := ""
	for _, p := range every(t, leads("country/united-states")) {
		said += p.Says()
	}
	if !strings.Contains(said, "A. Smith Bowman") {
		t.Error("a distillery with no mark is not listed")
	}
}

// FR-032, FR-033, FR-005: Talisker with the day its state was read; Kasauli's is not known; no capacity anywhere.
func TestOneDistillery(t *testing.T) {
	t.Parallel()
	holds(t, see(t, "distillery/talisker-distillery"), "working, read 8 December 2026", "Islands", "1830", "Talisker")
	unknown := 0
	for _, d := range testkit.Held().Distilleries {
		p := see(t, "distillery/"+d.ID)
		lacks(t, p, "Capacity")
		if d.State == trade.NotKnown {
			unknown++
			holds(t, p, "not known")
			lacks(t, p, "working, read")
		}
	}
	if unknown != 106 {
		t.Errorf("%d have a state that is not known", unknown)
	}
}

// FR-034: the years of one that is gone.
func TestADistilleryThatIsGone(t *testing.T) {
	t.Parallel()
	holds(t, see(t, "distillery/dallas-dhu-distillery"), "1899 founded", "closed 1983", "public since 1988")
	lacks(t, see(t, "distillery/karuizawa-distillery"), "public since")
}

// FR-034: on every closed one the words over and under the bar stand within the height the drawing is given at least.
func TestALifetimeStaysInItsRoom(t *testing.T) {
	t.Parallel()
	drawn := 0
	for _, id := range ids("distillery") {
		of, _ := testkit.Book().Leaf(leads("distillery/"+id), nil)
		for _, block := range of.Tall {
			d, is := block.(leaves.Draw)
			if !is {
				continue
			}
			drawn++
			for _, m := range d.What(leafkit.Room(900, float64(d.Low))) {
				if w, is := m.(leaves.Text); is && (w.Y-float64(w.Px) < 0 || w.Y > float64(d.Low)) {
					t.Errorf("%s: %q stands at %v of %d", id, w.Words, w.Y, d.Low)
				}
			}
		}
	}
	if drawn < 2 {
		t.Errorf("%d lifetimes are drawn", drawn)
	}
	t.Logf("%d lifetimes", drawn)
}

// FR-031, FR-035: every page of each list; 145 of 339 have both numbers and stand by either end.
func TestTheLists(t *testing.T) {
	t.Parallel()
	for _, view := range []string{"", "every", "founding", "closed", "registered"} {
		if len(every(t, at(application.Distilleries, view))) < 2 {
			t.Errorf("%q has one page", view)
		}
	}
	for i := range 2 {
		holds(t, see(t, "page/most", to("stills.fewest", i)), "145 of the 339")
	}
	inOrder(t, page(t, at(application.Distilleries, "founding")), "1518", "1585", "1689")
}

// FR-022, FR-023: a photograph of something else says so; Ireland and its kinds write whiskey.
func TestNamesAndPictures(t *testing.T) {
	t.Parallel()
	holds(t, see(t, "page/walls"), "Cognac: brandy, not whisky")
	holds(t, see(t, "country/ireland"), "whiskey")
	holds(t, see(t, "kind/pot-still"), "Irish whiskey")
	lacks(t, see(t, "distillery/karuizawa-distillery"), "say so")
}

// FR-036: "Differences only" leaves out the state of three that work.
func TestSideBySide(t *testing.T) {
	t.Parallel()
	three := leaves.At(application.Distilleries, application.CompareView, "ardbeg-distillery,lagavulin-distillery,laphroaig-distillery")
	holds(t, page(t, three), "State", "Founded", "Ardbeg", "Lagavulin", "Laphroaig", "What the page of each says.")
	lacks(t, page(t, three, to("compare.differ", 1)), "State")
	pick := func(slot string) leaves.Link {
		return leaves.Link{Subject: application.Distilleries, Place: leaves.Place{View: "pick", ID: "ardbeg-distillery,lagavulin-distillery", With: slot}}
	}
	holds(t, page(t, pick("0")), "Instead of Ardbeg")
	holds(t, page(t, pick("2")), "Add which one?")
	for _, wrong := range []string{"", "-1", "3"} {
		if _, has := testkit.Book().Leaf(pick(wrong), nil); has {
			t.Errorf("there is a place %q among two", wrong)
		}
	}
	if _, has := testkit.Book().Leaf(leaves.At(application.Distilleries, application.CompareView, "ardbeg-distillery,none"), nil); has {
		t.Error("one there is not can be compared")
	}
}

// FR-037: Ardbeg has 19 by strength, by name or by age; no price is anywhere.
func TestItsBottlings(t *testing.T) {
	t.Parallel()
	of := leaves.At(application.Distilleries, application.BottlesView, "ardbeg-distillery")
	if n := len(testkit.Held().Bottles.Of("ardbeg-distillery")); n != 19 {
		t.Errorf("Ardbeg has %d", n)
	}
	for i := range 3 {
		for _, p := range every(t, of, to("bottles.sort", i)) {
			holds(t, p, "%")
			lacks(t, p, "$", "Price", "price of")
		}
	}
}

// FR-038, FR-039: the bars of Scotland add up to 166 and 104; Ireland's fall has three dates and no line.
func TestRiseAndFall(t *testing.T) {
	t.Parallel()
	founded, shut := 0, 0
	for _, d := range testkit.Held().Roll.Decades("Scotland") {
		founded, shut = founded+d.Founded, shut+d.Shut
	}
	if founded != 166 || shut != 104 {
		t.Errorf("%d founded and %d closed", founded, shut)
	}
	holds(t, see(t, "page/rise"), "166", "104")
	inOrder(t, see(t, "page/ireland"), "1,228", "246", "32")
}

// FR-040, FR-041, FR-042: twelve engravings by name or by place; one beside a photograph, one with what became of it.
func TestBarnardsRound(t *testing.T) {
	t.Parallel()
	round := page(t, at(application.Barnard, ""))
	inOrder(t, round, "Ardbeg", "Bandon", "Ben Wyvis")
	inOrder(t, page(t, at(application.Barnard, ""), to("plates.sort", 1)), "Bandon", "Watercourse", "Ardbeg")
	goes(t, round, "person/barnard")
	holds(t, see(t, "plate/bowmore"), "1887", "A photograph of our time")
	alone := 0
	for _, p := range testkit.Held().Plates {
		says := see(t, "plate/"+p.ID)
		if !strings.Contains(says.Says(), "working now") && !strings.Contains(says.Says(), "closed") {
			t.Errorf("%s says neither what it is nor when it closed", p.ID)
		}
		if p.Now == "" {
			alone++
			holds(t, says, "No photograph of our time that may be shown is held.")
			lacks(t, says, "A photograph of our time")
		}
	}
	if len(testkit.Held().Plates) != 12 || alone == 0 {
		t.Errorf("%d engravings, %d alone", len(testkit.Held().Plates), alone)
	}
}
