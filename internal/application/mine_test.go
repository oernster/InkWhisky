package application_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/testkit/leafkit"
	"remarkablepro-common/testkit/leafkit/ledger"

	"inkwhisky/internal/application"
	"inkwhisky/testkit"
)

// The entries of the pictures by their numbers: a gift of Dallas Dhu, a smoky one, one of Chichibu, a visit to
// Dallas Dhu, one to a still that has no page here and three bottles.
const (
	gift     = 1
	smoky    = 2
	shopCask = 3
	museum   = 6
	oldMill  = 8
	opened   = 10
	wrapped  = 12
	loft     = 15
)

const dallasDhu = "dallas-dhu-distillery"

// mine is a page of My whisky.
func mine(view string, no int, with string) leaves.Link {
	id := ""
	if no > 0 {
		id = strconv.Itoa(no)
	}
	return leaves.Link{Subject: application.Mine, Place: leaves.Place{View: view, ID: id, With: with}}
}

// ofSort is a page of My whisky about a sort of entries or about a distillery.
func ofSort(view, sort, with string) leaves.Link {
	return leaves.Link{Subject: application.Mine, Place: leaves.Place{View: view, ID: sort, With: with}}
}

// reads is a reader on a page.
func reads(t *testing.T, m *testkit.Mine, at leaves.Link) *leafkit.Reader {
	t.Helper()
	return &leafkit.Reader{TB: t, Book: m, At: at}
}

// on takes a reader to a page.
func on(r *leafkit.Reader, to leaves.Link) *leafkit.Reader {
	r.At = to
	return r
}

// kept is an entry as the store has it.
func kept(t *testing.T, m *testkit.Mine, no int) record.Entry {
	t.Helper()
	i := slices.IndexFunc(m.Store.All, func(e record.Entry) bool { return e.No == no })
	if i < 0 {
		t.Fatalf("there is no entry %d", no)
	}
	return m.Store.All[i]
}

// entry is one of a sort with facts, given as pairs.
func entry(no int, sort string, facts ...string) record.Entry {
	e := record.Entry{No: no, Sort: sort, Day: testkit.Today}
	for i := 0; i < len(facts); i += 2 {
		e = e.With(facts[i], facts[i+1])
	}
	return e
}

// nowhere fails where a page is there that should not be.
func nowhere(t *testing.T, m *testkit.Mine, to ...leaves.Link) {
	t.Helper()
	for _, at := range to {
		if of, has := m.Leaf(at, nil); has {
			t.Errorf("%v: there is %q", at, of.Title)
		}
	}
}

// FR-095 to FR-103: whatever the pages over the entries of the pictures lead to is there and each of their drawings
// can be drawn.
func TestEveryPageOfMineLeadsSomewhere(t *testing.T) {
	leafkit.Walk{Book: named{few: few{testkit.Wrote(testkit.SomeMonths()...).Book}, wiki: wikipedias(), seen: map[string]bool{}, t: t}, Least: leastPages}.Everywhere(t)
}

// FR-095, FR-096: My whisky opens on three ways to begin while nothing is written, none of which needs a glass; then
// on the notes and the visits. It names only ways that lead somewhere.
func TestThePageMyWhiskyOpensOn(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote()
	r := reads(t, m, mine("", 0, "")).Sees("Nothing written down yet", "You need never have tasted whisky").Tap("New visit")
	if len(m.Store.All) != 0 {
		t.Error("an entry with nothing in it is kept")
	}
	on(r, mine("", 0, "")).Tap("New bottle", "Closed")
	on(r, mine("", 0, "")).Sees("There is no note yet and no visit.", "My bottles", "The whole shelf").Misses("My map", "Side by side", "All of it")
	reads(t, testkit.Wrote(entry(1, application.MyNote)), mine("", 0, "")).Sees("More of yours", "My map").Misses("My bottles", "The whole shelf", "Side by side", "All of it")
	r = reads(t, testkit.Wrote(testkit.SomeMonths()...), mine("", 0, "")).Sees("note, 20 December 2026", "visit, 5 October 2026", "Side by side", "A copy")
	r.Tap("Visits").Sees("visit, 5 October 2026").Misses("note, ")
	r.Tap("Notes").Sees("note, 20 December 2026").Misses("visit, ")
	if !m.Penned(application.Mine) || m.Penned(application.Nose) {
		t.Error("the pen writes elsewhere than in My whisky")
	}
}

