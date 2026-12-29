package application

import (
	"math"
	"slices"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"

	"inkwhisky/internal/domain/barrels"
)

// The views of Time in wood, which opens on the angels' share.
const (
	yearsView = "years"
	leftView  = "left"
	wallsView = "walls"
)

const (
	crampton = "C. A. Crampton and L. M. Tolman, Journal of the American Chemical Society, 1908; public domain."
	rum      = "Beverages 2019, 5(4), 60, table 1, CC BY 4.0"
	cuban    = "Measured with Cuban rum at 40% in barrels of 205 litres, not with whisky."
)

func (b *Book) time(at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.angels(), true
	case yearsView:
		if at.ID == "" {
			return b.eightYears(), true
		}
		return b.yearsOf(at.ID)
	case leftView:
		return b.left(), true
	case wallsView:
		return b.walls(), true
	}
	return leaves.Leaf{}, false
}

// lost are the steps of what a barrel loses in a year, each under its limit (FR-055).
var lost = []struct {
	under float64
	fill  leaves.Fill
	words string
}{{2, white, "under 2%"}, {5, leaves.Fill{Hue: leaves.Yellow}, "2 to 5%"}, {10, leaves.Fill{Hue: leaves.Orange}, "5 to 10%"}, {math.Inf(1), leaves.Fill{Hue: leaves.Red}, "10% and more"}}

func lossFill(v float64) leaves.Fill {
	i := 0
	for v >= lost[i].under {
		i++
	}
	return lost[i].fill
}

// shares are the whole table of the angels' share: warmth along the long side of the page, damp along the short one.
func (b *Book) table(wide bool) leaves.Drawing {
	const left, top, px, small, drop, edge = 150, 92, 34, 32, 12, 2
	warm, damp := []int{}, b.Sets.Humid
	for _, r := range b.Sets.Angels {
		warm = append(warm, r.Warm)
	}
	cols, rows, along, down := damp, warm, "damp of the air, %", "°C"
	if wide {
		cols, rows, along, down = warm, damp, "warmth of the store, °C", "damp, %"
	}
	return func(r leaves.Room) (out []leaves.Mark) {
		w, h := (r.W-left)/float64(len(cols)), (r.H-top)/float64(len(rows))
		out = append(out, leaves.Text{Words: along, X: left + (r.W-left)/2, Y: px, Px: px + 2, Looks: leaves.Bold, Anchor: leaves.Middle}, leaves.Text{Words: down, Y: px, Px: px, Looks: leaves.Bold})
		for i, c := range cols {
			out = append(out, leaves.Text{Words: figure(c), X: left + w*(float64(i)+.5), Y: top - drop - 2, Px: px, Looks: leaves.Bold, Anchor: leaves.Middle})
		}
		for k, row := range rows {
			y := top + h*float64(k)
			out = append(out, leaves.Text{Words: figure(row), X: left - 24, Y: y + h/2 + drop, Px: px, Looks: leaves.Bold, Anchor: leaves.End})
			for i := range cols {
				v := 0.0
				if wide {
					v = b.Sets.Angels[i].Lost[k]
				} else {
					v = b.Sets.Angels[k].Lost[i]
				}
				x := left + w*float64(i)
				out = append(out, leaves.Box(x, y, w, h, lossFill(v), edge), leaves.Text{Words: leaves.Exact(v), X: x + w/2, Y: y + h/2 + drop, Px: small, Anchor: leaves.Middle, Room: w - 6, Least: 30})
			}
		}
		return out
	}
}

// angels is what the subject opens on: the share of the angels as a study has it (FR-055).
func (b *Book) angels() leaves.Leaf {
	page := func(wide bool, across, low, most int) []leaves.Block {
		key := leaves.Key{Across: across}
		for _, s := range lost {
			key.Rows = append(key.Rows, leaves.Keyed{Fill: s.fill, Words: s.words + " a year"})
		}
		return []leaves.Block{leaves.Draw{What: b.table(wide), Low: low, Weight: 1, Most: most}, key, leaves.Say{Words: b.tell("subject/angels")}, leaves.Note{Words: cuban + " Every figure is the table's own; none is worked out. They run so evenly that they look smoothed."}}
	}
	return leaves.Leaf{
		Title: "The angels' share", Kind: compendium.Measured, Credit: "Words: " + wiki + ". Table: " + rum + ".", Wide: []leaves.Column{{Share: 1, Blocks: page(true, 4, 700, 960)}}, Tall: page(false, 2, 900, 1300),
		Foot: []leaves.Button{way("Eight years", Time, yearsView, ""), way("What is left", Time, leftView, ""), way("Black walls", Time, wallsView, ""), way("Try it", Laboratory, lossView, "")},
	}
}

// quantity is one of those measured in the thirty-one barrels, with its scale.
type quantity struct {
	key, name string
	least     float64
}

