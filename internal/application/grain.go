package application

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/told"
)

// The views of Grain to glass.
const (
	stepView   = "step"
	grainsView = "grains"
	cropsView  = "crops"
)

// The dials of Grain to glass: whether the grains stand by name and which two of them are compared.
const (
	grainsDial = "grains.named"
	oneDial    = "crops.one"
	otherDial  = "crops.other"
)

const million = 1e6

func (b *Book) grainRack(r dials.Rack) {
	r[grainsDial] = upTo(1)
	r[oneDial], r[otherDial] = upTo(len(b.Crops)-1), dials.Dial{First: 1, Most: len(b.Crops) - 1, Per: 1, Taps: [][2]int{{len(b.Crops), 1}}}
}

func (b *Book) grain(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.steps(), true
	case stepView:
		return b.step(at.ID)
	case grainsView:
		return b.grains(d), true
	case cropsView:
		return b.twoCrops(d), true
	}
	return leaves.Leaf{}, false
}

// steps are the eight from the grain to the glass (FR-043).
func (b *Book) steps() leaves.Leaf {
	page := func(across int) []leaves.Block {
		grid := leaves.Grid{Across: across, Low: 340, Px: 40}
		for i, t := range b.all(step) {
			grid.Cards = append(grid.Cards, leaves.Card{Name: figure(i+1) + " " + t.Name, Under: []string{t.Under}, Picture: b.pages.Face(t), Act: b.pages.Act(told.Ref(step + "/" + t.ID))})
		}
		return []leaves.Block{grid}
	}
	return leaves.Leaf{
		Title: subjects[Grain-1], Kind: compendium.Sourced, Credit: eachOwn, Wide: []leaves.Column{{Share: 1, Blocks: page(4)}}, Tall: page(2),
		Foot: []leaves.Button{way("Grains", Grain, grainsView, ""), b.leads("Peat", "subject/peat"), b.leads("Yeast", "subject/yeast"), way("Kinds of whisky", Kinds, "", "")},
	}
}

func (b *Book) step(id string) (leaves.Leaf, bool) {
	all := b.all(step)
	return b.thing(step, id, all, func(t *almanac.Thing, p *compendium.Page) {
		p.Facts = [][2]string{{"Step", fmt.Sprintf("%d of %d", slices.Index(all, t)+1, len(all))}}
	})
}

// last is the harvest of a grain in the last year.
func (c Crop) last() float64 { return c.World.Values[len(c.World.Values)-1] }

// lastYear is the last one of the harvests, the same for each grain.
func (b *Book) lastYear() int { return b.Crops[0].World.Years[len(b.Crops[0].World.Years)-1] }

// millions is a harvest in millions of tonnes.
func millions(tonnes float64) string {
	const whole = 100
	v := tonnes / million
	switch {
	case v >= whole:
		return leaves.Exact(float64(int(v + .5)))
	case v < 1:
		return leaves.Digits(v, 2)
	}
	return leaves.Digits(v, 3)
}

// largest is how many of the countries that grow the most a page names.
const largest = 3

const everyUse = "The harvest for every use: food, fodder and drink. How much went to whisky it does not say."

// grains are those a whisky is made of with the harvest of the world (FR-045).
func (b *Book) grains(d leaves.Reckoner) leaves.Leaf {
	named := d.At(grainsDial) == 1
	crops := slices.Clone(b.Crops)
	other := chosen("Sort by name", grainsDial, 1)
	if named {
		other = chosen("Sort by harvest", grainsDial, 0)
	}
	slices.SortStableFunc(crops, func(a, b Crop) int {
		if named {
			return strings.Compare(a.Name, b.Name)
		}
		return cmp.Compare(b.last(), a.last())
	})
	var rows []compendium.Lying
	top := 0.0
	for _, c := range crops {
		top = max(top, c.last())
		rows = append(rows, compendium.Lying{Name: c.Name, Said: millions(c.last()), Value: c.last(), Act: b.pages.Act(told.Ref(subject + "/" + c.Grain))})
	}
	grid := leaves.Grid{Across: 2, Low: 250}
	for _, id := range []string{"barley", "maize", "rye", "millet"} {
		t := b.one(subject, id)
		grid.Cards = append(grid.Cards, leaves.Card{Name: t.Name, Picture: b.pages.Face(t), Act: b.pages.Act(told.Ref(subject + "/" + id))})
	}
	say := leaves.Say{Words: b.tell("subject/whisky", "subject/mash-bill"), Most: 3}
	bars := []leaves.Block{bar(fmt.Sprintf("Grown in the world, %d", b.lastYear()), "million tonnes"), compendium.Bars{Left: 230, Right: 130, Top: top, Fill: leaves.Fill{Hue: leaves.Yellow, Pattern: "dots"}, Low: 90, Most: 96}.Of(rows), leaves.Note{Words: everyUse}}
	return beside(leaves.Leaf{
		Title: "Grains", Kind: compendium.Sourced, Credit: "Words: " + wiki + ". " + fao + ". " + eachOwn, Middle: back(Grain),
		Foot: []leaves.Button{way("Compare two", Grain, cropsView, ""), other, b.leads("Wheat", "subject/wheat")},
	}, .85, []leaves.Block{grid, say}, bars)
}

