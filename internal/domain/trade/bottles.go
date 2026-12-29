package trade

import (
	"cmp"
	"slices"
	"strings"
)

// Bottle is a bottling as one register names it (FR-037): Registered is the short form of the register where that is
// another. ABV is worked out from a whole number of proof, so it may be out by half a hundredth. Age is known only
// where the name states one. Distillery is the ID of the one its name begins with, empty where that is not known.
type Bottle struct {
	Name       string
	Registered string `json:",omitempty"`
	ABV, Proof float64
	Age        int    `json:",omitempty"`
	Style      string `json:",omitempty"`
	By         string `json:",omitempty"`
	First      string `json:",omitempty"`
	Page       string `json:",omitempty"`
	Distillery string `json:",omitempty"`
}

// Shelf is some bottlings.
type Shelf []Bottle

// Of are those of a distillery.
func (s Shelf) Of(distillery string) (out Shelf) {
	for _, b := range s {
		if b.Distillery == distillery {
			out = append(out, b)
		}
	}
	return out
}

// Tied is how many are tied to a distillery, with how many distilleries those are.
func (s Shelf) Tied() (bottles, distilleries int) {
	met := map[string]bool{}
	for _, b := range s {
		if b.Distillery != "" {
			bottles++
			met[b.Distillery] = true
		}
	}
	return bottles, len(met)
}

// An Order is a way to sort a shelf.
type Order int

// The orders there are.
const (
	ByStrength Order = iota
	ByName
	ByAge
)

// Sorted is the shelf by strength or by age, the most first, else by name. Those with no age stand last.
func (s Shelf) Sorted(by Order) Shelf {
	out := slices.Clone(s)
	name := func(a, b Bottle) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) }
	slices.SortStableFunc(out, func(a, b Bottle) int {
		switch by {
		case ByStrength:
			return cmp.Or(cmp.Compare(b.ABV, a.ABV), name(a, b))
		case ByAge:
			return cmp.Or(cmp.Compare(b.Age, a.Age), name(a, b))
		}
		return name(a, b)
	})
	return out
}

// Plate is an engraving of Barnard's book by the ID of its thing. Now is a photograph of our time; Shut the year it
// closed where it no longer works; Distillery its ID where it has a page here.
type Plate struct {
	ID         string
	Now        string `json:",omitempty"`
	Working    bool   `json:",omitempty"`
	Shut       int    `json:",omitempty"`
	Distillery string `json:",omitempty"`
}
