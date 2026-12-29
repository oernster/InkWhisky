package application

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/told"

	"inkwhisky/internal/domain/trade"
)

// The views of Distilleries.
const (
	distilleryView = "distillery"
	everyView      = "every"
	foundingView   = "founding"
	stillsView     = "stills"
	CompareView    = "compare"
	pickView       = "pick"
	BottlesView    = "bottles"
	registeredView = "registered"
	riseView       = "rise"
	fallView       = "fall"
	closedView     = "closed"
)

// The dials of Distilleries: whether those with the fewest stills stand first, how bottlings are sorted and whether
// a comparison leaves out what is the same.
const (
	fewestDial  = "stills.fewest"
	bottlesDial = "bottles.sort"
	differDial  = "compare.differ"
)

func (b *Book) distilleriesRack(r dials.Rack) {
	r[fewestDial], r[bottlesDial], r[differDial] = upTo(1), upTo(int(trade.ByAge)), upTo(1)
}

func (b *Book) distilleries(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.pictured(at.From), true
	case distilleryView:
		return b.distillery(at.ID)
	case everyView:
		return b.every(at.From), true
	case foundingView:
		return b.byYear(at.From), true
	case stillsView:
		return b.byStills(at.From, d), true
	case CompareView:
		return b.compare(at.ID, d)
	case pickView:
		return b.pick(at.Place)
	case BottlesView:
		return b.bottlings(at.ID, at.From, d)
	case registeredView:
		return b.registered(at.From, d), true
	case riseView:
		return b.rise(), true
	case fallView:
		return b.fall(), true
	case closedView:
		return b.closed(at.From), true
	}
	return leaves.Leaf{}, false
}

// stands is where a distillery is, in few words: its region or its country.
func stands(d trade.Distillery) string { return cmp.Or(d.Region, d.Country) }

// inBrief is its place, its year and its state.
func inBrief(d trade.Distillery) string {
	out := []string{stands(d)}
	if d.Year > 0 {
		out = append(out, figure(d.Year))
	}
	return strings.Join(append(out, said(d.State)), ", ")
}

// showsElse is what a first photograph shows where that is not the distillery itself.
var showsElse = map[string]string{"karuizawa-distillery": "the maker's art museum there"}

// pictured are the distilleries that have a photograph, as cards (FR-035).
func (b *Book) pictured(from int) leaves.Leaf {
	const each = 8
	with := b.Distilleries.Where(func(d trade.Distillery) bool { return len(b.one(distillery, d.ID).Photographs) > 0 })
	part := leaves.PartOf(len(with), each, from)
	cards := func(across int) leaves.Grid {
		grid := leaves.Grid{Across: across, Low: 300}
		for _, d := range with[part.From:part.To] {
			t := b.one(distillery, d.ID)
			grid.Cards = append(grid.Cards, leaves.Card{Name: t.Name, Under: []string{cmp.Or(showsElse[d.ID], inBrief(d))}, Picture: b.pages.Face(t), Act: b.pages.Act(told.Ref(distillery + "/" + d.ID))})
		}
		return grid
	}
	over := []leaves.Block{
		leaves.See{Ways: []leaves.Button{way("Every one", Distilleries, everyView, ""), way("Rise and fall", Distilleries, riseView, ""), way("By stills", Distilleries, stillsView, ""), way("Compare", Distilleries, CompareView, firstThree)}},
		bar(fmt.Sprintf("%d of %d with a picture", len(with), len(b.Distilleries)), "the year is its founding"),
	}
	return leaves.Leaf{
		Title: subjects[Distilleries-1], Kind: compendium.Sourced, Credit: "Words: " + wiki + ". " + eachOwn, Listing: leaves.Listing{Rows: len(with), Wide: each, Tall: each},
		Wide: []leaves.Column{{Share: 1, Blocks: append(slices.Clone(over), cards(4))}}, Tall: append(slices.Clone(over), cards(2)),
		Foot: []leaves.Button{way("By founding", Distilleries, foundingView, ""), {Label: "By place", Act: leaves.To(opened(World))}, way("Bottlings", Distilleries, registeredView, "")},
	}
}

// row is a distillery as a row of a list.
func (b *Book) row(d trade.Distillery, end string) leaves.Item {
	return leaves.Item{Name: b.one(distillery, d.ID).Name, Under: b.one(distillery, d.ID).Under, End: end, Act: b.pages.Act(told.Ref(distillery + "/" + d.ID))}
}

func (b *Book) every(from int) leaves.Leaf {
	l := compendium.List{Title: "Every distillery", Credit: "Words: " + wiki + ".", Middle: back(Distilleries), Foot: []leaves.Button{way("By founding", Distilleries, foundingView, ""), way("By stills", Distilleries, stillsView, "")}}
	for _, d := range b.Distilleries {
		l.Rows = append(l.Rows, b.row(d, founded(d)))
	}
	return l.Leaf(from)
}

