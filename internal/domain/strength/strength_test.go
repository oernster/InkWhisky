package strength_test

import (
	"errors"
	"math"
	"testing"

	"inkwhisky/internal/domain/strength"
)

func near(a, b float64) bool { return math.Abs(a-b) < .005 }

// FR-088: 40% is 80 US proof and 70 of the old British measure; each comes back to itself.
func TestProofs(t *testing.T) {
	t.Parallel()
	for abv, want := range map[float64][2]float64{0: {0, 0}, 40: {80, 69.99}, 50: {100, 87.49}, 57.15: {114.3, 100}, 100: {200, 174.98}} {
		us, old, err := strength.Proofs(abv)
		if err != nil || !near(us, want[0]) || !near(old, want[1]) {
			t.Errorf("%v%% is %v US and %v old British proof, %v; not %v", abv, us, old, err, want)
		}
		if again, err := strength.OfUS(us); err != nil || !near(again, abv) {
			t.Errorf("%v US proof is %v%%, %v", us, again, err)
		}
		if again, err := strength.OfBritish(old); err != nil || !near(again, abv) {
			t.Errorf("%v old British proof is %v%%, %v", old, again, err)
		}
	}
}

// FR-088: nothing is stronger than pure alcohol.
func TestAProofPastPureAlcoholIsRefused(t *testing.T) {
	t.Parallel()
	_, _, high := strength.Proofs(101)
	_, _, low := strength.Proofs(-1)
	_, us := strength.OfUS(210)
	_, old := strength.OfBritish(180)
	for what, err := range map[string]error{"101%": high, "under nothing": low, "210 US proof": us, "180 old British": old} {
		if !errors.Is(err, strength.ErrRange) {
			t.Errorf("%s: %v", what, err)
		}
	}
}

// FR-089: 200 litres are 52.8 US gallons and 44.0 imperial ones; the ounces are those of the two countries.
func TestVolumes(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ ml, unit, want float64 }{
		{200 * strength.Litre, strength.USGallon, 52.83}, {200 * strength.Litre, strength.ImperialGallon, 43.99}, {700 * strength.Litre, strength.USGallon, 184.92}, {700 * strength.Litre, strength.ImperialGallon, 153.98},
		{strength.USGallon, strength.Litre, 3.79}, {strength.ImperialGallon, strength.Litre, 4.55}, {strength.USGallon, strength.USOunce, 128}, {strength.ImperialGallon, strength.ImperialOunce, 160},
	} {
		if got, err := strength.To(c.ml, c.unit); err != nil || !near(got, c.want) {
			t.Errorf("%v mL in units of %v is %v, %v; not %v", c.ml, c.unit, got, err, c.want)
		}
	}
	for _, bad := range [][2]float64{{-1, 1}, {1, 0}} {
		if _, err := strength.To(bad[0], bad[1]); !errors.Is(err, strength.ErrRange) {
			t.Errorf("%v: %v", bad, err)
		}
	}
}

// flat is a made table: densities that fall evenly from water to alcohol. The real one has its cases where it is
// built in.
func flat() strength.Densities {
	var d strength.Densities
	for w := range 101 {
		d = append(d, 1-.2*float64(w)/100)
	}
	return d
}

// FR-087: volumes that add up are said beside what is truly made, which is never less water than none.
func TestThin(t *testing.T) {
	t.Parallel()
	got, err := flat().Thin(100, 60, 40)
	if err != nil || !near(got.Makes, 150) || !near(got.Ideal, 50) || got.Water <= 0 {
		t.Errorf("100 mL from 60 to 40 is %+v, %v", got, err)
	}
	if same, err := flat().Thin(100, 100, 100); err != nil || !near(same.Water, 0) || !near(same.Makes, 100) {
		t.Errorf("no water is %+v, %v", same, err)
	}
	for what, c := range map[string][3]float64{"stronger": {100, 40, 60}, "none of it": {0, 60, 40}, "to nothing": {100, 60, 0}, "past pure": {100, 120, 40}} {
		if _, err := flat().Thin(c[0], c[1], c[2]); !errors.Is(err, strength.ErrRange) {
			t.Errorf("%s: %v", what, err)
		}
	}
}

// FR-073: what two volumes make follows from their weights and the table.
func TestTogether(t *testing.T) {
	t.Parallel()
	d := flat()
	for ethanol, want := range map[float64]float64{0: 100, 100: 100} {
		if got, err := d.Together(ethanol, 100-ethanol); err != nil || !near(got, want) {
			t.Errorf("%v mL of ethanol makes %v, %v", ethanol, got, err)
		}
	}
	mixed, err := d.Together(50, 50)
	weight := 100 * 50 * .8 / 90.0
	if want := 90 / (1 - .2*weight/100); err != nil || !near(mixed, want) {
		t.Errorf("half and half is %v, %v; not %v", mixed, err, want)
	}
	for _, bad := range [][2]float64{{-1, 1}, {1, -1}, {0, 0}} {
		if _, err := d.Together(bad[0], bad[1]); !errors.Is(err, strength.ErrRange) {
			t.Errorf("%v: %v", bad, err)
		}
	}
}

// A table that is short answers nothing rather than something wrong.
func TestAShortTableAnswersNothing(t *testing.T) {
	t.Parallel()
	short := strength.Densities{1, .8}
	_, thin := short.Thin(100, 60, 40)
	_, both := short.Together(1, 1)
	for what, err := range map[string]error{"thin": thin, "together": both} {
		if !errors.Is(err, strength.ErrRange) {
			t.Errorf("%s: %v", what, err)
		}
	}
}
