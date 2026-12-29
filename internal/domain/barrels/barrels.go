// Package barrels is what studies measured in casks and what a cask is as a shape (REQUIREMENTS.md FR-055 to FR-058,
// FR-090, FR-091). It turns no year in one place into years in another.
package barrels

import (
	"errors"
	"math"
	"slices"
)

// ErrRange is a cask that cannot be or a place that was not measured.
var ErrRange = errors.New("out of range")

// Year is a year of the barrels: what each quantity came to, by its name. One the study does not give is not there.
type Year struct {
	Year int
	Of   map[string]float64
}

// Years are those of some barrels.
type Years []Year

// All are the thirty-one barrels: their average with the highest and the lowest of any.
type All struct{ Average, Highest, Lowest Years }

// Loss is the part of the volume gone by the end of a year, in per cent.
type Loss struct{ Year, Bourbon, Rye int }

// Row is what a barrel loses in a year at a warmth in °C, in per cent of its volume, by the dampness of the air.
type Row struct {
	Warm int
	Lost []float64
}

// Found is a compound in three oaks. Apart says that the study found them to differ.
type Found struct {
	Name, Group            string
	Apart                  bool `json:",omitempty"`
	Alba, Robur, Mongolica float64
}

// Sets are the measurements built in.
type Sets struct {
	All          All
	Rye, Bourbon Years
	Lost         []Loss
	Humid        []int // the dampness of each column of Angels, in per cent
	Angels       []Row
	Density      []float64
	Oaks         []Found
}

// Share is what a barrel loses in a year where it is so warm and so damp, as measured; ErrRange for a place that is
// not in the table.
func (s Sets) Share(warm, humid int) (float64, error) {
	at := slices.Index(s.Humid, humid)
	i := slices.IndexFunc(s.Angels, func(r Row) bool { return r.Warm == warm })
	if at < 0 || i < 0 {
		return 0, ErrRange
	}
	return s.Angels[i].Lost[at], nil
}

const (
	litresInCube = 1000 // in a cubic metre
	cmInSquare   = 1e4  // square centimetres in a square metre
)

// Cylinder is a cask as an idea: straight walls, two flat heads. Lengths are in metres.
type Cylinder struct{ Radius, High float64 }

// Holding is the cylinder of so many litres that is so many times as high as it is wide.
func Holding(litres, tall float64) (Cylinder, error) {
	if litres <= 0 || tall <= 0 {
		return Cylinder{}, ErrRange
	}
	r := math.Cbrt(litres / litresInCube / (2 * math.Pi * tall))
	return Cylinder{Radius: r, High: 2 * r * tall}, nil
}

// Surface is that of its wall and both heads in square metres.
func (c Cylinder) Surface() float64 { return 2*math.Pi*c.Radius*c.Radius + 2*math.Pi*c.Radius*c.High }

// Litres is what it holds.
func (c Cylinder) Litres() float64 { return math.Pi * c.Radius * c.Radius * c.High * litresInCube }

// PerLitre is how many square centimetres of wood touch each litre.
func (c Cylinder) PerLitre() float64 { return c.Surface() * cmInSquare / c.Litres() }
