package fit

import (
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/testkit/leafkit"
	"remarkablepro-common/testkit/leafkit/ledger"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/leaf"
	"remarkablepro-common/ui/screens"

	"inkwhisky/internal/application"
	"inkwhisky/internal/ui/shot"
	"inkwhisky/testkit"
)

// longest is more than any line holds: what a reader types may be of any length.
var longest = testkit.Typed(strings.TrimSpace(strings.Repeat("WIDE WORDS ", 9)))

// oneWord is a name with no place to part it.
var oneWord = testkit.Typed(strings.Repeat("W", 14))

// byHand is writing on three lines of a box.
func byHand() ink.Words {
	return ink.Words{Strokes: slices.Concat(ledger.Stroke(20, 30).Strokes, ledger.Stroke(900, 90).Strokes, ledger.Stroke(60, 170).Strokes)}
}

// The numbers of the wordy entries begin at these.
const (
	wordyNote = 1000 * (iota + 1)
	wordyVisit
	wordyBottle
)

func figure(n int) string { return strconv.Itoa(n) }

// boxes are the fields that are written by hand, by the sort of the entries.
var boxes = map[string][]string{
	application.MyNote:   {diary.Name, "seen", "smelled", "tasted", "finish", "own"},
	application.MyVisit:  {diary.Name, "like"},
	application.MyBottle: {diary.Name, "stands"},
}

// written is an entry of a sort with the same words in every box and with its facts, given as pairs.
func written(no int, sort string, words ink.Words, facts ...string) record.Entry {
	e := record.Entry{No: no, Sort: sort, Day: testkit.Today}
	for _, box := range boxes[sort] {
		e = e.Writing(box, words)
	}
	for i := 0; i < len(facts); i += 2 {
		e = e.With(facts[i], facts[i+1])
	}
	return e
}

// wideWords are the longest of the words a note may choose, as many as nobody would.
func wideWords(many int) (out []string) {
	for _, t := range testkit.Held().Almanac.Things {
		if t.Sort == "word" {
			out = append(out, t.Name)
		}
	}
	slices.SortStableFunc(out, func(a, b string) int { return len(b) - len(a) })
	return out[:min(many, len(out))]
}

// full are entries in which everything is as long as it gets, written with the same words in every box; more of each
// than a page has.
func full(words ink.Words) (all []record.Entry) {
	const notes, visits, bottles, day = 9, 14, 27, "2026-12-26"
	houses := []string{"Royal Lochnagar", longest.Typed, "Dallas Dhu", oneWord.Typed, "Chichibu", ""}
	glasses, waters := []string{"Nosing glass", "Highball", "Quaich", "Another", ""}, []string{"As much as whisky", "Ice", "A splash", "None", ""}
	states := []string{application.Open, application.Closed, application.Empty, ""}
	for i := range notes {
		e := written(wordyNote+i, application.MyNote, words, "distillery", houses[i%len(houses)], "strength", "99.95", "on", day, "glass", glasses[i%len(glasses)], "water", waters[i%len(waters)]).Rated(i % 6)
		for _, w := range wideWords(i * 5) {
			e = e.Marked(w)
		}
		all = append(all, e)
	}
	for i := range visits {
		all = append(all, written(wordyVisit+i, application.MyVisit, words, "distillery", houses[i%len(houses)], "on", day))
	}
	for i := range bottles {
		all = append(all, written(wordyBottle+i, application.MyBottle, words, "distillery", houses[i%len(houses)], "strength", "99.95", "volume", "999.5", "state", states[i%len(states)], "on", day, "paid", longest.Typed))
	}
	return all
}

// travelled is somebody who went to every distillery there is.
func travelled() (all []record.Entry) {
	names := map[string]string{}
	for _, t := range testkit.Held().Almanac.Things {
		names[t.ID] = t.Name
	}
	for i, d := range testkit.Held().Distilleries {
		all = append(all, written(1+i, application.MyVisit, ink.Words{}, "distillery", names[d.ID]))
	}
	return all
}

// copies are those of two days, the latest with entries that are new and one that is here with other words.
func copies(of []record.Entry) map[string][]record.Entry {
	other := of[0]
	other.Rating = 1
	return map[string][]record.Entry{"2026-12-20": nil, "2026-12-24": append(of[1:len(of):len(of)], other, record.Entry{No: 9000, Sort: application.MyNote, Day: testkit.Today})}
}

// looked are the entries of which every page is looked at; of the others only the page they open on.
var looked = []string{"1", "2", "3", "6", "8", "10", "1000", "1001", "1004", "2000", "2001", "2005", "3000", "3001", "3005"}

// others leaves out the pages that are others over again: those of any entry but the first few.
func others(at leaves.Link) bool {
	few := func(no string) bool { return slices.Contains(looked, no) }
	switch at.View {
	case diary.PickView, application.SideView, application.DrawnView:
		return at.With != "" && slices.ContainsFunc(strings.Split(at.With, ","), func(no string) bool { return !few(no) })
	case application.LetterView: // the same pages for each entry
		return at.ID != "1" && at.ID != "1000"
	case "", application.MapView, application.ShelfView, application.HereView, application.MyNote, application.MyVisit, application.MyBottle, diary.CopyView:
		return false
	}
	return at.ID != "" && !few(at.ID)
}

// farther leaves out the page of each visit and of each distillery as well.
func farther(at leaves.Link) bool {
	return at.View == application.MyVisit || at.View == application.HereView || others(at)
}

// only leaves out whatever the pages looked at lead to.
func only(leaves.Link) bool { return true }