// quantities are in the order of the page (FR-056).
var quantities = []quantity{{"Proof", "Strength, US proof", 100}, {"Colour", "Colour, by number", 0}, {"Solids", "Solids", 0}, {"Acids", "Acids", 0}, {"Esters", "Esters", 0}, {"Aldehydes", "Aldehydes", 0}, {"Furfural", "Furfural", 0}, {"Fusel", "Fusel oils", 0}}

// series are the two kinds of whiskey of the study.
func (b *Book) series() []struct {
	name  string
	of    barrels.Years
	hue   string
	shape leaves.Shape
} {
	return []struct {
		name  string
		of    barrels.Years
		hue   string
		shape leaves.Shape
	}{{"bourbon, square", b.Sets.Bourbon, leaves.Yellow, leaves.Square}, {"rye, round", b.Sets.Rye, leaves.Red, leaves.Round}}
}

// chartOf is one quantity over the years in the barrel; figures says whether each point has its own.
func (b *Book) chartOf(q quantity, figures bool) leaves.Drawing {
	most := 0.0
	last := 0
	for _, s := range b.series() {
		for _, y := range s.of {
			most, last = max(most, y.Of[q.key]), max(last, y.Year)
		}
	}
	top, parts := leaves.Nice(most - q.least)
	axes := leaves.Axes{X: [2]float64{0, float64(last)}, Y: [2]float64{q.least, q.least + top}, YName: q.name}
	for _, t := range leaves.Ticks(top, parts) {
		axes.YTicks = append(axes.YTicks, q.least+t)
	}
	for y := 0; y <= last; y += 2 {
		axes.XTicks = append(axes.XTicks, float64(y))
	}
	if figures {
		axes.XName = "years in the barrel"
	}
	const px, edge, size = 30, 5, 11
	return leaves.Charted(axes, func(c leaves.Chart, _ leaves.Room) (out []leaves.Mark) {
		for i, s := range b.series() {
			var line [][2]float64
			for _, y := range s.of {
				if v, has := y.Of[q.key]; has {
					line = append(line, c.At(float64(y.Year), v))
				}
			}
			out = append(out, leaves.Poly{At: line, Edge: edge})
			for _, p := range line {
				out = append(out, leaves.Dot(p[0], p[1], s.shape, s.hue, size)...)
			}
			if !figures {
				continue
			}
			for k, y := range s.of {
				if v, has := y.Of[q.key]; has {
					lift := -22.0
					if i == 0 {
						lift = 42
					}
					p := line[min(k, len(line)-1)]
					out = append(out, leaves.Text{Words: leaves.Exact(v), X: p[0], Y: p[1] + lift, Px: px, Anchor: leaves.Middle, Halo: true})
				}
			}
		}
		return out
	})
}

func (b *Book) yearsKey() leaves.Key {
	key := leaves.Key{Across: 2}
	for _, s := range b.series() {
		key.Rows = append(key.Rows, leaves.Keyed{Fill: leaves.Fill{Hue: s.hue}, Words: s.name})
	}
	return key
}

const (
	barrelsSaid = "Thirty-one barrels of thirty-one distilleries, sampled each year from 1898. Along the foot: years in the barrel."
	barrelsNote = "Averages of each kind. All but the strength and the colour: grams in 100 litres, brought to 100 US proof. Colour: Lovibond's number. Rye lay mostly in heated stores, so this does not show what the grain does."
)

// eightYears is every quantity in small charts, each a way to itself (FR-056).
func (b *Book) eightYears() leaves.Leaf {
	page := func(across int) []leaves.Block {
		grid := leaves.Grid{Across: across, Low: 260}
		for _, q := range quantities {
			grid.Cards = append(grid.Cards, leaves.Card{Name: q.name, Draw: b.chartOf(quantity{q.key, "", q.least}, false), Act: leaves.To(leaves.At(Time, yearsView, q.key))})
		}
		return []leaves.Block{grid, b.yearsKey(), says(barrelsSaid), leaves.Note{Words: barrelsNote}}
	}
	return leaves.Leaf{
		Title: "Eight years in 31 barrels", Kind: compendium.Measured, Credit: crampton, Middle: back(Time), Wide: []leaves.Column{{Share: 1, Blocks: page(4)}}, Tall: page(2),
		Foot: []leaves.Button{way("The figures", Science, TableView, "years-average"), b.leads("The study", "study/crampton1908"), way("What is left", Time, leftView, "")},
	}
}

