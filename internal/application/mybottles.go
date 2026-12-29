package application

import (
	"cmp"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
)

// bottled is the side of a bottle from its mouth down: how far down and how far out, both as shares of its height.
var bottled = slices.Concat([][2]float64{{0, .052}, {.03, .052}, {.035, .044}, {.22, .044}}, smooth([][2]float64{{.26, .046}, {.31, .075}, {.36, .14}, {.42, .168}, {.48, .17}}), [][2]float64{{.965, .17}, {.99, .162}, {1, .145}})

// bottleWide is how wide a bottle is as a share of its height, with the room its stopper takes beside it.
const bottleWide, stopperRoom = .34, .12

// The glass of a bottle: green, whatever is in it. An empty one is white. How much is left is never drawn.
var glassFill = map[string]leaves.Fill{Closed: {Hue: leaves.Green}, Open: {Hue: leaves.Green}, Empty: white}

// bottleIn is a bottle in a box, its foot at the foot of the box: closed with its cap on, open with its stopper
// beside it, empty with neither; dashed where nobody said which. Label is what stands on its label, line by line, where
// it is wide enough for that.
func bottleIn(r leaves.Room, is string, label []string, x, y, w, h float64) []leaves.Mark {
	const edge, thin, px, least, step = 6, 4, 40, 34, 46
	const capTall, capWide, corkTall, corkWide, top, foot = .15, .062, .075, .036, .56, .88 // shares of its height
	s := min(h, w/(bottleWide+2*stopperRoom))
	cx, up := x+w/2, y+h-s
	var side, other [][2]float64
	for _, p := range bottled {
		side, other = append(side, [2]float64{cx - p[1]*s, up + p[0]*s}), append(other, [2]float64{cx + p[1]*s, up + p[0]*s})
	}
	slices.Reverse(other)
	shape := append(side, other...)
	fill, known := glassFill[is]
	if !known {
		return []leaves.Mark{leaves.Poly{At: append(shape, shape[0]), Edge: thin, Dash: [2]float64{16, 12}}}
	}
	out := []leaves.Mark{compendium.Area(shape, fill, edge)}
	switch is {
	case Closed:
		out = append(out, leaves.Box(cx-capWide*s, up-2, 2*capWide*s, capTall*s, leaves.Fill{Hue: leaves.Black}, 0))
	case Open:
		at := cx + (bottleWide/2+stopperRoom*.55)*s
		out = append(out, leaves.Box(at-corkWide*s, y+h-corkTall*s, 2*corkWide*s, corkTall*s, woodFill, thin), leaves.Box(at-corkWide*1.35*s, y+h-(corkTall+.03)*s, 2.7*corkWide*s, .035*s, leaves.Fill{Hue: leaves.Black}, 0))
	}
	wide, high := bottleWide*s, (foot-top)*s
	out = append(out, leaves.Box(cx-wide/2, up+top*s, wide, high, white, thin))
	first := up + top*s + high/2 + 14 - step*float64(len(label)-1)/2
	for i, words := range label {
		if r.Width(words, least, leaves.Bold) > wide-2*thin {
			continue
		}
		out = append(out, leaves.Text{Words: words, X: cx, Y: first + step*float64(i), Px: px, Least: least, Room: wide - 2*thin, Looks: leaves.Bold, Anchor: leaves.Middle})
	}
	return out
}

// bottleSign is a closed bottle, the sign for them all, with air over its cap and under its foot.
func bottleSign(r leaves.Room) []leaves.Mark {
	const air = .05
	return bottleIn(r, Closed, nil, 0, r.H*air, r.W, r.H*(1-2*air))
}

// onLabel is what the label of a bottle says of what is written down: its strength and its volume.
func (b *Book) onLabel(e record.Entry) (out []string) {
	for _, id := range []string{alcohol, volumeOf} {
		if e.Facts[id] != "" {
			out = append(out, b.field(MyBottle, id).Said(e.Facts[id]))
		}
	}
	return out
}

// how is the state of a bottle in words, on every drawing of it.
func how(e record.Entry) string { return cmp.Or(strings.ToLower(e.Facts[state]), "not written down") }

// inMiddle draws words typed or by hand in a box, in the middle of it.
func inMiddle(of ink.Words, x, y, w, h float64, px int) []leaves.Mark {
	const least, most = 32, .4
	if len(of.Strokes) > 0 {
		return []leaves.Mark{leaves.Hand{Strokes: of.Strokes, X: x, Y: y, W: w, H: h, Most: most, Middled: true}}
	}
	return []leaves.Mark{leaves.Text{Words: of.Typed, X: x + w/2, Y: y + h - 12, Px: px, Least: least, Room: w, Looks: leaves.Bold, Anchor: leaves.Middle, Cut: true}}
}