// FR-101: what was written before and cannot be read is said to be so; so is what cannot be saved, which stays on the
// screen.
func TestWhatCouldNotBeRead(t *testing.T) {
	t.Parallel()
	lost := testkit.Opened(&ledger.Store{ReadErr: ledger.ErrFull, Err: ledger.ErrFull})
	r := reads(t, lost, mine("", 0, "")).Sees(diary.NotRead).Tap("New note", "Its name").Types("OLD").Tap("Go back to it")
	on(r, mine("", 0, "")).Sees(diary.NotRead, "OLD")
}

// FR-095: a note keeps what is written of it by pen or by keys. It is there after a restart. A rating nobody gave is
// not shown.
func TestANoteIsWrittenDown(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote()
	r := reads(t, m, mine("", 0, "")).Tap("New note")
	if r.Offers("Delete") {
		t.Error("an empty note can be deleted")
	}
	r.Tap("Its name").Types("THE GIFT").Rates(3).Writes("Tasted", ledger.Stroke(20, 20))
	r.Tap("Its facts").Sees("Which glass it was is not written down. Water is not written down.")
	r.Tap("Glass", "Copita", "Done").Sees("Yours: copita. Water is not written down.")
	for _, water := range [][2]string{{"None", "Yours: copita, no water."}, {"Ice", "with ice."}, {"As much as whisky", "with as much water as whisky."}, {"A splash", "with a splash of water."}} {
		r.Tap("Water", water[0], "Done").Sees(water[1])
	}
	r.Tap("Glass", "Quaich", "Done").Sees("Yours: quaich, with a splash of water.")
	r.Tap("Glass", "Another", "Done").Sees("Another glass than those drawn here")
	again := reads(t, testkit.Wrote(m.Store.All...), r.At).Sees("THE GIFT")
	if e := on(again, mine(application.MyNote, 1, "")).Leaf(); len(e.Pens()) != 5 {
		t.Errorf("there are %d boxes", len(e.Pens()))
	}
	if of := m.Store.All[0]; of.Rating != 3 || of.Words["tasted"].Empty() || of.Facts["water"] != "A splash" {
		t.Errorf("kept is %+v", of)
	}
	stars := func(rating int) (rated bool) {
		r := reads(t, testkit.Wrote(entry(1, application.MyNote).Rated(rating)), mine("", 0, ""))
		for _, b := range r.Leaf().Tall {
			if of, is := b.(leaves.Entries); is {
				rated = of.Rows[0].Most > 0
			}
		}
		return rated
	}
	if stars(0) || !stars(2) {
		t.Error("the stars of a note nobody rated are shown or those of a rated one are not")
	}
}

// FR-095: words are chosen with a tap and taken back with another; the pen's words from after the page was drawn stay.
func TestTheWordsOfANote(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.SomeMonths()...)
	r := reads(t, m, mine(application.MyNote, gift, "")).Tap("Its words").Sees("Pear", "Black pepper", "A tap on a word opens").Tap("Choose words").Sees("Fruit: 2", "Chosen: ")
	page := leafkit.Of(r.Leaf())
	m.Put("1/own", ledger.Stroke(5, 5))
	page.Ways["Banana"].Do()
	e := kept(t, m, gift)
	if !slices.Contains(e.Marks, "Banana") || len(e.Words["own"].Strokes) != len(ledger.Stroke(5, 5).Strokes) {
		t.Errorf("kept is %v with %d strokes", e.Marks, len(e.Words["own"].Strokes))
	}
	if r.Tap("Banana", "Clear them all"); len(kept(t, m, gift).Marks) != 0 || r.Offers("Clear them all") {
		t.Errorf("after Clear them all there are %v", kept(t, m, gift).Marks)
	}
	r.Sees("None is chosen yet.").Tap("Done").Sees("None is chosen yet. InkWhisky has a list")
	on(r, mine(application.NosedView, shopCask, "")).Misses("The dashed glass")
	on(r, mine(application.NosedView, 4, "")).Sees("The dashed glass only stands for one")
	old := entry(1, application.MyNote).Marked("Turnip") // a word of a list that is no more
	reads(t, testkit.Wrote(old), mine(application.NosedView, 1, "")).Sees("Turnip")
	nowhere(t, m, mine(application.ChooseView, gift, "none"), mine(application.NosedView, museum, ""), mine(application.ChooseView, 99, ""))
}

