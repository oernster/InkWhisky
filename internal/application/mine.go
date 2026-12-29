package application

import (
	"cmp"
	"slices"
	"strings"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/domain/told"

	"inkwhisky/internal/domain/trade"
)

// The sorts of what the reader writes down.
const (
	MyNote   = "note"
	MyVisit  = "visit"
	MyBottle = "bottle"
)

// The views of My whisky beside those that every diary has; the page an entry opens on is named by its sort.
const (
	FactsView  = "facts"  // what a note says that is no handwriting
	NosedView  = "nosed"  // the words chosen for a note, over its glass
	ChooseView = "choose" // the page they are chosen on; With is the group that is open
	LetterView = "letter" // the distilleries of one letter to choose from; With is the letter
	MapView    = "map"
	ShelfView  = "shelf"
	HereView   = "here"  // all of the reader's own on one distillery, by its ID
	SideView   = "side"  // entries side by side in words
	DrawnView  = "drawn" // notes side by side as drawn words
)

// The fields of the entries.
const (
	house    = "distillery"
	alcohol  = "strength"
	onDay    = "on"
	inGlass  = "glass"
	water    = "water"
	seen     = "seen"
	smelled  = "smelled"
	tasted   = "tasted"
	finish   = "finish"
	ownWords = "own"
	like     = "like"
	volumeOf = "volume"
	state    = "state"
	stood    = "stands"
	paid     = "paid"
)

// How a bottle is, as the reader says it; the app never works it out.
const (
	Closed = "Closed"
	Open   = "Open"
	Empty  = "Empty"
)

// How much water went into a glass, as a note says it.
const (
	noWater = "None"
	drops   = "A few drops"
	splash  = "A splash"
	asMuch  = "As much as whisky"
	onIce   = "Ice"
)

// The limits of what is typed as a figure.
const (
	fullStrength = 100
	mostVolume   = 1000 // centilitres
)

var (
	itsName   = record.Field{ID: diary.Name, Name: "Its name"}
	itsHouse  = record.Field{ID: house, Name: "Distillery", Kind: record.Choice}
	howStrong = record.Field{ID: alcohol, Name: "Strength", Kind: record.Figure, Unit: "%", Most: fullStrength}
	senses    = []record.Field{{ID: seen, Name: "Seen"}, {ID: smelled, Name: "Smelled"}, {ID: tasted, Name: "Tasted"}, {ID: finish, Name: "Finish"}}

	mySorts = []diary.Sort{
		{ID: MyNote, One: "note", Many: "notes", Title: "A note", View: MyNote, Rated: true, Marks: "Its words", File: "notes.csv", Fields: append([]record.Field{
			itsName, itsHouse, howStrong, {ID: onDay, Name: "Day", Kind: record.Day}, {ID: inGlass, Name: "Glass", Kind: record.Choice, Names: glassNames()},
			{ID: water, Name: "Water", Kind: record.Choice, Names: []string{noWater, drops, splash, asMuch, onIce}}, {ID: ownWords, Name: "Words of my own"},
		}, senses...)},
		{ID: MyVisit, One: "visit", Many: "visits", Title: "A visit", View: MyVisit, List: leaves.Place{With: MyVisit}, File: "visits.csv", Fields: []record.Field{
			{ID: diary.Name, Name: "Which distillery"}, itsHouse, {ID: onDay, Name: "Day", Kind: record.Day}, {ID: like, Name: "What it was like"},
		}},
		{ID: MyBottle, One: "bottle", Many: "bottles", Title: "A bottle", View: MyBottle, List: leaves.Place{View: ShelfView}, File: "bottles.csv", Fields: []record.Field{
			itsName, itsHouse, howStrong, {ID: volumeOf, Name: "Volume", Kind: record.Figure, Unit: " cl", Least: 1, Most: mostVolume}, {ID: state, Name: "Open or closed", Kind: record.Choice, Names: []string{Closed, Open, Empty}},
			{ID: onDay, Name: "Here since", Kind: record.Day}, {ID: stood, Name: "Where it stands"}, {ID: paid, Name: "What I paid", Kind: record.Short},
		}},
	}
)

