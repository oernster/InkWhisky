package application_test

import (
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/testkit/leafkit"

	"inkwhisky/internal/application"
	"inkwhisky/testkit"
)

// FR-085, FR-086: five instruments and a page to read; each tells its own reason to go no further.
func TestTheInstruments(t *testing.T) {
	t.Parallel()
	goes(t, page(t, at(application.Laboratory, "")), "page/dilute", "page/proof", "page/volume", "page/shape", "page/loss")
	for ref, reason := range map[string]string{
		"page/proof": "Pure alcohol is 200 US proof.", "page/volume": "Whose ounce?", "page/shape": "Without a height it holds nothing.", "page/loss": "The table begins at 10 °C.", "page/dilute": "Water",
	} {
		p := see(t, ref)
		holds(t, p, reason)
		if _, has := p.Ways["Start again"]; !has {
			t.Errorf("%s cannot start again: %v", ref, p.Ways)
		}
	}
}

// FR-087: 100 mL from 60% to 40% are 50 mL and 150 mL by the plain sum, 51.38 mL by the densities.
func TestDiluting(t *testing.T) {
	t.Parallel()
	const tenths = 10
	for _, c := range []struct {
		have, from, want int
		says             []string
	}{{100, 60, 40, []string{"51.38", "50", "150"}}, {50, 55, 50, []string{"it truly takes 5.168 mL"}}, {200, 65, 46, []string{"282.6", "82.61", "85.64"}}, {100, 40, 40, []string{"0"}}} {
		holds(t, see(t, "page/dilute", to("dilute.have", c.have), to("dilute.from", c.from*tenths), to("dilute.want", c.want*tenths)), c.says...)
	}
}

// FR-087: a strength wanted above the one that is held follows it: water cannot make it stronger.
func TestWaterMakesNothingStronger(t *testing.T) {
	t.Parallel()
	b := testkit.Book()
	r := b.Rack()
	for _, c := range []struct {
		from, want int
		turned     string
	}{{40, 60, "dilute.want"}, {30, 40, "dilute.from"}} {
		set := b.Settled(r.With(r.With(dials.Set{}, "dilute.from", c.from), "dilute.want", c.want), c.turned)
		if from, want := r.At(set, "dilute.from"), r.At(set, "dilute.want"); want != from || from != c.from {
			t.Errorf("%d wanted of %d after %s", want, from, c.turned)
		}
	}
	allowed := r.With(r.With(dials.Set{}, "dilute.from", 60), "dilute.want", 40)
	if got := b.Settled(allowed, "dilute.want"); r.At(got, "dilute.want") != 40 {
		t.Error("a weaker strength is changed")
	}
}

// FR-088: 40% is 80 US proof and 70 old British, whichever of the three is set.
func TestStrengthAndProof(t *testing.T) {
	t.Parallel()
	holds(t, see(t, "page/proof"), "40 %", "80", "70")
	holds(t, see(t, "page/proof", to("proof.set", 1), to("proof.us", 100)), "50 %", "100", "Set by volume")
	holds(t, see(t, "page/proof", to("proof.set", 2), to("proof.old", 100)), "57.15 %", "Set by volume")
	last := testkit.Book().Rack()["proof.old"].Most
	holds(t, see(t, "page/proof", to("proof.set", 2), to("proof.old", last)), "99.441 %")
	holds(t, see(t, "page/proof", to("proof.abv", 0)), "0 %")
}

// FR-009: a strength set to 43% is still 43% after a look at the front page.
func TestASettingStays(t *testing.T) {
	t.Parallel()
	const set = 430
	kept := &commonkit.Kept[dials.Set]{}
	desk := leafkit.Desk(testkit.Book(), kept)
	proof := leaves.To(leads("page/proof"))
	for _, a := range []leaves.Act{proof, leaves.Put(to("proof.abv", set)), leaves.To(leaves.Link{}), proof} {
		desk.Do(a)
	}
	if now := testkit.Book().Rack().At(kept.State, "proof.abv"); now != set {
		t.Errorf("the strength is %d", now)
	}
}

// FR-089: the word gallon never stands without its country.
func TestVolumes(t *testing.T) {
	t.Parallel()
	for unit := range 3 {
		p := see(t, "page/volume", to("volume.set", unit))
		holds(t, p, "US gallon", "Imperial gallon", "29.57 mL", "28.41 mL")
	}
}

// FR-090: 200 L at 1.5 to 1 give 96.32 cm² a litre; two lengths give the same as what they hold.
func TestWoodToALitre(t *testing.T) {
	t.Parallel()
	holds(t, see(t, "page/shape"), "96.32 cm²", "200 L", "250 L", "700 L")
	holds(t, see(t, "page/shape", to("shape.two", 1)), "Height", "Width", "Set what it holds")
}

// FR-091: a cell of the table; nothing between two cells.
func TestAYearInTheStore(t *testing.T) {
	t.Parallel()
	rack := testkit.Book().Rack()
	for warm := range rack["loss.warm"].Most + 1 {
		for damp := range rack["loss.damp"].Most + 1 {
			if warm >= rack["loss.warm"].Least {
				holds(t, see(t, "page/loss", to("loss.warm", warm), to("loss.damp", damp)), "Measured", "Lost in a year")
			}
		}
	}
}