// yearly are the harvests of a grain as a chart has them: what is not an official figure is hatched.
func (c Crop) yearly() (out []leaves.Year) {
	for i, y := range c.World.Years {
		out = append(out, leaves.Year{Year: y, Value: c.World.Values[i] / million, Estimate: c.World.Flags[i] != 'A'})
	}
	return out
}

// harvested is what stands on the page of a grain: the world's harvest by the year with the largest growers (FR-045).
func (b *Book) harvested(id string) []leaves.Block {
	i := slices.IndexFunc(b.Crops, func(c Crop) bool { return c.Grain == id })
	if i < 0 {
		return nil
	}
	c := b.Crops[i]
	of := c.yearly()
	facts := leaves.Facts{}
	for _, l := range c.Largest[:min(largest, len(c.Largest))] {
		facts.Rows = append(facts.Rows, [2]string{l.Name, millions(l.Tonnes)})
	}
	out := []leaves.Block{bar("The world's harvest", "million tonnes a year"), leaves.Draw{What: leaves.Years(of, leaves.Yellow, of[0].Year, of[len(of)-1].Year), Low: 230, Most: 420}}
	if slices.ContainsFunc(of, func(y leaves.Year) bool { return y.Estimate }) {
		out = append(out, leaves.Note{Words: "Hatched: no official figure but an estimate or one worked out from others. " + everyUse})
	} else {
		out = append(out, leaves.Note{Words: everyUse})
	}
	return append(out, bar(fmt.Sprintf("The largest, %d", b.lastYear()), "million tonnes"), facts)
}

// twoCrops is the harvests of two grains on one scale over the years (FR-045).
func (b *Book) twoCrops(d leaves.Reckoner) leaves.Leaf {
	one, other := b.Crops[d.At(oneDial)], b.Crops[d.At(otherDial)]
	top, parts := leaves.Nice(max(slices.Max(one.World.Values), slices.Max(other.World.Values)) / million)
	years := one.World.Years
	const every = 10
	axes := leaves.Axes{X: [2]float64{float64(years[0]), float64(years[len(years)-1])}, Y: [2]float64{0, top}, YTicks: leaves.Ticks(top, parts), YName: "million tonnes a year", SayX: func(v float64) string { return figure(int(v)) }}
	for y := (years[0]/every + 1) * every; y <= years[len(years)-1]; y += every {
		axes.XTicks = append(axes.XTicks, float64(y))
	}
	chart := leaves.Charted(axes, func(c leaves.Chart, _ leaves.Room) (out []leaves.Mark) {
		for i, of := range []Crop{one, other} {
			var line [][2]float64
			for k, y := range of.World.Years {
				line = append(line, c.At(float64(y), of.World.Values[k]/million))
			}
			out = append(out, leaves.Poly{At: line, Edge: 6})
			for k := 0; k < len(line); k += 3 {
				out = append(out, leaves.Dot(line[k][0], line[k][1], pairShapes[i], pairHues[i], 11)...)
			}
		}
		return out
	})
	key := leaves.Key{Across: 2, Rows: []leaves.Keyed{{Fill: leaves.Fill{Hue: pairHues[0]}, Words: one.Name + ", round", End: millions(one.last())}, {Fill: leaves.Fill{Hue: pairHues[1]}, Words: other.Name + ", square", End: millions(other.last())}}}
	name := func(v float64) string { return b.Crops[int(v)].Name }
	set := leaves.Settings{Rows: [][]leaves.Setting{{unsaid(d.Setting(oneDial, "One grain", name)), unsaid(d.Setting(otherDial, "The other", name))}}}
	return both(leaves.Leaf{Title: "Two grains", Kind: compendium.Sourced, Credit: fao + ".", Middle: way("Grains", Grain, grainsView, "")},
		append([]leaves.Block{leaves.Draw{What: chart, Low: 480, Weight: 1, Most: 1000}, key, leaves.Note{Words: fmt.Sprintf("The figure beside each is that of %d in million tonnes. ", b.lastYear()) + everyUse}, set}, b.pages.See("", told.Ref(subject+"/"+one.Grain), told.Ref(subject+"/"+other.Grain))...)...)
}

// The marks of two things on one chart.
var (
	pairHues   = []string{leaves.Yellow, leaves.Green}
	pairShapes = []leaves.Shape{leaves.Round, leaves.Square}
)

// unsaid is a setting whose limits say nothing, as between names.
func unsaid(s leaves.Setting) leaves.Setting {
	s.Limits = ""
	return s
}
