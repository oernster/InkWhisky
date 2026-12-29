// Package testkit holds what the app's tests share: what is built in, read once, with the day of every test.
// Only test files may import it; the structural guard refuses it anywhere else.
package testkit

import (
	"sync"
	"time"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dates"

	"inkwhisky/internal/application"
	"inkwhisky/internal/infrastructure/packed"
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

// Book is the app over what is built in.
var Book = sync.OnceValue(func() *application.Book { return application.New(Held(), Now) })

// Fronts are the front pages of every day until the first of them comes again: one turn of all that has one.
func Fronts() (out []leaves.Front) {
	day := Today
	b := application.New(Held(), func() dates.Date { return day })
	for {
		f := b.Front()
		if len(out) > 0 && f.Link == out[0].Link {
			return out
		}
		out = append(out, f)
		day = day.AddDays(1)
	}
}