// goes through My whisky alone, from its own first page and from some further ones.
func goes(t *testing.T, name string, m *testkit.Mine, without func(leaves.Link) bool, further ...leaves.Link) {
	t.Run(name, func(t *testing.T) {
		leafkit.Crawl{Book: reached{m, further}, Name: application.Name, Motto: application.Motto, Kinds: []string{diary.Yours}, Least: 1 + len(further), Only: application.Mine, Leaves: without}.Everywhere(t)
	})
}

// reached is the app with pages that only an act leads to among those to look at.
type reached struct {
	*testkit.Mine
	further []leaves.Link
}

func (r reached) Entries(of leaves.Subject) []leaves.Entry {
	out := r.Mine.Entries(of)
	if of == application.Mine {
		for _, to := range r.further {
			out = append(out, leaves.Entry{Name: to.View, Link: to})
		}
	}
	return out
}

// besides are the pages of some entries side by side: notes in words and as drawn, visits and bottles.
func besides(notes, visits, bottles string) []leaves.Link {
	of := func(view, sort, numbers string) leaves.Link {
		return leaves.Link{Subject: application.Mine, Place: leaves.Place{View: view, ID: sort, With: numbers}}
	}
	return []leaves.Link{of(application.SideView, application.MyNote, notes), of(application.DrawnView, application.MyNote, notes), of(application.SideView, application.MyVisit, visits), of(application.SideView, application.MyBottle, bottles)}
}

// FR-095 to FR-103, NFR-LEGIBLE-001: every page of the reader's own in both layouts, over nothing, over the entries
// of the pictures and over some in which everything is as long as it gets, typed or by hand.
func TestEveryPageOfMineFits(t *testing.T) {
	few := []record.Entry{written(1, application.MyNote, ink.Words{}).Rated(1), written(2, application.MyVisit, ink.Words{}), written(3, application.MyBottle, ink.Words{})}
	goes(t, "empty", testkit.Wrote(), others)
	goes(t, "of one each", testkit.Wrote(few...), others)
	for _, one := range few {
		goes(t, "of one "+one.Sort, testkit.Wrote(one), others)
	}
	for name, words := range map[string]ink.Words{"wordy": longest, "of one long word": oneWord, "by hand": byHand()} {
		m := testkit.Wrote(full(words)...)
		m.Copies.Kept = copies(m.Store.All)
		goes(t, name, m, others, besides("1000,1001,1004", "2000,2001,2005", "3000,3001,3005")...)
	}
	m := testkit.Wrote(testkit.SomeMonths()...)
	m.Copies.Kept = copies(m.Store.All)
	goes(t, "of some months", m, others, besides("1,2,3", "6,8", "10,11")...)
	goes(t, "of every distillery", testkit.Wrote(travelled()...), farther)
}

// FR-098, FR-099, FR-101: the pages that stand only while something is under way.
func TestThePagesUnderWayFit(t *testing.T) {
	open := func() (*testkit.Mine, *leafkit.Reader) {
		m := testkit.Wrote(full(longest)...)
		return m, &leafkit.Reader{TB: t, Book: m, At: leaves.At(application.Mine, "", "")}
	}
	bad := diary.Broken{File: longest.Typed[:60] + ".csv", Where: "line 1001", Found: strings.Repeat("9", 30) + "...", Wanted: "an entry with a number"}
	for name, broken := range map[string]*diary.Broken{"a copy": nil, "a broken copy": &bad} {
		m, r := open()
		m.Copies.Kept, m.Copies.Bad = copies(m.Store.All), broken
		goes(t, name, m, only, r.Tap("A copy", "Bring a copy in").At)
	}
	m, r := open()
	m.Store.Err = ledger.ErrFull
	r.At = leaves.At(application.Mine, application.MyNote, figure(wordyNote))
	r.Rates(2)
	atlaskit.Over(t, 1, func(f atlaskit.Fit, l surface.Layout, _ int) {
		d := leafkit.Desk(m, &commonkit.Kept[dials.Set]{})
		d.Do(leaves.To(r.At))
		drawn := leaf.Shown(d, leaf.New(l, f.Fonts, screens.About{}, application.Motto, leafkit.Grey), "").Drawn
		f.Boxes("not saved", drawn)
		f.Fits("not saved", drawn)
	})
}

// atOnce does some work twice at one time.
func atOnce(does func(which int)) {
	var done sync.WaitGroup
	for which := range 2 {
		done.Go(func() { does(which) })
	}
	done.Wait()
}

// NFR-SPEED-001: a page may be drawn twice at once: no drawing changes what another reads.
func TestPagesAreDrawnAtOnce(t *testing.T) {
	pages := shot.Mine()
	atlaskit.Over(t, 1, func(f atlaskit.Fit, l surface.Layout, _ int) {
		more, err := canvas.NewFonts()
		if err != nil {
			f.Fatal(err)
		}
		fonts := []*canvas.Fonts{f.Fonts, more}
		for _, s := range pages {
			atOnce(func(which int) {
				leaf.Shown(s.Desk(testkit.Held(), testkit.Now, &commonkit.Log{}), leaf.New(l, fonts[which], screens.About{}, application.Motto, leafkit.Grey), "")
			})
		}
	})
}

// NFR-SPEED-001: the same of the drawings alone, over and over: what a frame shares while it is drawn would hide from
// the race detector what two of them write.
func TestDrawingsAreMadeAtOnce(t *testing.T) {
	t.Parallel()
	const times = 40
	for _, s := range shot.Mine() {
		page, has := s.Desk(testkit.Held(), testkit.Now, &commonkit.Log{}).Leaf()
		if !has {
			t.Fatalf("there is no page %s", s.Name)
		}
		atOnce(func(int) {
			for range times {
				leafkit.Of(page)
			}
		})
	}
}