func (b *Book) byYear(from int) leaves.Leaf {
	of := b.Distilleries.Founding()
	l := compendium.List{Title: "By founding", Credit: "Words: " + wiki + ".", Wide: 12, Tall: 12, Middle: back(Distilleries), Foot: []leaves.Button{way("By name", Distilleries, everyView, ""), way("By stills", Distilleries, stillsView, "")},
		Over: []leaves.Block{leaves.Note{Words: fmt.Sprintf("The year is the founding each page gives. Of %d of the %d no year is known; they are not in this order.", len(b.Distilleries)-len(of), len(b.Distilleries))}}}
	for _, d := range of {
		l.Rows = append(l.Rows, b.row(d, founded(d)))
	}
	return l.Leaf(from)
}

// potted are distilleries with a small still for each that they have: yellow for wash, green for spirit.
func (b *Book) potted(of trade.List, low, most int, left float64, lines int) leaves.Draw {
	const px, small, end, margin = 38, 32, 190, 16
	top := 0
	for _, d := range b.Distilleries.Stills(false)[:1] {
		top, _ = d.Pots()
	}
	across := (top + lines - 1) / lines
	return leaves.Draw{Low: low * len(of), Most: most * len(of), Weight: 1, What: func(r leaves.Room) (out []leaves.Mark) {
		h, each := r.H/float64(len(of)), (r.W-left-end-margin)/float64(across)
		for i, d := range of {
			y := h * float64(i)
			n, _ := d.Pots()
			out = append(out, leaves.Text{Words: b.one(distillery, d.ID).Name, Y: y + h/2 - 2, Px: px, Looks: leaves.Bold, Room: left - margin, Least: 30}, leaves.Text{Words: stands(d), Y: y + h/2 + small + 2, Px: small, Room: left - margin, Least: 30})
			rows := (n + across - 1) / across
			tall := (h - margin) / float64(lines)
			lift := (h - tall*float64(rows)) / 2
			for k := range n {
				fill := leaves.Fill{Hue: leaves.Green}
				if k < d.Wash {
					fill.Hue = leaves.Yellow
				}
				out = append(out, compendium.Area(scaled(pot(), left+each*float64(k%across), y+lift+tall*float64(k/across), each-2, tall, potSign), fill, 2))
			}
			out = append(out, leaves.Text{Words: fmt.Sprintf("%d + %d", d.Wash, d.Spirit), X: r.W - 34, Y: y + h/2 + 13, Px: 36, Looks: leaves.Bold, Anchor: leaves.End}, chevron(r.W, y+h/2),
				leaves.Line(0, y+h, r.W, y+h, 2, leaves.Grey), leaves.Tap{Y: y, W: r.W, H: h, Act: b.pages.Act(told.Ref(distillery + "/" + d.ID))})
		}
		return out
	}}
}

// byStills are those whose stills are known, sorted by how many they have (FR-035).
func (b *Book) byStills(from int, d leaves.Reckoner) leaves.Leaf {
	const each = 10
	fewest := d.At(fewestDial) == 1
	of := b.Distilleries.Stills(fewest)
	part := leaves.PartOf(len(of), each, from)
	key := leaves.Key{Across: 2, Rows: []leaves.Keyed{{Fill: leaves.Fill{Hue: leaves.Yellow}, Words: "a wash still (first number)"}, {Fill: leaves.Fill{Hue: leaves.Green}, Words: "a spirit still (second number)"}}}
	note := leaves.Note{Words: fmt.Sprintf("%d of the %d distilleries say how many of each they have. The rest are not in this order.", len(of), len(b.Distilleries))}
	other := leaves.Button{Label: "Fewest first", Act: leaves.To(leaves.At(Distilleries, stillsView, ""), leaves.Preset{Dial: fewestDial, To: 1})}
	if fewest {
		other = leaves.Button{Label: "Most first", Act: leaves.To(leaves.At(Distilleries, stillsView, ""), leaves.Preset{Dial: fewestDial})}
	}
	showing := of[part.From:part.To]
	return leaves.Leaf{
		Title: "Sorted by stills", Kind: compendium.Sourced, Credit: "Words: " + wiki + ".", Middle: back(Distilleries), Listing: leaves.Listing{Rows: len(of), Wide: each, Tall: each},
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{b.potted(showing, 90, 104, 430, 1), key, note}}}, Tall: []leaves.Block{b.potted(showing, 108, 142, 370, 2), key, note},
		Foot: []leaves.Button{way("Sort by founding", Distilleries, foundingView, ""), other},
	}
}

// dated is a day written out.
func dated(day string) string {
	t, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return day
	}
	return t.Format("2 January 2006")
}

