package trade

import (
	"cmp"
	"slices"
)

// Entry is a line of a list of distilleries, working or gone: the list has more of them than have pages. Founded and
// Shut are years, 0 where the list gives none; Closed is what it prints. Distillery is the ID of its thing, empty
// where it has no page here.
type Entry struct {
	Name, Land string
	Place      string `json:",omitempty"`
	Region     string `json:",omitempty"`
	Founded    int    `json:",omitempty"`
	Closed     string `json:",omitempty"`
	Gone       bool   `json:",omitempty"`
	Shut       int    `json:",omitempty"`
	Distillery string `json:",omitempty"`
}

// Roll is a list of both.
type Roll []Entry

// Of are the lines of a land, those that are gone or those that work.
func (r Roll) Of(land string, gone bool) (out Roll) {
	for _, e := range r {
		if e.Land == land && e.Gone == gone {
			out = append(out, e)
		}
	}
	return out
}

// Decade is ten years with how many were founded in them of those that work and how many closed.
type Decade struct{ From, Founded, Shut int }

const ten = 10

// Decades are the tens of years from the first founding or closing of a land to the last, every one between.
func (r Roll) Decades(land string) (out []Decade) {
	up, down := map[int]int{}, map[int]int{}
	var all []int
	count := func(year int, into map[int]int) {
		if year > 0 {
			from := year / ten * ten
			into[from]++
			all = append(all, from)
		}
	}
	for _, e := range r.Of(land, false) {
		count(e.Founded, up)
	}
	for _, e := range r.Of(land, true) {
		count(e.Shut, down)
	}
	if len(all) == 0 {
		return nil
	}
	for from := slices.Min(all); from <= slices.Max(all); from += ten {
		out = append(out, Decade{from, up[from], down[from]})
	}
	return out
}

// Shutting are those that are gone, the last to close first; those with no year stand last.
func (r Roll) Shutting() Roll {
	out := slices.Clone(r)
	slices.SortStableFunc(out, func(a, b Entry) int { return cmp.Compare(b.Shut, a.Shut) })
	return out
}
