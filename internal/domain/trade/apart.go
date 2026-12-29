package trade

import (
	"math"

	"remarkablepro-common/domain/geography"
)

// earth is the mean radius of the Earth in kilometres.
const earth = 6371

// apart is how far two places are from one another along the ground, in kilometres.
func apart(a, b geography.Place) float64 {
	const half = math.Pi / 180
	up, along := (b.Lat-a.Lat)*half/2, (b.Lon-a.Lon)*half/2
	h := math.Pow(math.Sin(up), 2) + math.Cos(a.Lat*half)*math.Cos(b.Lat*half)*math.Pow(math.Sin(along), 2)
	return 2 * earth * math.Asin(math.Sqrt(h))
}

// Apart is how far two distilleries are from one another in kilometres; false where one of them is on no map.
func Apart(a, b Distillery) (float64, bool) {
	p, has := a.At()
	q, also := b.At()
	return apart(p, q), has && also
}
