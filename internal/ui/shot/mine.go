package shot

import (
	"maps"
	"slices"
	"strconv"
	"time"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/ui/atlas/shots"

	"inkwhisky/internal/application"
)

// Written is what the pages of My whisky are drawn over: some entries and the copies there are.
type Written struct {
	All    []record.Entry
	Copies map[string][]record.Entry
}

// copiesIn is the folder that copies are said to be in.
const copiesIn = "/home/root/inkwhisky-journal"

// Keeps is what keeps a diary for as long as the pictures are drawn.
func (w Written) Keeps(today func() dates.Date, log logging.Logger) diary.Deps {
	return diary.Deps{
		Store: &shots.Entries{All: slices.Clone(w.All)}, Books: &shots.Notebooks{}, Copies: &shots.Copies{In: copiesIn, Kept: maps.Clone(w.Copies)}, Today: today, Log: log,
	}
}

// Over is the app with a diary that holds what was written.
func Over(held application.Held, w Written, today func() dates.Date, log logging.Logger) *application.Book {
	return application.New(held, w.Keeps(today, log))
}

// The numbers of the entries of Sample that a drawing is of.
const (
	firstNote  = 1
	secondNote = 2
	thirdNote  = 3
	museum     = 6
	unlisted   = 8
	openBottle = 10
)

// dallas is the distillery of the sample that its reader both went to and wrote of: a museum today.
const dallas, dallasID = "Dallas Dhu", "dallas-dhu-distillery"

func typed(words string) ink.Words { return ink.Words{Typed: words} }

func on(no int, sort string, month time.Month, day int, name ink.Words) record.Entry {
	return record.Entry{No: no, Sort: sort, Day: dates.Date{Year: 2026, Month: month, Day: day}}.Writing(diary.Name, name)
}

func with(e record.Entry, facts ...string) record.Entry {
	for i := 0; i < len(facts); i += 2 {
		e = e.With(facts[i], facts[i+1])
	}
	return e
}

func told(e record.Entry, slots ...string) record.Entry {
	for i := 0; i < len(slots); i += 2 {
		e = e.Writing(slots[i], shots.ByHand(slots[i+1]))
	}
	return e
}

func marked(e record.Entry, words ...string) record.Entry {
	for _, w := range words {
		e = e.Marked(w)
	}
	return e
}

// Sample is a diary of some months.
func Sample() []record.Entry {
	const dec, nov, oct, sep, aug = time.December, time.November, time.October, time.September, time.August
	note, visit, bottle := application.MyNote, application.MyVisit, application.MyBottle
	return []record.Entry{
		marked(with(told(on(firstNote, note, dec, 20, shots.ByHand("a gift, no label")), "seen", "pale straw, slow tears", "smelled", "pear, warm hay", "tasted", "honey, then pepper", "finish", "short and dry", "own", "a hay loft in summer").Rated(4),
			"distillery", dallas, "strength", "43", "on", "2026-12-20", "glass", "Nosing glass", "water", "A few drops"), "Pear", "Apple", "Honey", "Vanilla", "Hay", "Black pepper", "Oak"),
		marked(with(told(on(secondNote, note, dec, 6, shots.ByHand("the smoky one")), "seen", "deep gold", "smelled", "a cold hearth, the sea", "tasted", "smoke, salt, honey", "finish", "long, it stays", "own", "wet rope").Rated(5),
			"strength", "46", "on", "2026-12-06", "glass", "Tumbler", "water", "None"), "Smoke", "Peat", "Brine", "Honey", "Black pepper"),
		marked(with(told(on(thirdNote, note, nov, 14, shots.ByHand("from the small shop cask")), "smelled", "raisins, old wood", "tasted", "sweet and round"),
			"distillery", "Chichibu", "on", "2026-11-14", "glass", "Copita"), "Raisin", "Oak", "Vanilla"),
		told(on(4, note, oct, 30, shots.ByHand("the last of a sample")), "tasted", "thin, like cold tea").Rated(2),
		with(told(on(5, note, sep, 12, shots.ByHand("poured by a friend")), "tasted", "apples and cream").Rated(4), "distillery", "Hollow Barn"),
		with(told(on(museum, visit, oct, 5, ink.Words{})), "distillery", dallas, "on", "2026-10-05").Writing("like", shots.ByHand("nobody works here now", "the stills shine, we walked", "from the kiln to the casks", "and heard our own steps")),
		with(on(7, visit, aug, 21, ink.Words{}), "distillery", "Lochranza", "on", "2026-08-21").Writing("like", shots.ByHand("rain on the hills, deer by the gate")),
		with(on(unlisted, visit, sep, 3, shots.ByHand("the still at the old mill")), "on", "2026-09-03").Writing("like", shots.ByHand("one still, made by the man", "who runs it, the barn smells", "of apples and warm copper")),
		with(on(9, visit, aug, 2, ink.Words{}), "distillery", "Kilbeggan", "on", "2026-08-02").Writing("like", shots.ByHand("the water wheel turns again")),
		with(told(on(openBottle, bottle, dec, 18, shots.ByHand("a gift, no label")), "stands", "top shelf, on the left"), "distillery", dallas, "strength", "43", "volume", "70", "state", application.Open, "on", "2026-12-18", "paid", "nothing, a gift"),
		with(told(on(11, bottle, dec, 2, shots.ByHand("the smoky one")), "stands", "kitchen"), "strength", "46", "volume", "70", "state", application.Open),
		with(told(on(12, bottle, nov, 20, shots.ByHand("for the wedding")), "stands", "cellar, still wrapped"), "strength", "40", "volume", "150", "state", application.Closed),
		with(told(on(13, bottle, nov, 8, shots.ByHand("small cask")), "stands", "top shelf"), "strength", "58.5", "volume", "50", "state", application.Closed),
		with(told(on(14, bottle, oct, 5, shots.ByHand("from the museum")), "stands", "window sill, as a vase"), "distillery", dallas, "strength", "40", "volume", "20", "state", application.Empty),
		told(on(15, bottle, sep, 9, shots.ByHand("found in the loft")), "stands", "still in the loft"),
		with(on(16, bottle, aug, 30, shots.ByHand("rye, for guests")), "strength", "45", "state", application.Closed),
	}
}

