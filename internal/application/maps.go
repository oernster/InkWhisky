package application

import (
	"math"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/domain/told"

	"inkwhisky/internal/domain/trade"
)

// The parts of the world the maps show. squeezed is how long a degree of longitude is drawn in the north of
// Britain beside one of latitude.
const squeezed = .55

var (
	worldOf    = geography.Extent{West: -128, South: -47, East: 180, North: 67, Squeeze: 1, MostZoom: 1}
	scotlandOf = geography.Extent{West: -7.75, South: 54.6, East: -1.55, North: 59.45, Squeeze: squeezed, MostZoom: closest}
	lineOf     = geography.Extent{West: -5.15, South: 55.72, East: -3.05, North: 56.62, Squeeze: squeezed, MostZoom: 1}
)

// marked is how each region stands on the map of Scotland, never by its hue alone.
var marked = map[string]struct {
	shape leaves.Shape
	hue   string
}{"Speyside": {leaves.Square, leaves.Yellow}, "Highland": {leaves.Round, leaves.Green}, "Lowland": {leaves.Up, leaves.Cyan}, "Islay": {leaves.Diamond, leaves.Red}, "Campbeltown": {leaves.Down, leaves.Purple}, "Islands": {leaves.Round, leaves.White}}

// lands is the outline map of an extent.
func (b *Book) lands(r leaves.Room, of geography.Extent, view geography.View, edge float64) leaves.Lands {
	return leaves.Lands{W: r.W, H: r.H, Extent: of, View: view, Of: b.Outlines, Edge: edge}
}

// on is where places stand on a map of an extent in a room, with whether they are on it by a margin.
func on(r leaves.Room, of geography.Extent, view geography.View, margin float64) func(geography.Place) (float64, float64, bool) {
	frame := of.On(view, int(r.W), int(r.H))
	return func(p geography.Place) (float64, float64, bool) {
		x, y := frame.Pixel(p)
		return x, y, x > margin && y > margin && x < r.W-margin && y < r.H-margin
	}
}

// worldMap has every distillery that stands on the map as a dot over the countries that have one.
func (b *Book) worldMap(r leaves.Room) []leaves.Mark {
	m := b.lands(r, worldOf, worldOf.Whole(), 1)
	m.Fills, m.Acts = map[string]leaves.Fill{}, map[string]leaves.Act{}
	for _, c := range b.Distilleries.Countries() {
		code := codes[c.Name]
		m.Fills[code] = leaves.Fill{Hue: leaves.Yellow}
		if _, met := m.Acts[code]; !met { // the first is the one with the most
			m.Acts[code] = b.pages.Act(told.Ref(country + "/" + slug(c.Name)))
		}
	}
	out := []leaves.Mark{m}
	at := on(r, worldOf, worldOf.Whole(), 0)
	const round, edge = 7, 3
	for _, d := range b.Distilleries.Placed() {
		p, _ := d.At()
		if x, y, there := at(p); there {
			out = append(out, leaves.Disc{X: x, Y: y, R: round, Fill: leaves.Fill{Hue: leaves.Red}, Edge: edge})
		}
	}
	return out
}

// regioned are the distilleries of Scotland by the mark of their region; where byState is set, by whether they work.
func (b *Book) regioned(of geography.Extent, view geography.View, some trade.List, line, byState bool, size float64) leaves.Drawing {
	return func(r leaves.Room) []leaves.Mark {
		out := []leaves.Mark{b.lands(r, of, view, 3)}
		at := on(r, of, view, size)
		for _, d := range some.Placed() {
			p, _ := d.At()
			x, y, there := at(p)
			as := marked[d.Region]
			if !there || as.hue == "" {
				continue
			}
			if byState {
				as.shape, as.hue = leaves.Round, stateHues[d.State]
			}
			out = append(out, leaves.Dot(x, y, as.shape, as.hue, size)...)
		}
		if line {
			out = append(out, b.lined(at)...)
		}
		return out
	}
}

// lined are the points the law names, joined by straight lines: a sketch of its line.
func (b *Book) lined(at func(geography.Place) (float64, float64, bool)) []leaves.Mark {
	var line [][2]float64
	for _, p := range b.Line {
		x, y, _ := at(geography.Place{Lon: p.Lon, Lat: p.Lat})
		line = append(line, [2]float64{x, y})
	}
	out := []leaves.Mark{leaves.Poly{At: line, Edge: 16, Ink: leaves.White}, leaves.Poly{At: line, Edge: 9, Dash: [2]float64{22, 9}}}
	for _, p := range line {
		out = append(out, leaves.Disc{X: p[0], Y: p[1], R: 7, Fill: leaves.Fill{Hue: leaves.Black}})
	}
	return out
}