// yearsOf is one quantity large, each point with its figure.
func (b *Book) yearsOf(id string) (leaves.Leaf, bool) {
	i := slices.IndexFunc(quantities, func(q quantity) bool { return q.key == id })
	if i < 0 {
		return leaves.Leaf{}, false
	}
	q := quantities[i]
	out := both(leaves.Leaf{
		Title: q.name, Kind: compendium.Measured, Credit: crampton, Middle: way("Eight years", Time, yearsView, ""), Arrows: true,
		Foot: []leaves.Button{way("Bourbon, all figures", Science, TableView, "years-bourbon"), way("Rye, all figures", Science, TableView, "years-rye")},
	}, append([]leaves.Block{leaves.Draw{What: b.chartOf(q, true), Low: 640, Weight: 1, Most: 1200}, b.yearsKey(), says(barrelsSaid), leaves.Note{Words: barrelsNote}}, b.pages.See("", "subject/maturation", "subject/charring", "study/crampton1908")...)...)
	if i > 0 {
		out.Before = leaves.To(leaves.At(Time, yearsView, quantities[i-1].key))
	}
	if i < len(quantities)-1 {
		out.After = leaves.To(leaves.At(Time, yearsView, quantities[i+1].key))
	}
	return out, true
}

const whole = 100

// leftIn are the barrels of each year with what was left in them, for one kind (FR-057).
func (b *Book) leftIn(across int, name string, fill leaves.Fill, of func(barrels.Loss) int) leaves.Drawing {
	const px, head, foot, shape, edge = 36, 54, 62, .74, 4
	return func(r leaves.Room) []leaves.Mark {
		n := len(b.Sets.Lost)
		rows := (n + across - 1) / across
		w, h := r.W/float64(across), (r.H-head)/float64(rows)
		out := []leaves.Mark{leaves.Text{Words: name, X: r.W / 2, Y: 40, Px: 44, Looks: leaves.Bold, Anchor: leaves.Middle}}
		for i, l := range b.Sets.Lost {
			x, y := w*(float64(i%across)+.5), head+h*float64(i/across+1)-foot
			high := min(h-foot-26, w*.9/shape)
			out = append(out, barrel(x, y, high*shape, high, 1-float64(of(l))/whole, fill, edge)...)
			out = append(out, leaves.Text{Words: "year " + figure(l.Year) + ": " + figure(whole-of(l)) + "%", X: x, Y: y + 50, Px: px, Looks: leaves.Bold, Anchor: leaves.Middle, Room: w - 6, Least: 30})
		}
		return out
	}
}

func (b *Book) left() leaves.Leaf {
	bourbon := func(l barrels.Loss) int { return l.Bourbon }
	rye := func(l barrels.Loss) int { return l.Rye }
	rest := []leaves.Block{says("What was left of the first filling after each year."), leaves.Note{Words: "Read by us off the printed chart, to about one part in a hundred. Drawn as if the sides were straight. Most of the rye lay in heated stores: no difference between grains is shown."}}
	n := len(b.Sets.Lost)
	return leaves.Leaf{
		Title: "What is left", Kind: compendium.Measured, Credit: crampton, Middle: back(Time),
		Wide: []leaves.Column{{Share: 1, Blocks: append([]leaves.Block{leaves.Draw{What: b.leftIn(n, "Bourbon", maltFill, bourbon), Low: 340, Weight: 1, Most: 560}, leaves.Draw{What: b.leftIn(n, "Rye", grainFill, rye), Low: 340, Weight: 1, Most: 560}}, rest...)}},
		Tall: append([]leaves.Block{leaves.Split{Weight: 1, Parts: []leaves.Column{{Share: 1, Blocks: []leaves.Block{leaves.Draw{What: b.leftIn(2, "Bourbon", maltFill, bourbon), Low: 1100, Weight: 1, Most: 1500}}}, {Share: 1, Blocks: []leaves.Block{leaves.Draw{What: b.leftIn(2, "Rye", grainFill, rye), Low: 1100, Weight: 1, Most: 1500}}}}}}, rest...),
		Foot: []leaves.Button{way("Eight years", Time, yearsView, ""), way("The figures", Science, TableView, "lost"), b.leads("The study", "study/crampton1908")},
	}
}

// walls is the fungus that lives by the vapour (FR-058).
func (b *Book) walls() leaves.Leaf {
	t := b.one(subject, "baudoinia")
	wall, branch := t.Photographs[0], t.Photographs[1]
	name := leaves.Name{Name: "Baudoinia", Under: "a fungus that lives by the vapour"}
	say := leaves.Say{Words: t.Says()}
	see := b.pages.See("", "subject/baudoinia", "subject/angels")
	return leaves.Leaf{
		Title: "Black walls", Kind: compendium.Sourced, Credit: b.pages.Credit(t.Words, wall, branch), Middle: back(Time),
		Wide: []leaves.Column{{Share: 1.4, Blocks: b.pages.Shot(wall, 600, 0, 1)}, {Share: 1, Blocks: flat(b.pages.Shot(branch, 300, 0, 1), []leaves.Block{name, say}, see)}},
		Tall: flat(b.pages.Shot(wall, 500, 0, 1.6), []leaves.Block{name, say}, b.pages.Shot(branch, 320, 0, 1), see),
	}
}
