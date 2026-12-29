// Package testkit holds what the app's tests share: what is built in, read once, with the day of every test.
// Only test files may import it; the structural guard refuses it anywhere else.
package testkit

import (
	"sync"
	"time"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/testkit/leafkit/ledger"

	"inkwhisky/internal/application"
	"inkwhisky/internal/infrastructure/packed"
	"inkwhisky/internal/ui/shot"
)

// Held is what is built in, read once.
var Held = sync.OnceValue(Fresh)

// Fresh is what is built in, read again, for a test that changes it.
func Fresh() application.Held {
	h, err := packed.Load()
	if err != nil {
		panic(err) // a build defect, which packed's own test names
	}
	return h
}

// Today is the day of every test.
var Today = dates.Date{Year: 2026, Month: time.December, Day: 26}

// Now is Today, as the app asks for it.
func Now() dates.Date { return Today }

// Book is the app over what is built in, with nothing written down.
var Book = sync.OnceValue(func() *application.Book { return Over(Held()) })

// Over is the app over other data.
func Over(held application.Held) *application.Book {
	return shot.Over(held, shot.Written{}, Now, &commonkit.Log{})
}

// Fronts are the front pages of every day until the first of them comes again: one turn of all that has one.
func Fronts() (out []leaves.Front) {
	day := Today
	b := shot.Over(Held(), shot.Written{}, func() dates.Date { return day }, &commonkit.Log{})
	for {
		f := b.Front()
		if len(out) > 0 && f.Link == out[0].Link {
			return out
		}
		out = append(out, f)
		day = day.AddDays(1)
	}
}

// Mine is the app with all that the reader may write in it at hand.
type Mine struct {
	*application.Book
	Store  *ledger.Store
	Copies *ledger.Copies
	Notes  *commonkit.Notebooks[string]
	Log    *commonkit.Log
}

// Wrote is the app over what the reader wrote before.
func Wrote(all ...record.Entry) *Mine { return Opened(&ledger.Store{All: all}) }

// Opened is the app over a store of its own.
func Opened(store *ledger.Store) *Mine {
	m := &Mine{Store: store, Copies: &ledger.Copies{}, Notes: &commonkit.Notebooks[string]{}, Log: &commonkit.Log{}}
	m.Book = application.New(Held(), diary.Deps{Store: store, Books: m.Notes, Copies: m.Copies, Today: Now, Log: m.Log})
	return m
}

// SomeMonths are the entries of a reader who has kept My whisky for some months: those of the pictures.
func SomeMonths() []record.Entry { return shot.Sample() }

// Typed is words that were entered with the keys.
func Typed(s string) ink.Words { return ink.Words{Typed: s} }