// factsOf is what is known of a distillery; what no source gives is left out but for its state (FR-032).
func factsOf(d *trade.Distillery) [][2]string {
	region := d.Region
	if region == "Islands" {
		region += ", a customary name"
	}
	year := d.Founded
	if d.ListSays != "" {
		year += "; a list says " + d.ListSays
	}
	rows := [][2]string{{"Country", d.Country}, {"Region", region}, {"Place", d.Place}, {"Founded", cmp.Or(year, notKnown)}, {"Founder", d.Founder}, {"State", said(d.State)}}
	if d.State != trade.NotKnown {
		rows[len(rows)-1][1] += ", read " + dated(d.AsOf)
	}
	rows = append(rows, [2]string{"Owner", d.Owner}, [2]string{"Stills", d.Stills}, [2]string{"Water", d.Water})
	return slices.DeleteFunc(rows, func(r [2]string) bool { return r[1] == "" })
}

// distillery is the page of one: what is told of it and what is known, with its bottlings and its neighbours
// (FR-032).
func (b *Book) distillery(id string) (leaves.Leaf, bool) {
	d := b.Distilleries.One(id)
	if d == nil {
		return leaves.Leaf{}, false
	}
	t := b.one(distillery, id)
	known := []leaves.Block{}
	if d.State == trade.Closed {
		if gone := b.gone(id); gone != nil && gone.Shut > d.Year && d.Year > 0 {
			known = append(known, leaves.Draw{What: lifetime(d.Year, gone.Shut, d.Shown, b.today().Year), Low: lifeLow, Most: 230})
		}
	}
	known = append(known, leaves.Facts{Rows: factsOf(d)})
	ways := []told.Ref{told.Ref(country + "/" + slug(d.Country))}
	if d.Region != "" {
		ways[0] = told.Ref(region + "/" + slug(d.Region))
	}
	if _, counted := d.Pots(); counted {
		ways = append(ways, "page/most")
	}
	var first, foot []leaves.Button
	if len(b.Bottles.Of(id)) > 0 {
		first = append(first, way("Its bottlings", Distilleries, BottlesView, id))
	}
	if near := b.Distilleries.Near(*d); len(near) > 0 {
		foot = append(foot, way("Compare", Distilleries, CompareView, compared(append(trade.List{*d}, near[:min(mostCompared-1, len(near))]...))))
	}
	foot = append(foot, b.goesTo("Yours", id))
	credit := "Words: " + wiki + "."
	if len(t.Photographs) > 0 {
		credit += " " + b.pages.Credit(nil, t.Photographs[0])
	}
	return b.own(distillery, t, b.all(distillery), b.laid(t, leaves.Leaf{Title: t.Name, Kind: compendium.Sourced, Credit: credit, Foot: foot}, known, first, ways...)), true
}

// gone is the line of the lists on a distillery that closed; nil where they have none.
func (b *Book) gone(id string) *trade.Entry {
	i := slices.IndexFunc(b.Roll, func(e trade.Entry) bool { return e.Gone && e.Distillery == id })
	if i < 0 {
		return nil
	}
	return &b.Roll[i]
}

// lifeLow is the least height that has the words of a lifetime over and under its bar.
const lifeLow = 200

// lifetime is a line of years from a founding to the closing and on to today, with the year since when it can be
// visited; 0 for none (FR-034).
func lifetime(from, shut, shown, today int) leaves.Drawing {
	return func(r leaves.Room) []leaves.Mark {
		const px, edge, deep, margin, drop, tick = 34, 4, 68, 16, 12, 16
		first := from - 5
		at := func(year int) float64 { return margin + float64(year-first)/float64(today-first)*(r.W-2*margin) }
		base := r.H / 2
		a, m, z := at(from), at(shut), at(today)
		out := []leaves.Mark{
			leaves.Box(a, base-deep/2, m-a, deep, leaves.Fill{Hue: leaves.Green}, edge), leaves.Box(m, base-deep/2, z-m, deep, leaves.Fill{Hue: leaves.White}, edge),
			leaves.Line(a, base-deep/2, a, base-deep/2-tick, edge, ""), leaves.Line(m, base+deep/2, m, base+deep/2+tick, edge, ""),
			leaves.Text{Words: figure(from) + " founded", X: a, Y: base - deep/2 - tick - drop, Px: px}, leaves.Text{Words: "closed " + figure(shut), X: m + 10, Y: base + deep/2 + tick + px, Px: px, Anchor: leaves.End},
		}
		if shown > 0 {
			x, since := at(shown), "public since "+figure(shown)
			out = append(out, leaves.Line(x, base-deep/2, x, base-deep/2-tick, edge, ""), leaves.Text{Words: since, X: min(x-10, z-r.Width(since, px, leaves.Plain)), Y: base - deep/2 - tick - drop, Px: px})
		}
		for _, w := range []struct {
			words    string
			from, to float64
		}{{"working", a, m}, {"closed", m, z}} {
			if r.Width(w.words, px, leaves.Bold)+margin < w.to-w.from {
				out = append(out, leaves.Text{Words: w.words, X: (w.from + w.to) / 2, Y: base + drop, Px: px, Looks: leaves.Bold, Anchor: leaves.Middle})
			}
		}
		return out
	}
}
