// Package trade is the distilleries as their pages tell of them, with the ways they are counted and sorted
// (REQUIREMENTS.md FR-024 to FR-036). What no source gives stays empty: nothing here is guessed.
package trade

import (
	"cmp"
	"slices"
	"strings"

	"remarkablepro-common/domain/geography"
)

// State is whether a distillery works, as far as its source says.
type State string

// The states there are.
const (
	Working  State = "working"
	Closed   State = "closed"
	NotKnown State = "not known"
)

// States are every one, in the order a page counts them.
var States = []State{Working, Closed, NotKnown}

// Scotland is the country whose distilleries have regions.
const Scotland = "Scotland"

// Distillery is one, by the ID of its thing. Year is that of its founding as its page gives it, 0 for not known;
// Founded is what the page prints and ListSays what a list says otherwise. State is of the day AsOf, as StateFrom
// has it. Wash and Spirit are how many stills of each kind there are where both could be read, 0 for not known.
// Shown is the year since when a closed one can be visited, 0 for not known.
// Lat and Lon are its place, of the town where Town says so; both nil where no page gives one that can be used.
type Distillery struct {
	ID, Country string
	Region      string `json:",omitempty"`
	Place       string `json:",omitempty"`
	Year        int    `json:",omitempty"`
	Founded     string `json:",omitempty"`
	ListSays    string `json:",omitempty"`
	State       State
	AsOf        string   `json:",omitempty"`
	StateFrom   string   `json:",omitempty"`
	Owner       string   `json:",omitempty"`
	Founder     string   `json:",omitempty"`
	Water       string   `json:",omitempty"`
	Stills      string   `json:",omitempty"`
	Wash        int      `json:",omitempty"`
	Spirit      int      `json:",omitempty"`
	Shown       int      `json:",omitempty"`
	Lat         *float64 `json:",omitempty"`
	Lon         *float64 `json:",omitempty"`
	Town        bool     `json:",omitempty"`
}

// At is where it stands on a map; false where that is not known.
func (d Distillery) At() (geography.Place, bool) {
	if d.Lat == nil || d.Lon == nil {
		return geography.Place{}, false
	}
	return geography.Place{Lon: *d.Lon, Lat: *d.Lat}, true
}

// Pots is how many stills it has of both kinds; false where either is not known.
func (d Distillery) Pots() (int, bool) { return d.Wash + d.Spirit, d.Wash > 0 && d.Spirit > 0 }

// List is some distilleries.
type List []Distillery

// One is that of an ID; nil for none.
func (l List) One(id string) *Distillery {
	if i := slices.IndexFunc(l, func(d Distillery) bool { return d.ID == id }); i >= 0 {
		return &l[i]
	}
	return nil
}

// Where are those of which is so, in their order.
func (l List) Where(is func(Distillery) bool) (out List) {
	for _, d := range l {
		if is(d) {
			out = append(out, d)
		}
	}
	return out
}

// In are those of a country; Of those of a region of Scotland.
func (l List) In(country string) List {
	return l.Where(func(d Distillery) bool { return d.Country == country })
}

// Of are those of a region of Scotland.
func (l List) Of(region string) List {
	return l.Where(func(d Distillery) bool { return d.Country == Scotland && d.Region == region })
}

// Are is how many are in a state.
func (l List) Are(s State) int {
	return len(l.Where(func(d Distillery) bool { return d.State == s }))
}

// Placed are those that stand on a map.
func (l List) Placed() List {
	return l.Where(func(d Distillery) bool { _, has := d.At(); return has })
}

// Counted is a name with how many it is of.
type Counted struct {
	Name string
	N    int
}

// Countries are the countries by how many distilleries each has, the most first; those with as many by name.
func (l List) Countries() []Counted {
	n := map[string]int{}
	for _, d := range l {
		n[d.Country]++
	}
	return Most(n)
}

// Most is a count of names, the most first and then by name.
func Most(n map[string]int) (out []Counted) {
	for name, c := range n {
		out = append(out, Counted{name, c})
	}
	slices.SortFunc(out, func(a, b Counted) int { return cmp.Or(cmp.Compare(b.N, a.N), strings.Compare(a.Name, b.Name)) })
	return out
}

// Founding are those whose year is known, the oldest first.
func (l List) Founding() List {
	out := l.Where(func(d Distillery) bool { return d.Year > 0 })
	slices.SortStableFunc(out, func(a, b Distillery) int { return cmp.Compare(a.Year, b.Year) })
	return out
}

// Stills are those of which both kinds of still are known, the most first or the fewest.
func (l List) Stills(fewest bool) List {
	out := l.Where(func(d Distillery) bool { _, known := d.Pots(); return known })
	slices.SortStableFunc(out, func(a, b Distillery) int {
		n, _ := a.Pots()
		m, _ := b.Pots()
		if fewest {
			n, m = m, n
		}
		return cmp.Compare(m, n)
	})
	return out
}

// Near are the others that stand on the map by how far they are from one, the nearest first.
func (l List) Near(one Distillery) List {
	here, has := one.At()
	if !has {
		return nil
	}
	out := l.Placed().Where(func(d Distillery) bool { return d.ID != one.ID })
	slices.SortStableFunc(out, func(a, b Distillery) int {
		p, _ := a.At()
		q, _ := b.At()
		return cmp.Compare(apart(here, p), apart(here, q))
	})
	return out
}
