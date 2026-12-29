package application

import (
	"slices"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"

	"inkwhisky/internal/domain/trade"
)

// known is a distillery that the reader visited or wrote a note of, by the name the reader gave it. Of is nil for
// one the app has no page of. Placed says that it stands on a map; no is its number there, 0 for one that has none.
type known struct {
	name             ink.Words
	of               *trade.Distillery
	placed           bool
	no               int
	visited, tasting []record.Entry
}

// mark is how it stands on the map: by its shape and its hue.
func (k known) mark() (leaves.Shape, string) {
	switch {
	case len(k.visited) > 0 && len(k.tasting) > 0:
		return leaves.Diamond, leaves.Cyan
	case len(k.visited) > 0:
		return leaves.Square, leaves.Green
	}
	return leaves.Round, leaves.Yellow
}

// under is what the reader did there, in words; of one with no place that it has none.
func (k known) under() string {
	switch {
	case !k.placed:
		return "no place known, so not on the map"
	case len(k.visited) > 0 && len(k.tasting) > 0:
		return "a visit and a note"
	case len(k.visited) > 0:
		return "visited " + record.Said(k.visited[0])
	}
	return "a note of " + record.Said(k.tasting[0])
}

// act is where a tap on it goes: to all there is on one the app knows, else to what was written last.
func (b *Book) act(k known) leaves.Act {
	switch {
	case k.of != nil:
		return leaves.To(leaves.At(Mine, HereView, k.of.ID))
	case len(k.visited) > 0:
		return b.mine.Opens(k.visited[0])
	}
	return b.mine.Opens(k.tasting[0])
}

// wentTo are the distilleries of the visits and the notes: first those with a place, then the others. A
// name written by hand alone is a distillery of its own, as nobody can read it here.
func (b *Book) wentTo() (out []known) {
	var bare []known
	met := map[string]*known{}
	var order []string
	for _, e := range b.written(MyVisit, MyNote) {
		name, d := e.Facts[house], b.houseOf(e)
		key := name
		if d != nil {
			key = d.ID
		}
		if key == "" {
			if hand := e.Words[diary.Name]; e.Sort == MyVisit && !hand.Empty() {
				hand.Strokes = ink.FirstLine(hand.Strokes)
				bare = append(bare, known{name: hand, visited: []record.Entry{e}})
			}
			continue
		}
		k := met[key]
		if k == nil {
			k = &known{name: ink.Words{Typed: name}, of: d}
			met[key], order = k, append(order, key)
		}
		if e.Sort == MyVisit {
			k.visited = append(k.visited, e)
		} else {
			k.tasting = append(k.tasting, e)
		}
	}
	var typed []known
	for _, key := range order {
		k := *met[key]
		if k.of != nil {
			if _, has := k.of.At(); has {
				k.placed = true
				out = append(out, k)
				continue
			}
		}
		typed = append(typed, k)
	}
	return append(append(out, typed...), bare...)
}

// numberDrop is from the middle of a mark to the baseline of the number in it.
const numberDrop = 11

// crowded is how many distilleries on the maps are too many for a number on each. The list then numbers those that it
// shows; the others stand as small marks.
const crowded = 40

// numbers are those of a list with a number on each that is to have one: all that have a place where they are few, else
// those of a part.
func numbers(all []known, part leaves.Part) []known {
	first, last := 0, len(all)
	if n := len(slices.DeleteFunc(slices.Clone(all), func(k known) bool { return !k.placed })); n > crowded {
		first, last = part.From, part.To
	}
	for i := first; i < last; i++ {
		if all[i].placed {
			all[i].no = i - first + 1
		}
	}
	return all
}

// numberOf is the mark of one with its number in it.
func numberOf(k known, x, y float64) []leaves.Mark {
	const px = 30
	shape, hue := k.mark()
	return append(leaves.Dot(x, y, shape, hue, ball), leaves.Text{Words: figure(k.no), X: x, Y: y + numberDrop, Px: px, Looks: leaves.Bold, Anchor: leaves.Middle})
}

// marks are some of them on a map of an extent. Numbers that would cover one another stand apart, each with a line
// to its place.
func (b *Book) marks(of geography.Extent, some []known) leaves.Drawing {
	return func(r leaves.Room) []leaves.Mark {
		const line, spot, edge, small = 4, 7, 3, 12
		out := []leaves.Mark{b.lands(r, of, of.Whole(), edge)}
		at := wholly(r, of)
		var places [][2]float64
		var told []known
		for _, k := range some {
			p, _ := k.of.At()
			x, y := at(p)
			if k.no == 0 {
				shape, hue := k.mark()
				out = append(out, leaves.Dot(x, y, shape, hue, small)...)
				continue
			}
			places, told = append(places, [2]float64{x, y}), append(told, k)
		}
		stands := spread(places, r)
		for i, p := range places {
			if p != stands[i] {
				out = append(out, leaves.Line(p[0], p[1], stands[i][0], stands[i][1], line, ""), leaves.Disc{X: p[0], Y: p[1], R: spot, Fill: leaves.Fill{Hue: leaves.Black}})
			}
		}
		for i, p := range stands {
			out = append(out, numberOf(told[i], p[0], p[1])...)
		}
		return out
	}
}

// wholly is where places stand on a map of the whole of an extent.
func wholly(r leaves.Room, of geography.Extent) func(geography.Place) (float64, float64) {
	at := on(r, of, of.Whole(), 0)
	return func(p geography.Place) (float64, float64) {
		x, y, _ := at(p)
		return x, y
	}
}

