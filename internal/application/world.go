package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/told"

	"inkwhisky/internal/domain/trade"
)

// The views of World.
const (
	countryView  = "country"
	scotlandView = "scotland"
	regionView   = "region"
)

// The dials of World: whether the countries stand by name, how close the map of Scotland is and what it marks; how
// the distilleries of a region or a country are sorted.
const (
	namedDial  = "world.named"
	closerDial = "scotland.closer"
	marksDial  = "scotland.marks"
	regionDial = "region.sort"
)

// closest is how many times the map of Scotland is doubled in size at the most.
const closest = 2

// codes are the countries as the outlines know them.
var codes = map[string]string{
	"Scotland": "GB", "England": "GB", "Wales": "GB", "Northern Ireland": "GB", "Ireland": "IE", "United States": "US", "Japan": "JP", "Australia": "AU", "India": "IN", "Finland": "FI", "Canada": "CA", "France": "FR",
	"Germany": "DE", "Sweden": "SE", "Taiwan": "TW", "Israel": "IL", "Spain": "ES", "China": "CN", "New Zealand": "NZ", "Denmark": "DK", "Czech Republic": "CZ", "Belgium": "BE", "Netherlands": "NL",
}

// slug is a name as an ID has it.
func slug(name string) string { return strings.ReplaceAll(strings.ToLower(name), " ", "-") }

func (b *Book) worldRack(r dials.Rack) {
	r[namedDial], r[closerDial], r[marksDial], r[regionDial] = upTo(1), upTo(closest), upTo(1), upTo(int(byName))
}

func (b *Book) world(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.everywhere(at.From, d), true
	case countryView:
		return b.country(at.ID, at.From, d)
	case scotlandView:
		return b.scotland(d), true
	case regionView:
		return b.region(at.ID, at.From, d)
	}
	return leaves.Leaf{}, false
}

// said is a state in words.
func said(s trade.State) string {
	if s == trade.NotKnown {
		return "state not known"
	}
	return string(s)
}

// states are how many of some distilleries are in each state, those there are.
func states(of trade.List) string {
	var out []string
	for _, s := range trade.States {
		if n := of.Are(s); n > 0 {
			out = append(out, count(n, string(s)))
		}
	}
	return strings.Join(out, ", ")
}

// notAll is what a list of distilleries covers (FR-024).
const notAll = "These are the distilleries with a page of their own in Wikipedia: not all that there are."

// everywhere is the map with every distillery that has a place on it, with the countries (FR-024).
func (b *Book) everywhere(from int, d leaves.Reckoner) leaves.Leaf {
	const each = 10
	of := b.Distilleries.Countries()
	named := d.At(namedDial) == 1
	sorts := leaves.Button{Label: "By name", Act: leaves.To(opened(World), leaves.Preset{Dial: namedDial, To: 1})}
	if named {
		slices.SortFunc(of, func(a, b trade.Counted) int { return strings.Compare(a.Name, b.Name) })
		sorts = leaves.Button{Label: "By number", Act: leaves.To(opened(World), leaves.Preset{Dial: namedDial})}
	}
	rows := func(part leaves.Part, across int) leaves.Items {
		out := leaves.Items{Low: 90, Most: 104, Across: across}
		for _, c := range of[part.From:part.To] {
			out.Rows = append(out.Rows, leaves.Item{Name: c.Name, Under: states(b.Distilleries.In(c.Name)), End: figure(c.N), Act: b.pages.Act(told.Ref(country + "/" + slug(c.Name)))})
		}
		return out
	}
	part := leaves.PartOf(len(of), each, from)
	key := leaves.Key{Across: 2, Rows: []leaves.Keyed{{Fill: leaves.Fill{Hue: leaves.Yellow}, Words: "a country in this book"}, {Fill: leaves.Fill{Hue: leaves.Red}, Words: "a distillery: " + figure(len(b.Distilleries.Placed())) + " have a place"}}}
	heading := bar("Distilleries", count(len(of), "countries"))
	word := leaves.Say{Words: b.one(subject, "whisky").Says()}
	return leaves.Leaf{
		Title: subjects[World-1], Kind: compendium.Sourced, Credit: "Words: " + wiki + ". " + outlines, Listing: leaves.Listing{Rows: len(of), Wide: each, Tall: each},
		Wide: []leaves.Column{
			{Share: 1.6, Blocks: []leaves.Block{leaves.Draw{What: b.worldMap, Low: 480, Most: 600}, key, word, leaves.Note{Words: notAll}}},
			{Share: 1, Blocks: []leaves.Block{heading, rows(part, 1)}},
		},
		Tall: []leaves.Block{leaves.Draw{What: b.worldMap, Low: 420, Most: 560}, key, heading, rows(part, 2), word, leaves.Note{Words: notAll}},
		Foot: []leaves.Button{sorts, way("Scotland", World, scotlandView, "")},
	}
}