// boards are bottles standing on their boards, so many across and so many boards: each a tap to its page, with its
// name and its state under it; its strength is on it where it is labelled.
func (b *Book) boards(of []record.Entry, across, down int, labelled bool) leaves.Drawing {
	type standing struct {
		name  ink.Words
		label []string
		act   leaves.Act
	}
	var each []standing // read here, as two drawings may be made at once
	for _, e := range of {
		one := standing{name: b.mine.Head(e), act: b.mine.Opens(e)}
		one.name.Strokes = ink.FirstLine(one.name.Strokes)
		if label := b.onLabel(e); labelled && len(label) > 0 {
			one.label = label[:1]
		}
		each = append(each, one)
	}
	return func(r leaves.Room) (out []leaves.Mark) {
		const board, gap, name, said, px, small, air, side, edge = 16, 14, 56, 44, 38, 34, 14, 10, 4
		w, h := r.W/float64(across), r.H/float64(down)
		tall := h - board - gap - name - said - air
		for row := range down {
			y := h*float64(row) + air + tall
			if row*across < len(of) {
				out = append(out, leaves.Box(0, y, r.W, board, woodFill, edge))
			}
		}
		for i, e := range of {
			x, y := w*float64(i%across), h*float64(i/across)
			foot := y + air + tall
			out = append(out, bottleIn(r, e.Facts[state], each[i].label, x+side, y+air, w-2*side, tall)...)
			out = append(out, inMiddle(each[i].name, x+side, foot+board+gap, w-2*side, name, px)...)
			out = append(out, leaves.Text{Words: how(e), X: x + w/2, Y: foot + board + gap + name + small - 4, Px: small, Least: 30, Room: w - edge, Anchor: leaves.Middle}, leaves.Tap{X: x, Y: y, W: w, H: h, Act: each[i].act})
		}
		return out
	}
}

// byState is what the shelf has chosen where the bottles stand by whether they are open.
const byState = "state"

// inOrder are the states in the order of the shelf sorted by them; one that is not said is last.
var inOrder = []string{Open, Closed, Empty, ""}

// shelf is every bottle to look at (FR-096).
func (b *Book) shelf(at leaves.Link) leaves.Leaf {
	const wide, tall, down, tallDown = 6, 4, 2, 3
	all := b.written(MyBottle)
	sorted := b.goes("Sort by state", ShelfView, 0, byState)
	order := "latest first"
	if at.With == byState {
		slices.SortStableFunc(all, func(x, y record.Entry) int {
			return cmp.Compare(slices.Index(inOrder, x.Facts[state]), slices.Index(inOrder, y.Facts[state]))
		})
		sorted, order = b.goes("Sort by day", ShelfView, 0, ""), "open, closed, empty"
	}
	foot := []leaves.Button{b.begins("New bottle", MyBottle)}
	if len(all) > 1 {
		foot = append(foot, sorted)
	}
	out := b.mine.Leaf("My shelf", "", leaves.Button{}, foot...)
	if len(all) == 0 {
		return both(out, leaves.Name{Name: "No bottle on it yet"}, says("Write one down and it stands here to look at. It may stay closed for ever."), leaves.Draw{What: bottleSign, Low: 500, Weight: 1})
	}
	page := func(across, down int) []leaves.Block {
		part := leaves.PartOf(len(all), across*down, at.From)
		down = min(down, (part.To-part.From+across-1)/across) // no board stands empty
		right := order
		if p := paged(part); p != "" {
			right += ", " + p
		}
		return []leaves.Block{bar("Tap a bottle to open its page", right), leaves.Draw{What: b.boards(all[part.From:part.To], across, down, true), Low: 700, Weight: 1},
			leaves.Note{Words: "Closed: its cap is on. Open: its stopper stands beside it. Empty: clear glass. How much is left is not drawn."}}
	}
	out.Listing = leaves.Listing{Rows: len(all), Wide: wide * down, Tall: tall * tallDown}
	out.Wide, out.Tall = []leaves.Column{{Share: 1, Blocks: page(wide, down)}}, page(tall, tallDown)
	return out
}

// bottle is the page of one: drawn, with its state to tap and what the reader wrote of it (FR-096).
func (b *Book) bottle(e record.Entry) leaves.Leaf {
	const nameLow, nameMost, low, penLow, penMost, lineLow, lineMost, stateLow, tallDraw = 190, 230, 520, 200, 400, 80, 112, 90, 560
	sort := b.mine.SortOf(MyBottle)
	label := b.onLabel(e)
	drawing := func(low int) []leaves.Block {
		return []leaves.Block{leaves.Draw{What: func(r leaves.Room) []leaves.Mark { return bottleIn(r, e.Facts[state], label, 0, 0, r.W, r.H) }, Low: low, Weight: 1}}
	}
	states := leaves.Choices{Across: len(glassFill), Low: stateLow, Most: stateLow}
	for _, s := range b.field(MyBottle, state).Names {
		is := e.Facts[state] == s
		to := s
		if is {
			to = "" // a tap on the one that is chosen takes it back
		}
		states.Of = append(states.Of, leaves.Button{Label: s, On: is, Act: b.changes(e, b.mine.Page(e), func(now record.Entry) record.Entry { return now.With(state, to) })})
	}
	name := []leaves.Block{b.mine.Pen(e, itsName, nameLow, nameMost)}
	lines := []leaves.Block{leaves.Lines{Title: "Tap a line to change it", Rows: b.mine.Asked(e, sort.Some(house, alcohol, volumeOf, onDay, paid)...), Low: lineLow, Most: lineMost}}
	stand := []leaves.Block{b.mine.Pen(e, b.field(MyBottle, stood), penLow, penMost)}
	var see []leaves.Block
	if d := b.houseOf(e); d != nil {
		see = []leaves.Block{leaves.See{Ways: []leaves.Button{b.leads("About "+e.Facts[house], refOf(d)), b.goesTo("All of yours on it", d.ID)}}}
	}
	out := b.mine.Of(e, sort.Title, append([]leaves.Button{b.goes("The shelf", ShelfView, 0, "")}, b.mine.Deleting(e)...)...)
	out.Wide = []leaves.Column{{Share: .72, Blocks: append(drawing(low), states)}, {Share: 1, Blocks: flat(name, lines, stand, see)}}
	out.Tall = flat(name, []leaves.Block{leaves.Split{Weight: 1, Parts: []leaves.Column{{Share: .8, Blocks: append(drawing(tallDraw), states)}, {Share: 1, Blocks: flat(lines, see)}}}}, stand)
	return out
}