// listed are some of them as rows, each with its mark on the map; a dash stands for one that is not on it.
func (b *Book) listed(some []known) leaves.Draw {
	const low, most = 96, 118
	var acts []leaves.Act // read here, as two drawings may be made at once
	for _, k := range some {
		acts = append(acts, b.act(k))
	}
	return leaves.Draw{Low: low * len(some), Most: most * len(some), What: func(r leaves.Room) (out []leaves.Mark) {
		const left, px, small, half, end, handHigh, handMost = 88, 38, 34, 14, 40, 52, .6
		h, middle := r.H/float64(len(some)), float64(ball+12)
		for i, k := range some {
			y := h * float64(i)
			mid := y + h/2
			if k.placed {
				out = append(out, numberOf(k, middle, mid)...)
			} else {
				out = append(out, leaves.Line(middle-half, mid, middle+half, mid, 5, ""))
			}
			room := r.W - left - end
			if len(k.name.Strokes) > 0 {
				out = append(out, leaves.Hand{Strokes: k.name.Strokes, X: left, Y: mid - handHigh, W: room, H: handHigh, Most: handMost})
			} else {
				out = append(out, leaves.Text{Words: k.name.Typed, X: left, Y: mid - 4, Px: px, Looks: leaves.Bold, Room: room, Least: 32, Cut: true})
			}
			out = append(out, leaves.Text{Words: k.under(), X: left, Y: mid + small + 2, Px: small, Room: room, Least: 30}, chevron(r.W, mid), leaves.Line(0, y+h, r.W, y+h, 2, leaves.Grey), leaves.Tap{Y: y, W: r.W, H: h, Act: acts[i]})
		}
		return out
	}}
}

// mapKey tells the marks by their shape and their hue.
func mapKey(across int) leaves.Draw {
	const row, px, size, left = 58, 34, 20, 68
	kinds := []struct {
		as    known
		words string
	}{{known{visited: make([]record.Entry, 1)}, "you visited it"}, {known{tasting: make([]record.Entry, 1)}, "you wrote a note"}, {known{visited: make([]record.Entry, 1), tasting: make([]record.Entry, 1)}, "both of them"}}
	down := (len(kinds) + across - 1) / across
	return leaves.Draw{Low: row * down, Most: row * down, What: func(r leaves.Room) (out []leaves.Mark) {
		each := r.W / float64(across)
		for i, k := range kinds {
			x, y := each*float64(i%across), row*(float64(i/across)+.5)
			shape, hue := k.as.mark()
			out = append(out, leaves.Dot(x+size+8, y, shape, hue, size)...)
			out = append(out, leaves.Text{Words: k.words, X: x + left, Y: y + 12, Px: px, Room: each - left - 8, Least: 30})
		}
		return out
	}}
}

// myMap is the page of the distilleries that the reader visited or wrote a note of, on the app's own maps; one with
// no place known stands in words alone.
func (b *Book) myMap(from int) leaves.Leaf {
	const each = 5
	all := b.wentTo()
	part := leaves.PartOf(len(all), each, from)
	all = numbers(all, part)
	out := b.mine.Leaf("My map", "Yours, on the maps of InkWhisky. "+outlines+" Places: "+wiki+".", leaves.Button{}, b.begins("New visit", MyVisit), b.begins("New note", MyNote))
	if len(all) == 0 {
		return both(out, leaves.Name{Name: "No distillery yet"}, says("Once a visit or a note of yours names a distillery, it stands here on the map."), leaves.Draw{What: b.marks(scotlandOf, nil), Low: 500, Weight: 1})
	}
	var home, away []known
	for _, k := range all {
		switch {
		case !k.placed:
		case k.of.Country == trade.Scotland:
			home = append(home, k)
		default:
			away = append(away, k)
		}
	}
	out.Listing = leaves.Listing{Rows: len(all), Wide: each, Tall: each}
	list := []leaves.Block{bar("Where they are", paged(part)), b.listed(all[part.From:part.To])}
	scotland := func(low int) []leaves.Block {
		return []leaves.Block{bar("Scotland", ""), leaves.Draw{What: b.marks(scotlandOf, home), Low: low, Weight: 1}}
	}
	abroad := func(low, most int) []leaves.Block {
		return []leaves.Block{bar("Elsewhere", ""), leaves.Draw{What: b.marks(worldOf, away), Low: low, Most: most, Weight: 1}}
	}
	const share, high, worldLow, worldMost, tallLow = .7, 700, 330, 520, 760
	switch {
	case len(home) > 0 && len(away) > 0:
		out.Wide = []leaves.Column{{Share: share, Blocks: scotland(high)}, {Share: 1, Blocks: flat(abroad(worldLow, worldMost), []leaves.Block{mapKey(3)}, list)}}
		out.Tall = flat([]leaves.Block{leaves.Split{Weight: 1, Parts: []leaves.Column{{Share: 1, Blocks: scotland(tallLow)}, {Share: 1.1, Blocks: flat(list, []leaves.Block{mapKey(1)})}}}}, abroad(worldLow, worldMost))
	case len(home) > 0:
		out = beside(out, share, scotland(high), flat([]leaves.Block{mapKey(3)}, list))
	case len(away) > 0:
		out = both(out, flat(abroad(worldLow, 0), []leaves.Block{mapKey(3)}, list)...)
	default:
		out = both(out, append(list, says("None of them has a place that is known, so there is no map of them."))...)
	}
	return out
}
