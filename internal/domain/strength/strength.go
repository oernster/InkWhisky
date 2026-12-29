// Package strength is what a strength means: per cent by volume, the two proofs, volumes in three systems and what
// water does to a spirit (REQUIREMENTS.md FR-087 to FR-089). Nothing here tells how to make one.
package strength

import (
	"errors"
	"math"
)

// ErrRange is a quantity that means nothing: below nothing, over a hundred or a target above the start.
var ErrRange = errors.New("out of range")

const (
	all = 100 // per cent
	// unitedStates is how many degrees of United States proof one per cent has.
	unitedStates = 2
	// britishProof is the per cent by volume of old British proof, itself a rounding: its true meaning was a density.
	britishProof = 57.15
)

func in(abv float64) bool { return abv >= 0 && abv <= all }

// Proofs are a strength in per cent by volume as degrees of United States proof and of old British proof.
func Proofs(abv float64) (us, british float64, err error) {
	if !in(abv) {
		return 0, 0, ErrRange
	}
	return unitedStates * abv, all * abv / britishProof, nil
}

// OfUS is the per cent by volume of so many degrees of United States proof; OfBritish that of old British ones.
func OfUS(degrees float64) (float64, error) { return held(degrees / unitedStates) }

// OfBritish is the per cent by volume of so many degrees of old British proof.
func OfBritish(degrees float64) (float64, error) { return held(degrees * britishProof / all) }

func held(abv float64) (float64, error) {
	if !in(abv) {
		return 0, ErrRange
	}
	return abv, nil
}

// Volumes in millilitres. Both ounces are exact: 1/128 of the American gallon of 231 cubic inches and 1/160 of the
// imperial gallon.
const (
	Litre          = 1000.0
	USOunce        = 29.5735295625
	ImperialOunce  = 28.4130625
	USGallon       = 128 * USOunce
	ImperialGallon = 160 * ImperialOunce
)

// To is so many millilitres in a unit of so many millilitres.
func To(millilitres, unit float64) (float64, error) {
	if millilitres < 0 || unit <= 0 {
		return 0, ErrRange
	}
	return millilitres / unit, nil
}

// Densities are those of ethanol and water mixed, in grams in a millilitre, by whole per cent of ethanol by weight
// from none to all.
type Densities []float64

// Has says that there is one for every per cent.
func (d Densities) Has() bool { return len(d) == all+1 }

// alcohol is that of ethanol alone; water that of water.
func (d Densities) alcohol() float64 { return d[all] }
func (d Densities) water() float64   { return d[0] }

// volume is the per cent by volume of a mix of so much per cent by weight.
func (d Densities) volume(weight int) float64 { return float64(weight) * d[weight] / d.alcohol() }

// at is the density of a mix of so much per cent by volume, between those of the whole per cents by weight about it.
func (d Densities) at(abv float64) float64 {
	w := 0
	for w < all-1 && abv > d.volume(w+1) {
		w++
	}
	low, high := d.volume(w), d.volume(w+1)
	return d[w] + (d[w+1]-d[w])*(abv-low)/(high-low)
}

// Thinned is a spirit with water in it. Ideal is the water it takes were volumes to add up; Water what it truly
// takes, since the two take less room together than apart. Makes is what comes of it.
type Thinned struct{ Ideal, Water, Makes float64 }

// Thin is what water brings so many millilitres of a strength to another. All are volumes at 20 °C.
func (d Densities) Thin(millilitres, from, to float64) (Thinned, error) {
	if !d.Has() || millilitres <= 0 || to <= 0 || to > from || from > all {
		return Thinned{}, ErrRange
	}
	first, last := d.at(from), d.at(to)
	makes := millilitres * from / to
	return Thinned{Ideal: makes - millilitres, Water: math.Max(0, (makes*last-millilitres*first)/d.water()), Makes: makes}, nil
}

// Together is what so many millilitres of ethanol and of water make.
func (d Densities) Together(ethanol, water float64) (float64, error) {
	if !d.Has() || ethanol < 0 || water < 0 || ethanol+water == 0 {
		return 0, ErrRange
	}
	mass := ethanol*d.alcohol() + water*d.water()
	weight := all * ethanol * d.alcohol() / mass
	w := min(int(weight), all-1)
	return mass / (d[w] + (d[w+1]-d[w])*(weight-float64(w))), nil
}