// FR-095: a long name is cut for show over the pages about a note, between letters; what is kept stays whole.
func TestALongNameOverItsPages(t *testing.T) {
	t.Parallel()
	const shown = 40
	long := strings.Repeat("É", shown+1)
	m := testkit.Wrote()
	r := reads(t, m, mine("", 0, "")).Tap("New note", "Its name").Types(long).Tap("Its facts")
	r.Sees(strings.Repeat("É", shown) + "...")
	if got := m.Store.All[0].Words[diary.Name].Typed; got != long {
		t.Errorf("kept is %q", got)
	}
}

// FR-095: more words than there is room for over a glass are said to be more; none is cut.
func TestMoreWordsThanRoom(t *testing.T) {
	t.Parallel()
	const more = "and more, all under Choose words"
	e := entry(1, application.MyNote)
	for _, one := range testkit.Held().Almanac.Things {
		if one.Sort == "word" {
			e = e.Marked(one.Name)
		}
	}
	m := testkit.Wrote(e, entry(2, application.MyNote).Marked("Pear"))
	reads(t, m, mine(application.NosedView, 1, "")).Sees(more)
	reads(t, m, mine(application.NosedView, 2, "")).Misses(more)
	reads(t, m, ofSort(application.DrawnView, application.MyNote, "1,2")).Sees(more, "in more than one of them")
}

// FR-095, FR-096: a distillery is chosen by its first letter or written in; it may be left empty again.
func TestWhichDistillery(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.SomeMonths()...)
	r := reads(t, m, mine(application.FactsView, gift, "")).Tap("Distillery").Sees("Begins with D", "Dallas Dhu")
	r.Tap("T").Sees("Begins with T", "Talisker").Tap("Talisker").Sees("Talisker", "What InkWhisky says", "1830")
	r.Tap("Distillery", "Write another").Types("HOLLOW BARN").Sees("HOLLOW BARN").Misses("What InkWhisky says")
	r.Tap("Distillery").Sees("Begins with H").Tap("Leave it empty")
	if of := kept(t, m, gift).Facts["distillery"]; of != "" {
		t.Errorf("the distillery is %q", of)
	}
	if on(r, mine(diary.ChoiceView, smoky, "distillery")).Sees("Begins with A").Offers("Leave it empty") {
		t.Error("one with no distillery may be left empty")
	}
	r.Tap("Y").Sees("Begins with Y")
	nowhere(t, m, mine(application.LetterView, gift, "7"), mine(application.LetterView, 99, "A"))
}

// FR-096: a visit says what the reader wrote; what the app knows of the distillery stands apart.
func TestAVisit(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.SomeMonths()...)
	r := reads(t, m, mine(application.MyVisit, museum, "")).Sees("Dallas Dhu", "5 October 2026", "What InkWhisky says", "InkWhisky's words: Wikipedia")
	r.Tap("All of yours on it").Sees("Yours", "visit, 5 October 2026", "note, 20 December 2026")
	on(r, mine(application.MyVisit, oldMill, "")).Sees("InkWhisky has no page on this one.", "339 to choose from").Tap("My map").Sees("no place known, so not on the map")
	r = reads(t, m, mine("", 0, "")).Tap("New visit").Sees("Write its name by hand or choose it from the list.")
	r.Tap("Choose it from the list", "Y", "Yamazaki").Sees("Yamazaki", "Japan")
	if r.Offers("All of yours on it") {
		t.Error("the first visit to one offers all of the reader's own on it")
	}
	nowhere(t, m, mine(application.MyVisit, gift, ""), mine(application.MyBottle, museum, ""), mine(application.MyNote, opened, ""))
}

// FR-103: a distillery's own page leads to all of the reader's own on it, where the next one begins with its name.
func TestYoursOnADistillery(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.SomeMonths()...)
	r := reads(t, m, leaves.At(application.Distilleries, "distillery", dallasDhu)).Tap("Yours").Sees("note, 20 December 2026", "visit, 5 October 2026", "bottle, 18 December 2026")
	r.Tap("New visit here").Sees("Dallas Dhu", "26 December 2026")
	if of := kept(t, m, loft+2); of.Sort != application.MyVisit || of.Facts["distillery"] != "Dallas Dhu" {
		t.Errorf("kept is a %s of %q", of.Sort, of.Facts["distillery"])
	}
	on(r, ofSort(application.HereView, "talisker-distillery", "")).Sees("Nothing of yours is on it yet.")
	nowhere(t, m, ofSort(application.HereView, "none", ""))
}