// diary is the reader's own pages.
func (b *Book) diary(keeps diary.Deps) *diary.Diary {
	const low, most = 120, 230 // the height of a row where there are few
	return diary.Open(diary.App{
		Name: Name, Called: subjects[Mine-1], Subject: Mine, Sorts: mySorts, Covers: standsFor, Place: standsOn,
		Choosing: map[string]diary.Choosing{
			inGlass: {Title: "Its glass", Wide: 4, Tall: 2, Low: low, Most: most, Under: append([]leaves.Block{says("Whichever it was: InkWhisky calls none of them the right one.")}, b.pages.See("See also", "page/glasses")...)},
			water:   {Title: "Water", Wide: 3, Tall: 2, Low: low, Most: most, Under: append([]leaves.Block{says("Water in the glass, as you remember it.")}, b.pages.See("See also", "page/mixing", "page/dilute")...)},
			state:   {Title: "Open or closed", Wide: 3, Tall: 1, Low: low, Most: most},
		},
	}, keeps)
}

// standsFor has a visit called by the distillery that was chosen for it; empty for all else.
func standsFor(e record.Entry) string {
	if e.Sort == MyVisit {
		return e.Facts[house]
	}
	return ""
}

// standsOn is where each slot of an entry stands.
func standsOn(e record.Entry, slot string) leaves.Place {
	at := leaves.Place{View: e.Sort, ID: figure(e.No)}
	if e.Sort != MyNote {
		return at
	}
	switch slot {
	case house, alcohol, onDay, inGlass, water:
		at.View = FactsView
	case ownWords:
		at.View = NosedView
	}
	return at
}

// Unwrites has the notes of an entry that is deleted removed by what else knows of them, as the desk does.
func (b *Book) Unwrites(by func(key string) error) { b.mine.Unwrites(by) }

// Penned, Put and Keep are what the desk asks of pages that are written on.
func (b *Book) Penned(of leaves.Subject) bool { return b.mine.Penned(of) }
func (b *Book) Put(slot string, w ink.Words)  { b.mine.Put(slot, w) }
func (b *Book) Keep() (says bool)             { return b.mine.Keep() }

// ours is a page of the reader's own (FR-095 to FR-101).
func (b *Book) ours(at leaves.Link) (leaves.Leaf, bool) {
	if of, shared := b.mine.Shared(at); shared {
		return of, true
	}
	switch at.View {
	case "":
		return b.home(at), true
	case MapView:
		return b.myMap(at.From), true
	case ShelfView:
		return b.shelf(at), true
	case HereView:
		return b.here(at.ID)
	case diary.PickView:
		return b.picking(at)
	case SideView:
		return b.sideBySide(at)
	case DrawnView:
		return b.drawnTogether(at)
	}
	e, has := b.mine.One(at.ID)
	switch {
	case !has:
		return leaves.Leaf{}, false
	case at.View == diary.ChoiceView && at.With == house: // too many for the shared page of choices
		return b.letters(e, "", 0)
	case at.View == LetterView:
		return b.letters(e, at.With, at.From)
	case at.View == MyVisit && e.Sort == MyVisit:
		return b.visit(e), true
	case at.View == MyBottle && e.Sort == MyBottle:
		return b.bottle(e), true
	case e.Sort != MyNote:
		return leaves.Leaf{}, false
	}
	switch at.View {
	case MyNote:
		return b.note(e), true
	case FactsView:
		return b.facts(e), true
	case NosedView:
		return b.nosed(e), true
	case ChooseView:
		return b.choose(e, at.With)
	}
	return leaves.Leaf{}, false
}

// goes is a button to a page of My whisky, of an entry where its number is not 0.
func (b *Book) goes(label, view string, no int, with string) leaves.Button {
	return leaves.Button{Label: label, Act: leaves.To(b.mine.Link(view, no, with))}
}

