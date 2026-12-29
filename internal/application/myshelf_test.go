package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/testkit/leafkit"

	"inkwhisky/internal/application"
	"inkwhisky/testkit"
)

// FR-096: a bottle is open, closed or empty as the reader says. A tap on what it is takes that back.
func TestABottle(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.SomeMonths()...)
	r := reads(t, m, mine(application.MyBottle, opened, "")).Sees("43%", "70 cl", "nothing, a gift", "About Dallas Dhu").Tap("Empty")
	if of := kept(t, m, opened).Facts["state"]; of != application.Empty {
		t.Errorf("it is %q", of)
	}
	if r.Tap("Empty"); kept(t, m, opened).Facts["state"] != "" {
		t.Error("a tap on what it is does not take it back")
	}
	r.Tap("What I paid").Types("TWO EGGS").Sees("TWO EGGS").Tap("The shelf").Sees("not written down")
}

// FR-096: the shelf has every bottle, by its day or by how it is; an empty one says so. It never says how much is left.
func TestTheShelf(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.SomeMonths()...)
	first := func(r *leafkit.Reader) string {
		for _, a := range leafkit.Of(r.Leaf()).Acts {
			if a.Link.View == application.MyBottle {
				return a.Link.ID
			}
		}
		return ""
	}
	r := reads(t, m, mine(application.ShelfView, 0, "")).Sees("latest first", "How much is left is not drawn.")
	if first(r) != "10" {
		t.Errorf("by day %s is the first", first(r))
	}
	on(r, r.Tap("Sort by state").Sees("open, closed, empty").At)
	at := func(no string) int {
		return slices.IndexFunc(leafkit.Of(r.Leaf()).Acts, func(a leaves.Act) bool { return a.Link.View == application.MyBottle && a.Link.ID == no })
	}
	if at("10") > at("12") || at("12") > at("14") || at("14") > at("15") {
		t.Error("by state they are not open, closed, empty and last those that say nothing")
	}
	r.Tap("Sort by day").Sees("latest first")
	one := reads(t, testkit.Wrote(entry(1, application.MyBottle)), mine(application.ShelfView, 0, "")).Sees("not written down").Misses("page 1 of")
	if one.Offers("Sort by state") {
		t.Error("one bottle is offered to be sorted")
	}
	reads(t, testkit.Wrote(), mine(application.ShelfView, 0, "")).Sees("No bottle on it yet")
	var many []record.Entry
	for i := range 20 {
		many = append(many, entry(i+1, application.MyBottle, "strength", "100", "volume", "70"))
	}
	reads(t, testkit.Wrote(many...), mine(application.ShelfView, 0, "")).Sees("page 1 of 2")
}

// FR-102: the map has a mark for each distillery that the reader wrote of and none for one whose place is not known.
func TestMyMap(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.SomeMonths()...)
	r := reads(t, m, mine(application.MapView, 0, "")).Sees("Scotland", "Elsewhere", "a visit and a note", "visited 21 August 2026", "you wrote a note", "page 1 of 2")
	r.Tap("My whisky")
	visit := func(name string) record.Entry { return entry(1, application.MyVisit, "distillery", name) }
	map1 := func(all ...record.Entry) *leafkit.Reader {
		return reads(t, testkit.Wrote(all...), mine(application.MapView, 0, ""))
	}
	map1().Sees("No distillery yet")
	map1(visit("Dallas Dhu")).Sees("Scotland", "visited 26 December 2026").Misses("Elsewhere")
	map1(visit("Yamazaki")).Sees("Elsewhere").Misses("Scotland")
	map1(entry(1, application.MyNote, "distillery", "Hollow Barn")).Sees("Hollow Barn", "no place known", "None of them has a place").Misses("Elsewhere", "Scotland")
	map1(entry(1, application.MyNote, "distillery", "Talisker")).Sees("a note of 26 December 2026")
	map1(entry(1, application.MyVisit)).Sees("No distillery yet") // nobody can say where
	bare := entry(1, application.MyVisit).Writing(diary.Name, testkit.Typed("AN OLD MILL"))
	map1(bare).Sees("AN OLD MILL")
}

