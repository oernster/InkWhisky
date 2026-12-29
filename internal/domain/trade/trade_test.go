package trade_test

import (
	"slices"
	"testing"

	"inkwhisky/internal/domain/trade"
)

func on(v float64) *float64 { return &v }

// some are five distilleries made for the tests.
var some = trade.List{
	{ID: "a", Country: "Scotland", Region: "Islay", Year: 1815, State: trade.Working, Wash: 1, Spirit: 1, Lat: on(55.6), Lon: on(-6.1)},
	{ID: "b", Country: "Scotland", Region: "Speyside", Year: 1824, State: trade.Closed, Wash: 10, Spirit: 18, Lat: on(57.5), Lon: on(-3.2)},
	{ID: "c", Country: "Japan", Year: 1923, State: trade.NotKnown, Wash: 6, Lat: on(34.9), Lon: on(135.7)},
	{ID: "d", Country: "Scotland", Region: "Islay", State: trade.Working, Wash: 2, Spirit: 2, Lat: on(55.7), Lon: on(-6.2)},
	{ID: "e", Country: "India", Year: 1815, State: trade.Working},
}

func ids(l trade.List) (out string) {
	for _, d := range l {
		out += d.ID
	}
	return out
}

// FR-024, FR-028, FR-031, FR-035: the lists are counted and sorted by what is known alone.
func TestLists(t *testing.T) {
	t.Parallel()
	for what, c := range map[string]struct{ got, want string }{
		"in Scotland": {ids(some.In("Scotland")), "abd"}, "of Islay": {ids(some.Of("Islay")), "ad"}, "on the map": {ids(some.Placed()), "abcd"}, "by founding": {ids(some.Founding()), "aebc"},
		"most stills": {ids(some.Stills(false)), "bda"}, "fewest stills": {ids(some.Stills(true)), "adb"}, "near a": {ids(some.Near(some[0])), "dbc"}, "near one on no map": {ids(some.Near(some[4])), ""},
	} {
		if c.got != c.want {
			t.Errorf("%s: %q, not %q", what, c.got, c.want)
		}
	}
	if d := some.One("c"); d == nil || d.Country != "Japan" || some.One("z") != nil {
		t.Errorf("c is %+v", d)
	}
	if n := some.Are(trade.Working); n != 3 {
		t.Errorf("%d work", n)
	}
	if got, want := some.Countries(), []trade.Counted{{Name: "Scotland", N: 3}, {Name: "India", N: 1}, {Name: "Japan", N: 1}}; !slices.Equal(got, want) {
		t.Errorf("the countries are %v", got)
	}
}

// FR-030, FR-033: a distillery with no place is nowhere; one of which one kind of still is known has no count.
func TestWhatIsNotKnown(t *testing.T) {
	t.Parallel()
	if _, has := some[4].At(); has {
		t.Error("a place that nobody gives")
	}
	if _, known := some[2].Pots(); known {
		t.Error("a count of stills from half of them")
	}
	if _, has := trade.Apart(some[0], some[4]); has {
		t.Error("a way to nowhere")
	}
}

// FR-036: the way between two is that along the ground.
func TestApart(t *testing.T) {
	t.Parallel()
	km, has := trade.Apart(trade.Distillery{Lat: on(0), Lon: on(0)}, trade.Distillery{Lat: on(0), Lon: on(90)})
	if !has || int(km) != 10007 {
		t.Errorf("a quarter round the world is %v km", km)
	}
}

// FR-037: the bottlings of a distillery by strength, by name or by age; one of no age stands last.
func TestShelf(t *testing.T) {
	t.Parallel()
	all := trade.Shelf{{Name: "b", ABV: 46, Distillery: "x"}, {Name: "A", ABV: 40, Age: 12, Distillery: "x"}, {Name: "c", ABV: 46, Age: 10, Distillery: "x"}, {Name: "z", ABV: 50}, {Name: "y", Distillery: "w"}}
	for by, want := range map[trade.Order]string{trade.ByStrength: "bcA", trade.ByName: "Abc", trade.ByAge: "Acb"} {
		got := ""
		for _, b := range all.Of("x").Sorted(by) {
			got += b.Name
		}
		if got != want {
			t.Errorf("sorted by %d: %s, not %s", by, got, want)
		}
	}
	if bottles, of := all.Tied(); bottles != 4 || of != 2 {
		t.Errorf("%d bottlings are tied to %d distilleries", bottles, of)
	}
}

// FR-038: the tens of years run on, with those that had nothing.
func TestRoll(t *testing.T) {
	t.Parallel()
	r := trade.Roll{{Name: "a", Land: "Scotland", Founded: 1823}, {Name: "b", Land: "Scotland", Founded: 1829}, {Name: "c", Land: "Scotland", Gone: true, Shut: 1843}, {Name: "d", Land: "Scotland", Gone: true}, {Name: "e", Land: "Ireland"}}
	if got, want := r.Decades("Scotland"), []trade.Decade{{From: 1820, Founded: 2}, {From: 1830}, {From: 1840, Shut: 1}}; !slices.Equal(got, want) {
		t.Errorf("the decades are %v", got)
	}
	if got := r.Decades("Ireland"); got != nil {
		t.Errorf("a land with no year has %v", got)
	}
	if gone := r.Of("Scotland", true).Shutting(); len(gone) != 2 || gone[0].Name != "c" {
		t.Errorf("those that are gone: %v", gone)
	}
}