// among is goes for one of some buttons of which the one that shows is on and leads nowhere.
func (b *Book) among(label, view string, no int, with string, on bool) leaves.Button {
	if on {
		return leaves.Button{Label: label, On: true}
	}
	return b.goes(label, view, no, with)
}

// headed is the name of an entry over a page about it. A long one is cut for show; whole it stands in its box.
func (b *Book) headed(e record.Entry, under string) leaves.Name {
	const most = 40
	cut := func(words string) string {
		if of := []rune(words); len(of) > most {
			return string(of[:most]) + "..."
		}
		return words
	}
	out := b.mine.Entitled(e, under)
	out.Name, out.Under = cut(out.Name), cut(out.Under)
	return out
}

// begins is a button that begins an entry of a sort.
func (b *Book) begins(label, sort string) leaves.Button {
	return leaves.Button{Label: label, Act: b.mine.Beginning(sort)}
}

// beginsAt is begins for an entry that is of a distillery from the start.
func (b *Book) beginsAt(label, sort, name string) leaves.Button {
	return leaves.Button{Label: label, Act: leaves.Write(func() leaves.Link { return b.mine.Page(b.mine.Add(record.Entry{Sort: sort}.With(house, name))) })}
}

// changes is a tap that changes an entry as it is by then, with what the pen wrote since the page was drawn; then it
// goes to a page.
func (b *Book) changes(e record.Entry, to leaves.Link, how func(record.Entry) record.Entry) leaves.Act {
	return leaves.Write(func() leaves.Link {
		now, _ := b.mine.Numbered(e.No)
		return b.mine.Change(how(now), to)
	})
}

// field is one of a sort's by its ID.
func (b *Book) field(sort, id string) record.Field {
	f, _ := b.mine.SortOf(sort).Field(id)
	return f
}

// written are the entries of some sorts, the latest first.
func (b *Book) written(sorts ...string) (out []record.Entry) {
	for _, sort := range sorts {
		out = append(out, b.mine.All(sort)...)
	}
	slices.SortStableFunc(out, func(x, y record.Entry) int {
		if x.Day == y.Day {
			return cmp.Compare(y.No, x.No)
		}
		if x.Day.After(y.Day) {
			return -1
		}
		return 1
	})
	return out
}

// byName are the distilleries by their names in small letters, as a reader may type one.
func (b *Book) byName() map[string]*trade.Distillery {
	out := map[string]*trade.Distillery{}
	for i := range b.Distilleries {
		d := &b.Distilleries[i]
		out[strings.ToLower(b.one(distillery, d.ID).Name)] = d
	}
	return out
}

// houseOf is the distillery that an entry names; nil where it names none or one that has no page here.
func (b *Book) houseOf(e record.Entry) *trade.Distillery {
	return b.houses[strings.ToLower(e.Facts[house])]
}

// refOf is the page of a distillery as the data calls it.
func refOf(d *trade.Distillery) told.Ref { return told.Ref(distillery + "/" + d.ID) }

// saysOf is the field of an entry that a list shows of it.
var saysOf = map[string]string{MyNote: tasted, MyVisit: like, MyBottle: stood}

// kept are entries of any sorts as rows, each with what it is before its day: "visit, 5 October 2026". A rating
// stands only where one was given.
func (b *Book) kept(of []record.Entry) (out []leaves.Kept) {
	for _, e := range of {
		row := b.mine.Kept([]record.Entry{e}, saysOf[e.Sort], b.mine.Opens)[0]
		row.Under = b.mine.SortOf(e.Sort).One + ", " + row.Under
		if row.Rating == leaves.NoRating {
			row.Most = 0
		}
		out = append(out, row)
	}
	return out
}

// paged is which page of a list is showing; empty for a list of one page.
func paged(p leaves.Part) string {
	if p.Pages < 2 {
		return ""
	}
	return "page " + figure(p.Page+1) + " of " + figure(p.Pages)
}