// inLaw are the regions of Scotland in the order of the page with what the law calls each.
var inLaw = [][2]string{{"Speyside", "region in law"}, {"Highland", "region in law"}, {"Lowland", "region in law"}, {"Islay", "locality in law"}, {"Campbeltown", "locality in law"}, {"Islands", "in law a part of Highland"}}

// regionRows are the regions with their marks on the map and how many of the distilleries here each has.
func (b *Book) regionRows(of [][2]string) leaves.Draw {
	const each, most, size, left, px, small, end = 90, 104, 18, 66, 38, 32, 50
	return leaves.Draw{Low: each * len(of), Most: most * len(of), What: func(r leaves.Room) (out []leaves.Mark) {
		h := r.H / float64(len(of))
		for i, row := range of {
			y := h * float64(i)
			as := marked[row[0]]
			out = append(out, leaves.Dot(size+8, y+h/2, as.shape, as.hue, size)...)
			out = append(out, leaves.Text{Words: row[0], X: left, Y: y + h/2 - 4, Px: px, Looks: leaves.Bold}, leaves.Text{Words: row[1], X: left, Y: y + h/2 + small, Px: small, Room: r.W - left - 2*end, Least: 30},
				leaves.Text{Words: figure(len(b.Distilleries.Of(row[0]))), X: r.W - end, Y: y + h/2 + 13, Px: px, Looks: leaves.Bold, Anchor: leaves.End}, chevron(r.W, y+h/2),
				leaves.Line(0, y+h, r.W, y+h, 2, leaves.Grey), leaves.Tap{Y: y, W: r.W, H: h, Act: b.pages.Act(told.Ref(region + "/" + slug(row[0])))})
		}
		return out
	}}
}

