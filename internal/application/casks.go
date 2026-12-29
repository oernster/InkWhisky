package application

import (
	"math"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"

	"inkwhisky/internal/domain/barrels"
)

// The views of Casks.
const (
	caskView      = "cask"
	hogsheadView  = "hogshead"
	oaksView      = "oaks"
	chemistryView = "chemistry"
)

func (b *Book) casks(at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.cooperage(), true
	case caskView:
		return b.cask(at.ID)
	case hogsheadView:
		return b.fiveMakeFour(), true
	case oaksView:
		return b.oaks(), true
	case chemistryView:
		return b.inTheOak(at.From), true
	}
	return leaves.Leaf{}, false
}

// woodFill is the hue of a cask.
var woodFill = leaves.Fill{Hue: leaves.Orange}

// Sizes of casks in litres, each as its source has it (FR-050).
const (
	barrelHolds   = 200.0
	hogsheadHolds = 250.0
	buttHolds     = 500.0
	lawHolds      = 700.0
)

// sizes are four casks drawn to one scale: the side goes with the cube root of what a cask holds.
func (b *Book) sizes(r leaves.Room) (out []leaves.Mark) {
	const foot, px, small, shape, edge = 100, 40, 32, .72, 5
	of := []struct {
		name, said string
		holds      float64
		act        told.Ref
	}{{"American barrel", "about 200 L", barrelHolds, "cask/barrel"}, {"Hogshead", "around 250 L", hogsheadHolds, "cask/hogshead"}, {"Sherry butt", "500 L or 600 L", buttHolds, "cask/butt"}, {"The law's limit", "700 L", lawHolds, "law/scotch"}}
	each, base := r.W/float64(len(of)), r.H-foot
	tall := min(r.H-foot-30, each*1.15)
	for i, c := range of {
		h := tall * math.Cbrt(c.holds/lawHolds)
		x := each * (float64(i) + .5)
		fill := woodFill
		if i == len(of)-1 {
			fill = white
		}
		out = append(out, barrel(x, base, h*shape, h, 0, fill, edge)...)
		out = append(out, leaves.Text{Words: c.name, X: x, Y: base + 56, Px: px, Looks: leaves.Bold, Anchor: leaves.Middle, Room: each - 10, Least: 30}, leaves.Text{Words: c.said, X: x, Y: base + 94, Px: small, Anchor: leaves.Middle, Room: each - 10, Least: 30},
			leaves.Tap{X: each * float64(i), W: each, H: r.H, Act: b.pages.Act(c.act)})
	}
	return out
}

// cooperage is what the subject opens on (FR-050).
func (b *Book) cooperage() leaves.Leaf {
	cards := []leaves.Card{
		{Name: "The cooper", Under: []string{"staves, heads and hoops"}, Picture: b.face("subject/cooper"), Act: b.pages.Act("cask/parts")},
		{Name: "Five make four", Under: []string{"from barrel to hogshead"}, Picture: b.face("subject/toasting"), Act: b.pages.Act("page/hogshead")},
		{Name: "Char and toast", Under: []string{"fire inside the cask"}, Picture: b.face("subject/charring"), Act: b.pages.Act("cask/toast")},
		{Name: "Oaks", Under: []string{"four trees"}, Picture: b.face("subject/q-alba"), Act: b.pages.Act("page/oaks")},
	}
	page := func(across int) []leaves.Block {
		return append([]leaves.Block{
			bar("Sizes that have a source", "to one scale"), leaves.Draw{What: b.sizes, Low: 380, Most: 540, Weight: 1}, leaves.Grid{Cards: cards, Across: across, Low: 280, Px: 40},
			leaves.Note{Words: "Other casks have names too: puncheon, quarter cask, port pipe. No source we may use gives their size for whisky. Two pages of our source differ about the butt."},
		}, b.pages.See("Read on", "cask/mizunara", "cask/garry", "cask/share", "cask/thief", "cask/cooperage", "page/oakchem")...)
	}
	return leaves.Leaf{
		Title: subjects[Casks-1], Kind: compendium.Sourced, Credit: "Words: " + wiki + ". " + eachOwn, Wide: []leaves.Column{{Share: 1, Blocks: page(4)}}, Tall: page(2),
		Foot: []leaves.Button{b.leads("Sherry casks", "cask/sherry-seasoned"), b.leads("Used again", "subject/reuse"), b.leads("Finishing", "cask/finish"), b.leads("Solera", "cask/solera")},
	}
}