// FR-102: where many distilleries stand on the map, the numbers are those of the rows beside it.
func TestACrowdedMap(t *testing.T) {
	t.Parallel()
	const few, many = 20, 60
	names := func(n int) (all []record.Entry) {
		for _, d := range testkit.Held().Distilleries.In("Scotland").Placed()[:n] {
			i := slices.IndexFunc(testkit.Held().Almanac.Things, func(one almanac.Thing) bool { return one.Sort == "distillery" && one.ID == d.ID })
			all = append(all, entry(len(all)+1, application.MyVisit, "distillery", testkit.Held().Almanac.Things[i].Name))
		}
		return all
	}
	numbers := func(n, from int) (found int) {
		at := mine(application.MapView, 0, "")
		at.From = from
		of, _ := testkit.Wrote(names(n)...).Leaf(at, nil)
		of.Tall = nil // one layout has them once on the map and once in the list
		for _, w := range leafkit.Of(of).Words {
			if len(w) < 3 && strings.Trim(w, "0123456789") == "" {
				found++
			}
		}
		return found
	}
	const each, twice = 5, 2 // leafkit draws each drawing twice
	if got := numbers(few, 0); got != twice*(few+each) {
		t.Errorf("%d numbers for %d distilleries", got, few)
	}
	if first, second := numbers(many, 0), numbers(many, each); first != twice*2*each || second != first {
		t.Errorf("%d and %d numbers for %d distilleries", first, second, many)
	}
}

// FR-097: entries side by side; what one lacks is said to be missing.
func TestMineSideBySide(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(append(testkit.SomeMonths(), entry(30, application.MyNote).Writing(diary.Name, testkit.Typed("ONLY A NAME")))...)
	r := reads(t, m, mine("", 0, "")).Tap("Side by side").Sees("0 chosen")
	on(r, ofSort(diary.PickView, application.MyNote, "1,30")).Tap("Put them side by side").Sees("ONLY A NAME", "Dallas Dhu")
	for _, b := range r.Leaf().Tall {
		if side, is := b.(leaves.Side); is && !slices.ContainsFunc(side.Rows, func(row leaves.Compared) bool { return row.Label == "Strength" && row.Cells[1].Words.Empty() }) {
			t.Error("a strength that nobody wrote down says something")
		}
	}
	r.Tap("Their words, drawn").Sees("No words are chosen for it.", "in this one alone", "Distillery: not written down").Misses("in more than one of them")
	r.Tap("In words", "Choose others").Sees("2 chosen").Tap("Bottles").Sees("0 chosen").Tap("Visits").Sees("0 chosen")
	on(r, ofSort(application.SideView, application.MyVisit, "6,8")).Sees("5 October 2026", "3 September 2026").Misses("Their words, drawn", "Rating")
	on(r, ofSort(application.DrawnView, application.MyNote, "1,2")).Sees("in more than one of them")
	nowhere(t, m, ofSort(application.SideView, application.MyNote, ""), ofSort(diary.PickView, "none", ""), ofSort(application.DrawnView, application.MyBottle, "10,11"))
}

// FR-097: whichever glass stands beside the words of a note, it stays in its room and clear of them.
func TestAGlassKeepsToItsRoom(t *testing.T) {
	t.Parallel()
	const wide, high, glassTo, wordsFrom, letter = 1540, 400, 308, 338, 24
	letters := func(words string, _ int, _ leaves.Looks) float64 { return letter * float64(len(words)) }
	for _, glass := range []string{"", "Nosing glass", "Copita", "Tumbler", "Snifter", "Highball", "Shot glass", "Quaich", "Another"} {
		of, _ := testkit.Wrote(entry(1, application.MyNote, "glass", glass).Marked("Pear"), entry(2, application.MyNote)).Leaf(ofSort(application.DrawnView, application.MyNote, "1,2"), nil)
		drawn := 0
		for _, b := range of.Tall {
			what, is := b.(leaves.Draw)
			if !is {
				continue
			}
			for _, m := range what.What(leaves.Room{W: wide, H: high, Width: letters}) {
				line, is := m.(leaves.Poly)
				if !is {
					continue
				}
				for _, at := range line.At {
					if drawn++; at[0] < 0 || at[0] > glassTo && at[0] < wordsFrom || at[1] < 0 || at[1] > high {
						t.Fatalf("%q leaves its room at %v", glass, at)
					}
				}
			}
		}
		if drawn == 0 {
			t.Errorf("%q is not drawn", glass)
		}
	}
}