// theLine is the line closer, each of its points by its number.
func (b *Book) theLine(r leaves.Room) []leaves.Mark {
	const px, drop, edge = 32, 12, 4
	at := on(r, lineOf, lineOf.Whole(), 0)
	out := append([]leaves.Mark{b.lands(r, lineOf, lineOf.Whole(), 3)}, b.lined(at)...)
	beside := [][2]float64{{-34, 34}, {-6, -44}, {16, -42}, {6, 46}, {44, 22}, {20, -44}}
	for i, p := range b.Line {
		x, y, _ := at(geography.Place{Lon: p.Lon, Lat: p.Lat})
		x, y = x+beside[i][0], y+beside[i][1]
		out = append(out, leaves.Disc{X: x, Y: y, R: ball, Fill: leaves.Fill{Hue: leaves.Yellow}, Edge: edge}, leaves.Text{Words: figure(i + 1), X: x, Y: y + drop, Px: px, Looks: leaves.Bold, Anchor: leaves.Middle})
	}
	return out
}

// ball is how large a numbered mark is.
const ball = 25

// stateHues are the marks of the states on a map.
var stateHues = map[trade.State]string{trade.Working: leaves.Red, trade.Closed: leaves.White, trade.NotKnown: leaves.Grey}

// stateKey tells the marks of those states that some distilleries have.
func stateKey(of trade.List, across int) leaves.Key {
	key := leaves.Key{Across: across}
	for _, s := range trade.States {
		if n := of.Are(s); n > 0 {
			key.Rows = append(key.Rows, leaves.Keyed{Fill: leaves.Fill{Hue: stateHues[s]}, Words: said(s), End: figure(n)})
		}
	}
	return key
}

// framing is the extent that holds some distilleries with room around them, no closer than leastWide degrees.
func framing(some trade.List) geography.Extent {
	const around, close, far, pole = .12, .35, 3, 85
	leastTall := close
	if some[0].Country != trade.Scotland { // far enough for a shore to be on it
		leastTall = far
	}
	first, _ := some[0].At()
	e := geography.Extent{West: first.Lon, East: first.Lon, South: first.Lat, North: first.Lat, MostZoom: 1}
	for _, d := range some {
		p, _ := d.At()
		e.West, e.East, e.South, e.North = min(e.West, p.Lon), max(e.East, p.Lon), min(e.South, p.Lat), max(e.North, p.Lat)
	}
	middle := (e.South + e.North) / 2
	e.Squeeze = math.Cos(middle * math.Pi / 180)
	tall := max((e.North-e.South)*around, leastTall)
	wide := max((e.East-e.West)*around, leastTall/e.Squeeze)
	e.West, e.East, e.South, e.North = e.West-wide, e.East+wide, max(e.South-tall, -pole), min(e.North+tall, pole)
	return e
}

// numbered are some distilleries on a map of their own by their number, each a way to its page. Marks
// that would cover one another stand apart, each with a line to its place.
func (b *Book) numbered(some trade.List) leaves.Drawing {
	return func(r leaves.Room) []leaves.Mark {
		const px, drop, edge, line, spot, target = 30, 11, 4, 4, 7, 90
		of := framing(some)
		view := of.Whole()
		out := []leaves.Mark{b.lands(r, of, view, 3)}
		at := on(r, of, view, ball)
		var places [][2]float64
		for _, d := range some {
			p, _ := d.At()
			x, y, _ := at(p)
			places = append(places, [2]float64{x, y})
		}
		stands := spread(places, r)
		for i, p := range places {
			if p != stands[i] {
				out = append(out, leaves.Line(p[0], p[1], stands[i][0], stands[i][1], line, ""), leaves.Disc{X: p[0], Y: p[1], R: spot, Fill: leaves.Fill{Hue: leaves.Black}})
			}
		}
		for i, p := range stands {
			out = append(out, leaves.Disc{X: p[0], Y: p[1], R: ball + 1, Fill: leaves.Fill{Hue: stateHues[some[i].State]}, Edge: edge},
				leaves.Text{Words: figure(1 + i), X: p[0], Y: p[1] + drop, Px: px, Looks: leaves.Bold, Anchor: leaves.Middle})
		}
		if len(some) == 1 {
			out = append(out, leaves.Tap{X: stands[0][0] - target/2, Y: stands[0][1] - target/2, W: target, H: target, Act: b.pages.Act(told.Ref(distillery + "/" + some[0].ID))})
		}
		return out
	}
}

// spread moves marks step by step until none covers another, held within the room.
func spread(places [][2]float64, r leaves.Room) [][2]float64 {
	const rounds, apart, by = 300, 2*ball + 8, 2
	out := append([][2]float64(nil), places...)
	for range rounds {
		moved := false
		for i := range out {
			for k := range out {
				if i == k {
					continue
				}
				dx, dy := out[i][0]-out[k][0], out[i][1]-out[k][1]
				far := math.Hypot(dx, dy)
				if far >= apart {
					continue
				}
				if far < 1 { // two at one place: each its own way
					dx, dy, far = math.Cos(float64(i)), math.Sin(float64(i)), 1
				}
				moved = true
				out[i][0] = min(max(out[i][0]+dx/far*by, ball+4), r.W-ball-4)
				out[i][1] = min(max(out[i][1]+dy/far*by, ball+4), r.H-ball-4)
			}
		}
		if !moved {
			break
		}
	}
	return out
}