// Copied is a copy that has more than Sample.
func Copied() map[string][]record.Entry {
	return map[string][]record.Entry{"2026-12-20": append(Sample(), on(20, application.MyNote, time.December, 19, typed("Poured at the fair")).Rated(3))}
}

// Mine are the screens of My whisky, in the order a reader meets them.
func Mine() []Screen {
	at := func(view string, no int, with string) leaves.Link {
		to := leaves.Link{Subject: application.Mine, Place: leaves.Place{View: view, With: with}}
		if no > 0 {
			to.ID = strconv.Itoa(no)
		}
		return to
	}
	some := func(view, numbers string) leaves.Link {
		to := at(view, 0, numbers)
		to.ID = application.MyNote
		return to
	}
	sample := &Written{All: Sample()}
	here := at(application.HereView, 0, "")
	here.ID = dallasID
	const three = "1,2,3"
	return []Screen{
		{Name: "mine-empty", At: at("", 0, ""), Over: &Written{}}, {Name: "mine", At: at("", 0, ""), Over: sample},
		{Name: "mine-note", At: at(application.MyNote, firstNote, ""), Over: sample}, {Name: "mine-facts", At: at(application.FactsView, firstNote, ""), Over: sample}, {Name: "mine-words", At: at(application.NosedView, firstNote, ""), Over: sample},
		{Name: "mine-choose-words", At: at(application.ChooseView, firstNote, ""), Over: sample}, {Name: "mine-which-distillery", At: at(application.LetterView, firstNote, "D"), Over: sample},
		{Name: "mine-map", At: at(application.MapView, 0, ""), Over: sample}, {Name: "mine-visit", At: at(application.MyVisit, museum, ""), Over: sample}, {Name: "mine-visit-unlisted", At: at(application.MyVisit, unlisted, ""), Over: sample},
		{Name: "mine-one-distillery", At: here, Over: sample}, {Name: "mine-shelf", At: at(application.ShelfView, 0, ""), Over: sample}, {Name: "mine-bottle", At: at(application.MyBottle, openBottle, ""), Over: sample},
		{Name: "mine-side", At: some(application.SideView, three), Over: sample}, {Name: "mine-side-drawn", At: some(application.DrawnView, three), Over: sample},
		{Name: "mine-copy", At: at(diary.CopyView, 0, ""), Over: &Written{All: Sample(), Copies: Copied()}}, {Name: "mine-delete", At: at(application.MyNote, firstNote, ""), Taps: []string{"Delete"}, Over: sample},
	}
}
