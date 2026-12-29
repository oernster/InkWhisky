package application

import (
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/told"
)

// The fills of the two sorts of whisky that the five of Scotland are made of.
var (
	maltFill  = leaves.Fill{Hue: leaves.Yellow, Pattern: "dots"}
	grainFill = leaves.Fill{Hue: leaves.Cyan, Pattern: "up"}
)

// single is one of the two that come from one distillery: its sign, its name and its fill.
func single(r leaves.Room, x, w, h float64, name string, under string, fill leaves.Fill, sign leaves.Drawing) []leaves.Mark {
	const px, small, pad = 42, 32, 16
	out := []leaves.Mark{leaves.Box(x, 0, w, h, white, 6)}
	room := leaves.Room{W: w * .32, H: h - 2*pad, Width: r.Width}
	out = append(out, leaves.Shifted(sign(room), x+pad, pad)...)
	left := x + w*.32 + 2*pad
	wide := x + w - pad - left
	y := px + pad/2.0
	for _, line := range r.Broken(name, px, leaves.Bold, wide) {
		out = append(out, leaves.Text{Words: line, X: left, Y: y, Px: px, Looks: leaves.Bold, Room: wide, Least: 30})
		y += px + 4
	}
	for _, line := range r.Broken(under, small, leaves.Plain, wide) {
		out = append(out, leaves.Text{Words: line, X: left, Y: y, Px: small, Room: wide, Least: 30})
		y += small + 6
	}
	return append(out, leaves.Box(left, h-h*.16-pad, wide, h*.16, fill, 4))
}

// twoColumns are two columns with their plates, the sign for grain whisky.
func twoColumns(r leaves.Room) (out []leaves.Mark) {
	const plates, edge = 6, 6
	w := r.W * .36
	for _, x := range []float64{r.W * .08, r.W * .56} {
		out = append(out, leaves.Box(x, r.H*.06, w, r.H*.88, copperFill, edge))
		for i := 1; i < plates; i++ {
			y := r.H * (.06 + .88*float64(i)/plates)
			out = append(out, leaves.Line(x, y, x+w, y, edge-2, ""))
		}
	}
	return out
}

// fiveOf are the five kinds of Scotch: two from one distillery each, three that are blends of those (FR-064).
func (b *Book) fiveOf(r leaves.Room) []leaves.Mark {
	const px, small, gap = 40, 34, 10
	w, high, low := r.W*.45, r.H*.4, r.H*.64
	of := []struct {
		x    float64
		fill leaves.Fill
	}{{0, maltFill}, {r.W - w, grainFill}}
	out := single(r, of[0].x, w, high, "Single malt", "malted barley, pot stills", maltFill, stillSign)
	out = append(out, single(r, of[1].x, w, high, "Single grain", "other whole grains too", grainFill, twoColumns)...)
	out = append(out, leaves.Tap{X: of[0].x, W: w, H: high, Act: b.pages.Act("kind/single-malt")}, leaves.Tap{X: of[1].x, W: w, H: high, Act: b.pages.Act("kind/grain")})
	each := (r.W - 2*2*gap) / 3
	for i, k := range []struct {
		name, under string
		from        []int
		act         told.Ref
	}{{"Blended malt", "two or more malts", []int{0}, "kind/blended-malt"}, {"Blended Scotch", "malts with grains", []int{0, 1}, "kind/blended-scotch"}, {"Blended grain", "two or more grains", []int{1}, "subject/grain-whisky"}} {
		x := float64(i) * (each + 2*gap)
		mid := x + each/2
		for n, f := range k.from {
			start := of[f].x + w*(.3+.2*float64(i))
			end := mid
			if len(k.from) > 1 {
				end += each * (.25*float64(n)*2 - .25)
			}
			out = append(out, compendium.Arrow([][2]float64{{start, high + 3}, {end, low - 5}}, 8)...)
		}
		out = append(out, leaves.Box(x, low, each, r.H-low-4, white, 6))
		part := (each - 4*gap) / float64(len(k.from))
		for n, f := range k.from {
			out = append(out, leaves.Box(x+2*gap+part*float64(n), low+2*gap, part, (r.H-low)*.32, of[f].fill, 4))
		}
		out = append(out, leaves.Text{Words: k.name, X: mid, Y: low + (r.H-low)*.68, Px: px, Looks: leaves.Bold, Anchor: leaves.Middle, Room: each - 2*gap, Least: 30},
			leaves.Text{Words: k.under, X: mid, Y: low + (r.H-low)*.86, Px: small, Anchor: leaves.Middle, Room: each - 2*gap, Least: 30}, leaves.Tap{X: x, Y: low, W: each, H: r.H - low, Act: b.pages.Act(k.act)})
	}
	return out
}