// FR-098, FR-099: a copy holds every entry; one brought in twice adds nothing. An entry that is not as the one here
// comes in beside it and says where it is from. A copy that is broken changes nothing.
func TestACopyOutAndIn(t *testing.T) {
	t.Parallel()
	all := len(testkit.SomeMonths())
	m := testkit.Wrote(testkit.SomeMonths()...)
	r := reads(t, m, mine("", 0, "")).Tap("A copy").Sees("The pages under Notes are not part of a copy.").Tap("Write a copy")
	day := testkit.Today.Format(diary.DayFolder)
	if of := m.Copies.Kept[day]; len(of) != all || len(m.Copies.Tables) != 3 {
		t.Fatalf("the copy has %d entries and %d tables", len(of), len(m.Copies.Tables))
	}
	on(r, mine(diary.CopyView, 0, "")).Tap("Bring a copy in").Sees("Nothing in it is new: all of it is here.")
	on(r, mine(application.MyNote, smoky, "")).Rates(1)
	on(r, mine(diary.CopyView, 0, "")).Tap("Bring a copy in").Sees("here with other words").Tap("Add the new ones")
	if len(m.Store.All) != all+1 {
		t.Errorf("there are %d entries", len(m.Store.All))
	}
	on(r, mine("", 0, "")).Sees("note, 6 December 2026, from the copy")
	m.Copies.Bad = &diary.Broken{File: diary.EntriesFile, Where: "line 3"}
	on(r, mine(diary.CopyView, 0, "")).Tap("Bring a copy in").Sees("line 3")
	if len(m.Store.All) != all+1 {
		t.Errorf("a broken copy left %d entries", len(m.Store.All))
	}
}

// FR-100: an entry goes only after a yes; all else stays.
func TestDeletingANote(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.SomeMonths()...)
	var gone []string
	m.Unwrites(func(key string) error { gone = append(gone, key); return nil })
	r := reads(t, m, mine(application.MyNote, gift, "")).Tap("Delete").Sees("It cannot be brought back unless it is in a copy.").Tap("No, keep it")
	kept(t, m, gift)
	r.Tap("Delete", "Yes, delete it")
	if len(m.Store.All) != len(testkit.SomeMonths())-1 || !slices.Equal(gone, []string{"mine-1"}) {
		t.Errorf("%d entries are left and the notes %v went", len(m.Store.All), gone)
	}
	if m.Keep() {
		t.Error("nothing was there to keep, yet it says something")
	}
}

// FR-021: what an entry of another sort or none at all would lead to is no page.
func TestNoSuchPageOfMine(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.SomeMonths()...)
	nowhere(t, m, mine(application.MyNote, 99, ""), mine(application.FactsView, wrapped, ""), mine("none", gift, ""), mine("none", loft, ""))
}

// FR-081, FR-096: no page of the reader's own counts what was drunk, sets a target or asks for more.
func TestMyWhiskyCountsNothing(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.SomeMonths()...)
	pages := []leaves.Link{mine("", 0, ""), mine(application.ShelfView, 0, ""), mine(application.MapView, 0, ""), ofSort(application.HereView, dallasDhu, ""), ofSort(application.SideView, application.MyNote, "1,2,3")}
	for _, e := range m.Store.All {
		pages = append(pages, mine(e.Sort, e.No, ""))
	}
	counts := []string{"5 notes", "4 visits", "7 bottles", "9 in all", "16 entries"}
	for _, at := range pages {
		said := strings.ToLower(leafkit.Of(reads(t, m, at).Leaf()).Says())
		for _, never := range append(counts, "total", "target", "goal", "streak", "in a row", "remind", "how many", "so far", "glasses drunk", "units", "healthy") {
			if strings.Contains(said, never) {
				t.Errorf("%v says %q", at, never)
			}
		}
	}
}