// partsOf is a cask with the names of its parts.
func partsOf(r leaves.Room) []leaves.Mark {
	const side, shape, edge, margin = 170, .74, 6, 24
	h := min(r.H-2*margin, (r.W-2*side)*1.25)
	w, x, foot := h*shape, r.W/2, r.H-margin
	out := barrel(x, foot, w, h, 0, woodFill, edge)
	out = append(out, leaves.Disc{X: x, Y: foot - h*.5, R: h * .03, Fill: leaves.Fill{Hue: leaves.Black}})
	return append(out, leaves.Named(r, []leaves.Label{
		{Words: "head", To: [2]float64{x - w*.1, foot - h}}, {Words: "stave", To: [2]float64{x - w*.3, foot - h*.58}},
		{Words: "bung hole", Right: true, To: [2]float64{x + h*.02, foot - h*.5}}, {Words: "hoop", Right: true, To: [2]float64{x + w*.36, foot - h*.3}},
	}, margin, r.H-margin, side-16)...)
}

func (b *Book) cask(id string) (leaves.Leaf, bool) {
	return b.thing(cask, id, b.all(cask), func(_ *almanac.Thing, p *compendium.Page) {
		if id == "parts" {
			p.Title = "The cooper"
			p.First = []leaves.Block{leaves.Draw{What: partsOf, Low: 420, Weight: 1, Most: 700}}
			p.Foot = []leaves.Button{b.leads("The staves", "subject/stave")}
			p.Credit = drawn
		}
	})
}

// fiveFour are five barrels, their staves and four hogsheads, the sides true to what each holds (FR-052).
func fiveFour(r leaves.Room) (out []leaves.Mark) {
	const five, four, px, staves, edge, shape, wider, words = 5, 4, 38, 45, 5, .73, .78, 180
	bigger := math.Cbrt(hogsheadHolds / barrelHolds)
	top := r.H * .44
	size := min(top-60, r.W*.155/shape, (r.H*.47-words)/bigger)
	for i := range five {
		out = append(out, barrel(r.W*(.1+.2*float64(i)), top-30, size*shape, size, 0, woodFill, edge)...)
	}
	out = append(out, leaves.Text{Words: "taken apart into staves", X: r.W / 2, Y: top + 34, Px: px, Looks: leaves.Bold, Anchor: leaves.Middle})
	each, tall := r.W*.88/staves, r.H*.09
	for i := range staves {
		out = append(out, leaves.Box(r.W*.06+each*float64(i), top+58, each-4, tall, woodFill, 3))
	}
	for i := range four {
		out = append(out, barrel(r.W*(.125+.25*float64(i)), r.H-24, size*bigger*wider, size*bigger, 0, woodFill, edge)...)
	}
	return append(out, leaves.Text{Words: "with new, larger heads", X: r.W / 2, Y: top + 58 + tall + 50, Px: px, Looks: leaves.Bold, Anchor: leaves.Middle})
}

func (b *Book) fiveMakeFour() leaves.Leaf {
	photo := b.one(cask, "hogshead").Photographs[0]
	facts := leaves.Facts{Rows: [][2]string{{"5 barrels", "5 × 200 = 1,000 L"}, {"4 hogsheads", "4 × 250 = 1,000 L"}}}
	say := leaves.Say{Words: b.tell("cask/hogshead", "subject/hogshead")}
	about := leaves.Note{Words: "Both sizes are about, so the sums are too."}
	draw := leaves.Draw{What: fiveFour, Low: 700, Weight: 1, Most: 1100}
	return leaves.Leaf{
		Title: "Five barrels make four hogsheads", Kind: compendium.Schematic, Credit: "Words: " + wiki + ". " + drawn + " " + b.pages.Credit(nil, photo), Middle: back(Casks),
		Wide: []leaves.Column{{Share: 1.6, Blocks: []leaves.Block{draw}}, {Share: 1, Blocks: append([]leaves.Block{facts, about, say}, b.pages.Shot(photo, 260, 0, 1)...)}},
		Tall: []leaves.Block{draw, facts, about, pair(1.6, []leaves.Block{say}, b.pages.Shot(photo, 260, 420, 0))},
		Foot: []leaves.Button{b.leads("The hogshead", "cask/hogshead"), b.leads("Used again", "subject/reuse")},
	}
}