// scotland is the map of its regions with the line the law draws between Highland and Lowland (FR-025, FR-026).
func (b *Book) scotland(d leaves.Reckoner) leaves.Leaf {
	closer, byState := d.At(closerDial), d.At(marksDial) == 1
	view := scotlandOf.Whole()
	view.Zoom = closer
	if closer > 0 { // where most of them stand
		speyside, _ := b.Distilleries.One("aberlour-distillery").At()
		view.Middle = speyside
	}
	of := b.Distilleries.In(trade.Scotland)
	draw := b.regioned(scotlandOf, view, of, true, byState, 12)
	points := leaves.Items{Low: 46, Most: 56, First: 50}
	for i, p := range b.Line {
		points.Rows = append(points.Rows, leaves.Item{Before: figure(i + 1), Name: p.Name})
	}
	line := bar("The line in law", "Highland north, Lowland south")
	sketch := leaves.Note{Words: "The law follows shores, roads and rivers between its named points. The straight joins here are a sketch."}
	marks := chosen("By state", marksDial, 1)
	var key []leaves.Block
	if byState {
		marks = chosen("By region", marksDial, 0)
		key = []leaves.Block{stateKey(of.Where(func(d trade.Distillery) bool { _, has := d.At(); return has && d.Region != "" }), 2)}
	}
	var foot []leaves.Button
	if closer < closest {
		foot = append(foot, leaves.Button{Label: "Closer", Act: leaves.Turn(1, closerDial)})
	}
	if closer > 0 {
		foot = append(foot, leaves.Button{Label: "Wider", Act: leaves.Turn(-1, closerDial)})
	}
	closeUp := func(low int) leaves.Block {
		return pair(1.1, []leaves.Block{leaves.Draw{What: b.theLine, Low: low, Most: low + 60}}, []leaves.Block{points})
	}
	return leaves.Leaf{
		Title: trade.Scotland, Called: "Map of Scotland", Kind: compendium.Schematic, Credit: "Law: The Scotch Whisky Regulations 2009, " + ogl + ". Places: " + wiki + ". " + outlines, Middle: back(World),
		Wide: []leaves.Column{{Share: 1, Blocks: append([]leaves.Block{leaves.Draw{What: draw, Low: 700, Weight: 1}}, key...)}, {Share: 1.13, Blocks: []leaves.Block{b.regionRows(inLaw), line, closeUp(300), sketch}}},
		Tall: append(append([]leaves.Block{leaves.Draw{What: draw, Low: 640, Weight: 1, Most: 940}}, key...), pair(1, []leaves.Block{b.regionRows(inLaw[:3])}, []leaves.Block{b.regionRows(inLaw[3:])}), line, closeUp(310), sketch),
		Foot: append(foot, marks, way("The law", Kinds, lawView, "scotch")),
	}
}

// An ordering is a way to sort the distilleries of a region or a country.
type ordering int

const (
	byNorth ordering = iota
	byFounding
	byName
)

var orderings = []string{"from north to south", "by founding", "by name"}

// ordered are some distilleries in an order; those whose founding is not known stand last.
func ordered(of trade.List, by ordering) trade.List {
	out := slices.Clone(of)
	switch by {
	case byNorth:
		slices.SortStableFunc(out, func(a, b trade.Distillery) int {
			p, _ := a.At()
			q, _ := b.At()
			return int((q.Lat - p.Lat) * 1e6)
		})
	case byFounding:
		out = append(of.Founding(), of.Where(func(d trade.Distillery) bool { return d.Year == 0 })...)
	}
	return out
}

// founded is the year at the end of a distillery's row, with that it is closed.
func founded(d trade.Distillery) string {
	var out []string
	if d.Year > 0 {
		out = append(out, figure(d.Year))
	}
	if d.State == trade.Closed {
		out = append(out, "closed")
	}
	return strings.Join(out, ", ")
}

// numberedRows are some distilleries by the number they have on a map; one that is on none has no number.
func (b *Book) numberedRows(some trade.List, first int) leaves.Items {
	out := leaves.Items{First: 64, Low: 90, Most: 96, Lines: 1}
	for i, d := range some {
		row := leaves.Item{Name: b.one(distillery, d.ID).Name, Act: b.pages.Act(told.Ref(distillery + "/" + d.ID))}
		if _, placed := d.At(); placed {
			row.Before = figure(first + i)
		}
		if d.State != trade.Working {
			row.Under = said(d.State)
		}
		if d.Year > 0 {
			row.End = figure(d.Year)
		}
		out.Rows = append(out.Rows, row)
	}
	return out
}

