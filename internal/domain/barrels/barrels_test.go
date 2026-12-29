package barrels_test

import (
	"errors"
	"math"
	"testing"

	"inkwhisky/internal/domain/barrels"
)

// FR-091: a cell of the table is as it was measured; what is not in it is refused.
func TestShare(t *testing.T) {
	t.Parallel()
	s := barrels.Sets{Humid: []int{55, 60}, Angels: []barrels.Row{{Warm: 20, Lost: []float64{6.6, 6.25}}, {Warm: 21, Lost: []float64{7, 6.9}}}}
	if got, err := s.Share(20, 60); got != 6.25 || err != nil {
		t.Errorf("at 20 °C and 60%% it is %v, %v", got, err)
	}
	for _, place := range [][2]int{{5, 60}, {20, 61}} {
		if _, err := s.Share(place[0], place[1]); !errors.Is(err, barrels.ErrRange) {
			t.Errorf("%v: %v", place, err)
		}
	}
}

// FR-090: 200 litres, once and a half as high as wide, have 96.3 square centimetres to a litre; a larger cask of the
// same shape has less.
func TestHolding(t *testing.T) {
	t.Parallel()
	c, err := barrels.Holding(200, 1.5)
	if err != nil || math.Abs(c.PerLitre()-96.32) > .01 || math.Abs(c.Litres()-200) > 1e-9 || math.Abs(c.Radius-.2769) > 1e-4 || math.Abs(c.High-.8306) > 1e-4 {
		t.Errorf("a barrel is %+v with %v cm² to a litre, %v", c, c.PerLitre(), err)
	}
	if larger, _ := barrels.Holding(700, 1.5); larger.PerLitre() >= c.PerLitre() {
		t.Error("a larger cask has as much wood to a litre")
	}
	for _, bad := range [][2]float64{{0, 1}, {1, 0}} {
		if _, err := barrels.Holding(bad[0], bad[1]); !errors.Is(err, barrels.ErrRange) {
			t.Errorf("%v: %v", bad, err)
		}
	}
}