// oaks are the four trees that casks of whisky are made of (FR-053).
func (b *Book) oaks() leaves.Leaf {
	of := []struct{ name, latin, from, id string }{{"White oak", "Quercus alba", "North America", "q-alba"}, {"Pedunculate oak", "Quercus robur", "Europe and western Asia", "q-robur"}, {"Sessile oak", "Quercus petraea", "Europe to Iran", "q-petraea"}, {"Mizunara", "Quercus crispula", "north-east Asia", "q-crispula"}}
	var cards []leaves.Card
	var shots []string
	for _, o := range of {
		t := b.one(subject, o.id)
		shots = append(shots, t.Photographs[0])
		cards = append(cards, leaves.Card{Name: o.name, Under: []string{o.latin, o.from}, Picture: b.pages.Face(t), Act: b.pages.Act(told.Ref(subject + "/" + o.id))})
	}
	page := func(across int) []leaves.Block {
		return append([]leaves.Block{leaves.Grid{Cards: cards, Across: across, Low: 420, Px: 40}, leaves.Say{Words: b.tell("subject/q-alba", "subject/q-crispula")}}, b.pages.See("", "cask/american-oak", "cask/mizunara", "page/oakchem", "subject/xylem")...)
	}
	return leaves.Leaf{Title: "Four oaks", Kind: compendium.Sourced, Credit: "Words: " + wiki + ". " + b.pages.Credit(nil, shots...), Middle: back(Casks), Wide: []leaves.Column{{Share: 1, Blocks: page(4)}}, Tall: page(2)}
}

// threeOaks are how the three oaks of the study are told apart, in the order of its columns.
var threeOaks = []struct {
	name  string
	shape leaves.Shape
	hue   string
	of    func(barrels.Found) float64
}{
	{"white oak, America", leaves.Round, leaves.Yellow, func(f barrels.Found) float64 { return f.Alba }},
	{"pedunculate oak, France", leaves.Square, leaves.Green, func(f barrels.Found) float64 { return f.Robur }},
	{"Mongolian oak, China", leaves.Up, leaves.Cyan, func(f barrels.Found) float64 { return f.Mongolica }},
}

// apart are the compounds that the study found to differ, each oak as a share of the oak that has the most of it.
func apart(of []barrels.Found) leaves.Drawing {
	const left, end, px, drop, size, foot, small = 480, 24, 36, 12, 15, 56, 32
	return func(r leaves.Room) (out []leaves.Mark) {
		h, wide := (r.H-foot)/float64(len(of)), r.W-left-end
		for _, v := range []float64{0, .25, .5, .75, 1} {
			x := left + wide*v
			out = append(out, leaves.Line(x, 0, x, r.H-foot, 2, leaves.Grey), leaves.Text{Words: leaves.Num(v*100) + "%", X: x, Y: r.H - drop, Px: small, Anchor: leaves.Middle})
		}
		for i, f := range of {
			y := h * (float64(i) + .5)
			most := max(f.Alba, f.Robur, f.Mongolica)
			out = append(out, leaves.Text{Words: f.Name, Y: y + drop, Px: px, Looks: leaves.Bold, Room: left - 30, Least: 30}, leaves.Line(left, y, left+wide, y, 3, ""))
			for _, o := range threeOaks {
				out = append(out, leaves.Dot(left+wide*o.of(f)/most, y, o.shape, o.hue, size)...)
			}
		}
		return out
	}
}

// inTheOak is what a study found in three oaks: each compound against itself alone (FR-075).
func (b *Book) inTheOak(from int) leaves.Leaf {
	const each = 16
	var differ []barrels.Found
	for _, f := range b.Sets.Oaks {
		if f.Apart {
			differ = append(differ, f)
		}
	}
	key := leaves.Key{Across: 1}
	for _, o := range threeOaks {
		key.Rows = append(key.Rows, leaves.Keyed{Fill: leaves.Fill{Hue: o.hue}, Words: o.name})
	}
	part := leaves.PartOf(len(differ), each, from)
	shown := differ[part.From:part.To]
	return beside(leaves.Leaf{
		Listing: leaves.Listing{Rows: len(differ), Wide: each, Tall: each},
		Title:   "What is in the oak", Kind: compendium.Measured, Credit: b.cited("oak2023"), Middle: way("Four oaks", Casks, oaksView, ""),
		Foot: []leaves.Button{way("All its figures", Science, TableView, "oaks"), b.leads("The study", "study/oak2023")},
	}, 1.9, []leaves.Block{leaves.Draw{What: apart(shown), Low: 60*len(shown) + 56, Weight: 1, Most: 86*len(shown) + 56}}, append([]leaves.Block{
		key, says("Each line is one compound. The oak that holds the most of it stands at 100%; the others stand where they are beside it."),
		leaves.Note{Words: "Only compounds that the study found to differ. Two lines cannot be compared with one another. In the wood, not in a whisky: averages over every toast and char of the study."},
	}, b.pages.See("", "subject/lactone", "subject/vanillin", "cask/toast")...))
}