// gathered is the page of a region or a country: a map with its distilleries by number beside their list, what is
// told of it and its photographs (FR-028, FR-029).
func (b *Book) gathered(sort string, t *almanac.Thing, of trade.List, from int, d leaves.Reckoner, foot ...leaves.Button) leaves.Leaf {
	const each = 12
	by := ordering(d.At(regionDial))
	list := append(ordered(of.Placed(), by), of.Where(func(d trade.Distillery) bool { _, has := d.At(); return !has })...)
	part := leaves.PartOf(len(list), each, from)
	showing := list[part.From:part.To]
	half := (len(showing) + 1) / 2
	var ids []string
	for _, d := range showing {
		if p := b.one(distillery, d.ID).Photographs; len(p) > 0 && len(ids) < 2 {
			ids = append(ids, p[0])
		}
	}
	wide, tall := 290, 220
	if part.Pages > 1 {
		wide, tall = 150, 135
	}
	shots := func(low int) []leaves.Block {
		if len(ids) == 0 {
			return nil
		}
		faces := leaves.Split{}
		for _, id := range ids {
			faces.Parts = append(faces.Parts, leaves.Column{Share: 1, Blocks: b.pages.Shot(id, low, 330, 0)})
		}
		return []leaves.Block{faces}
	}
	var maps []leaves.Block
	if placed := showing.Placed(); len(placed) > 0 {
		maps = []leaves.Block{leaves.Draw{What: b.numbered(placed), Low: 340, Weight: 1, Most: 760}, stateKey(showing, 1)}
	}
	words := []leaves.Block{}
	if says := t.Says(); len(says) > 0 {
		words = append(words, leaves.Say{Words: says, Most: 2})
	}
	note := []leaves.Block{leaves.Note{Words: "Sorted " + orderings[by] + ". The year is the founding its page gives."}}
	next := (by + 1) % ordering(len(orderings))
	var ways []told.Ref
	for _, r := range t.See {
		if r != told.Ref("page/"+t.ID) {
			ways = append(ways, r)
		}
	}
	see := b.pages.See("", ways...)
	here := homes[sort]
	out := leaves.Leaf{
		Title: t.Name, Kind: compendium.Sourced, Credit: b.pages.Credit(t.Words, ids...) + " " + outlines, Listing: leaves.Listing{Rows: len(list), Wide: each, Tall: each},
		Foot: append([]leaves.Button{{Label: "Sort " + orderings[next], Act: leaves.To(leaves.At(here.Subject, here.View, t.ID), leaves.Preset{Dial: regionDial, To: int(next)})}}, foot...),
	}
	halves := []leaves.Block{pair(1, []leaves.Block{b.numberedRows(showing[:half], 1)}, []leaves.Block{b.numberedRows(showing[half:], 1+half)})}
	if half == len(showing) { // one alone
		halves = []leaves.Block{b.numberedRows(showing, 1)}
	}
	if len(maps) == 0 {
		out.Tall = flat(shots(tall), halves, words, note, see)
		out.Wide = []leaves.Column{{Share: 1, Blocks: out.Tall}}
	} else {
		besides := leaves.Split{Weight: 1, Parts: []leaves.Column{{Share: 1, Blocks: maps}, {Share: 1, Blocks: []leaves.Block{b.numberedRows(showing, 1)}}}}
		out.Tall = flat(shots(tall), []leaves.Block{besides}, words, note, see)
		out.Wide = []leaves.Column{{Share: 1, Blocks: flat(maps, note, see)}, {Share: 1.3, Blocks: flat(shots(wide), halves, words)}}
	}
	if len(showing) > 1 && part.Pages == 1 {
		out.Foot = append(out.Foot, way("Compare", Distilleries, CompareView, compared(showing[:min(3, len(showing))])))
	}
	if part.Pages > 1 { // the arrows turn the pages of the list
		out = b.own(sort, t, nil, out)
	} else {
		out.Listing = leaves.Listing{}
		out = b.own(sort, t, b.all(sort), out)
	}
	return out
}

func (b *Book) region(id string, from int, d leaves.Reckoner) (leaves.Leaf, bool) {
	t := b.one(region, id)
	if t == nil {
		return leaves.Leaf{}, false
	}
	return b.gathered(region, t, b.Distilleries.Of(t.Name), from, d), true
}

func (b *Book) country(id string, from int, d leaves.Reckoner) (leaves.Leaf, bool) {
	t := b.one(country, id)
	if t == nil {
		return leaves.Leaf{}, false
	}
	return b.gathered(country, t, b.Distilleries.In(t.Name), from, d), true
}