func (b *Book) five() leaves.Leaf {
	facts := leaves.Facts{Rows: [][2]string{{"Least years", "3"}, {"Cask", "oak only"}, {"Largest cask", "700 L"}, {"Distilled at", "less than 94.8%"}, {"Matured", "only in Scotland"}}}
	draw := leaves.Draw{What: b.fiveOf, Low: 640, Weight: 1, Most: 1000}
	key := leaves.Key{Across: 2, Rows: []leaves.Keyed{{Fill: maltFill, Words: "single malt"}, {Fill: grainFill, Words: "single grain"}}}
	return beside(leaves.Leaf{
		Title: "The five of Scotland", Kind: compendium.Sourced, Credit: "The Scotch Whisky Regulations 2009, " + ogl + ". " + drawn, Middle: back(Kinds),
		Foot: []leaves.Button{b.leads("The law's own words", "law/scotch")},
	}, 1.9, []leaves.Block{draw, key}, append([]leaves.Block{leaves.Name{Name: "Scotch Whisky", Under: "the law of 2009"}, facts, leaves.Note{Words: "The single ones come from one distillery each. In force since 23 November 2009. " + read}},
		b.pages.See("", "page/scotland", "page/laws")...))
}

// shares are the least that the law of the United States asks of one grain in a mash, in per cent (FR-061): its section on
// the standards of identity, whose text stands with the other sources.
var shares = []struct {
	name, grain string
	least       float64
	act         told.Ref
}{{"Bourbon", "maize", 51, "kind/bourbon"}, {"Corn whisky", "maize", 80, "kind/corn"}, {"Rye whisky", "rye", 51, "kind/rye"}, {"Rye malt whisky", "malted rye", 51, "kind/rye-malt"}, {"Wheat whisky", "wheat", 51, "kind/wheat"}, {"Malt whisky", "malted barley", 51, "kind/malt"}}

// american is how much of which grain the law of the United States asks for.
func (b *Book) american() leaves.Leaf {
	const whole = 100
	var rows []compendium.Lying
	for _, s := range shares {
		rows = append(rows, compendium.Lying{Name: s.name, Said: figure(int(s.least)) + "% " + s.grain, Value: s.least, Act: b.pages.Act(s.act)})
	}
	return both(leaves.Leaf{Title: "How much of which grain", Kind: compendium.Sourced, Credit: "27 CFR 5.143, United States, public domain.", Middle: back(Kinds), Foot: []leaves.Button{b.leads("The law", "law/us"), way("Grain, by law", Kinds, askView, "from")}},
		append([]leaves.Block{
			bar("The least the law asks for", "of the mash"), compendium.Bars{Left: 330, Right: 260, Top: whole, Fill: maltFill, Low: 96, Most: 140, Weight: 1}.Of(rows),
			says("These are names of the United States. What else is in the mash the law leaves open. A bar that filled its row would be the whole mash."),
			leaves.Note{Words: read + " For corn whisky the law says corn, which is maize."},
		}, b.pages.See("", "subject/mash-bill", "page/grains", "subject/bourbon")...)...)
}
