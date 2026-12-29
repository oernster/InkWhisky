package application

import (
	"math"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"

	"inkwhisky/internal/domain/barrels"
	"inkwhisky/internal/domain/strength"
)

// The dials of the instruments.
const (
	haveDial  = "dilute.have"
	fromDial  = "dilute.from"
	wantDial  = "dilute.want"
	abvDial   = "proof.abv"
	usDial    = "proof.us"
	oldDial   = "proof.old"
	setDial   = "proof.set"
	litreDial = "volume.litres"
	gallons   = "volume.gallons"
	ounces    = "volume.ounces"
	unitDial  = "volume.set"
	holdsDial = "shape.litres"
	tallDial  = "shape.tall"
	twoDial   = "shape.two"
	highDial  = "shape.high"
	acrossD   = "shape.across"
	warmDial  = "loss.warm"
	dampDial  = "loss.damp"
)

// fromTo is a dial between two whole values with how far taps go.
func fromTo(least, first, most int, per float64, taps ...[2]int) dials.Dial {
	return dials.Dial{Least: least, First: first, Most: most, Per: per, Taps: taps}
}

func (b *Book) laboratoryRack(r dials.Rack) {
	percent := func(least, first int) dials.Dial { return fromTo(least, first, 1000, 10, [2]int{1000, 5}) }
	r[haveDial] = fromTo(1, 100, 10000, 1, [2]int{20, 1}, [2]int{200, 5}, [2]int{1000, 50}, [2]int{10000, 500})
	r[fromDial], r[wantDial] = percent(10, 600), percent(5, 400)
	r[abvDial], r[usDial], r[setDial] = percent(0, 400), fromTo(0, 80, 200, 1, [2]int{200, 1}), upTo(2)
	r[oldDial] = fromTo(0, 70, 174, 1, [2]int{174, 1})
	r[litreDial] = fromTo(0, 200, 10000, 1, [2]int{20, 1}, [2]int{1000, 10}, [2]int{10000, 250})
	r[gallons], r[ounces], r[unitDial] = fromTo(0, 53, 2500, 1, [2]int{100, 1}, [2]int{2500, 25}), fromTo(0, 12, 400, 1, [2]int{400, 1}), upTo(2)
	r[holdsDial] = fromTo(1, 200, 1000, 1, [2]int{20, 1}, [2]int{1000, 10})
	r[tallDial], r[twoDial] = fromTo(10, 15, 30, 10, [2]int{30, 1}), upTo(1)
	r[highDial], r[acrossD] = fromTo(20, 85, 200, 1, [2]int{200, 5}), fromTo(20, 55, 200, 1, [2]int{200, 5})
	first, last := b.Sets.Angels[0].Warm, b.Sets.Angels[len(b.Sets.Angels)-1].Warm
	r[warmDial] = fromTo(first, 20, last, 1, [2]int{last, 1})
	r[dampDial] = fromTo(0, 4, len(b.Sets.Humid)-1, 1, [2]int{len(b.Sets.Humid), 1})
}

// settledStrength keeps what is wanted no stronger than what there is: water cannot make it stronger (FR-087).
func (b *Book) settledStrength(set dials.Set) dials.Set {
	r := b.Rack()
	from, want := r.At(set, fromDial), r.At(set, wantDial)
	if want <= from {
		return set
	}
	return r.With(set, wantDial, from)
}

var (
	percent = leaves.With("%")
	inML    = leaves.With("mL")
	inL     = leaves.With("L")
)

// refused is what an instrument says of what it cannot answer.
func refused(asked, said string) leaves.Told {
	return leaves.Told{Parts: [][2]string{{"If you ask for " + asked, said}}}
}

// settings are dials, one under another in the landscape layout.
func settings(of ...leaves.Setting) leaves.Settings {
	out := leaves.Settings{}
	for _, s := range of {
		out.Rows = append(out.Rows, []leaves.Setting{s})
	}
	return out
}

// again puts an instrument back.
func again(of ...string) leaves.Button {
	return leaves.Button{Label: compendium.StartAgain, Act: leaves.Reset(of...)}
}

// poursInto is a straight glass that holds so much when full, with its parts from the foot up and words under it.
func poursInto(x, foot, w, full, holds float64, parts []leaves.Year, fills []leaves.Fill, words ...string) (out []leaves.Mark) {
	at := foot
	for i, p := range parts {
		h := full * p.Value / holds
		out = append(out, leaves.Box(x-w/2, at-h, w, h, fills[i], 3))
		at -= h
	}
	out = append(out, leaves.Poly{At: [][2]float64{{x - w/2, foot - full}, {x - w/2, foot}, {x + w/2, foot}, {x + w/2, foot - full}}, Edge: 8})
	for i, t := range words {
		px, looks := 40, leaves.Bold
		if i > 0 {
			px, looks = 34, leaves.Plain
		}
		out = append(out, leaves.Text{Words: t, X: x, Y: foot + 50 + 42*float64(i), Px: px, Looks: looks, Anchor: leaves.Middle})
	}
	return out
}

// glassHolds is how much more than the whole a glass of a drawing holds.
const glassHolds = 1.08

var addedWater = leaves.Fill{Hue: leaves.Cyan, Pattern: "level"}

// watered is a spirit before and after its water.
func watered(have, from, want float64, t strength.Thinned) leaves.Drawing {
	return func(r leaves.Room) []leaves.Mark {
		foot, full, w := r.H-110, r.H-130, min(r.W*.24, 260)
		fills := []leaves.Fill{washFill, addedWater}
		out := poursInto(r.W*.24, foot, w, full, t.Makes*glassHolds, []leaves.Year{{Value: have}}, fills, inML(have), "at "+percent(from))
		out = append(out, poursInto(r.W*.76, foot, w, full, t.Makes*glassHolds, []leaves.Year{{Value: have}, {Value: t.Makes - have}}, fills, leaves.Digits(t.Makes, 4)+" mL", "at "+percent(want))...)
		return append(out, compendium.Arrow([][2]float64{{r.W * .43, foot - full*.45}, {r.W * .57, foot - full*.45}}, 9)...)
	}
}

// dilute is how much water brings a finished whisky to another strength (FR-087).
func (b *Book) dilute(d leaves.Reckoner) leaves.Leaf {
	have, from, want := d.In(haveDial), d.In(fromDial), d.In(wantDial)
	most := d.Setting(wantDial, "You want", percent)
	most.Limits = "more than 0, up to what you have"
	if d.At(wantDial) >= d.At(fromDial) {
		most.More = leaves.Act{}
	}
	left := []leaves.Block{settings(d.Setting(haveDial, "You have", inML), d.Setting(fromDial, "at", percent), most)}
	t, err := b.densities().Thin(have, from, want)
	draw, key := []leaves.Block{}, leaves.Key{Across: 2, Rows: []leaves.Keyed{{Fill: washFill, Words: "what you have"}, {Fill: addedWater, Words: "water"}}}
	if err == nil {
		left = append(left, leaves.Big{Label: "Water", Value: leaves.Digits(t.Ideal, 4) + " mL", Fill: leaves.Cyan}, leaves.Big{Label: "In all", Value: leaves.Digits(t.Makes, 4) + " mL"})
		draw = []leaves.Block{leaves.Draw{What: watered(have, from, want, t), Low: 480, Weight: 1, Most: 900}, key}
	}
	rest := []leaves.Block{says("By the plain sum. The two shrink a little as they meet, so it truly takes " + leaves.Digits(t.Water, 4) + " mL of water to fill " + leaves.Digits(t.Makes, 4) + " mL.")}
	if want < whole {
		rest = append(rest, refused("more than "+percent(from), "Water cannot make it stronger. The most you can ask for is "+percent(from)+"."))
	}
	return leaves.Leaf{
		Title: "Diluting", Kind: compendium.WorkedOut, Credit: circular + " For a finished whisky; all at 20 °C.", Middle: back(Laboratory),
		Wide: []leaves.Column{{Share: 1, Blocks: flat(left, rest)}, {Share: 1, Blocks: draw}}, Tall: flat(left, draw, rest),
		Foot: []leaves.Button{b.leads("Two make less than two", "page/mixing"), again(haveDial, fromDial, wantDial)},
	}
}

// strengthOf is the strength that is set, by whichever measure it is set in. No dial goes past pure alcohol.
func strengthOf(d leaves.Reckoner) float64 {
	v := d.In(abvDial)
	switch d.At(setDial) {
	case 1:
		v, _ = strength.OfUS(d.In(usDial))
	case 2:
		v, _ = strength.OfBritish(d.In(oldDial))
	}
	return v
}

// ladders are the three measures of one strength side by side.
func ladders(abv, us, old float64) leaves.Drawing {
	return func(r leaves.Room) (out []leaves.Mark) {
		const top, under, half, px, near = 110, 30, 34, 32, 44
		foot := r.H - under
		at := func(v float64) float64 { return foot - (foot-top)*v/whole }
		for i, m := range []struct {
			name, unit  string
			step, scale float64
			said        string
		}{{"By volume", "per cent", 20, 1, leaves.Digits(abv, 3)}, {"US proof", "degrees", 40, us / max(abv, .001), leaves.Digits(us, 4)}, {"Old British", "degrees", 35, old / max(abv, .001), leaves.Digits(old, 3)}} {
			if abv == 0 {
				m.scale = []float64{1, 2, whole / 57.15}[i]
			}
			x := r.W * (.2 + .3*float64(i))
			out = append(out, leaves.Text{Words: m.name, X: x, Y: 40, Px: 40, Looks: leaves.Bold, Anchor: leaves.Middle, Room: r.W * .29, Least: 30}, leaves.Text{Words: m.unit, X: x, Y: 82, Px: 34, Anchor: leaves.Middle},
				leaves.Box(x-half, top, 2*half, foot-top, white, 6), leaves.Box(x-half, at(abv), 2*half, foot-at(abv), washFill, 6))
			for v := 0.0; v/m.scale <= whole+.01; v += m.step {
				y := at(v / m.scale)
				out = append(out, leaves.Line(x-half, y, x-half-22, y, 4, ""))
				if math.Abs(y-at(abv)) > near || v == 0 {
					out = append(out, leaves.Text{Words: leaves.Num(v), X: x - half - 30, Y: y + 11, Px: px, Anchor: leaves.End})
				}
			}
			out = append(out, leaves.Text{Words: m.said, X: x + half + 16, Y: max(at(abv)-16, top+34), Px: 46, Looks: leaves.Bold})
		}
		return append(out, leaves.Line(r.W*.2-half, at(abv), r.W*.8+half, at(abv), 6, leaves.Red))
	}
}

// proof is one strength in three measures (FR-088).
func (b *Book) proof(d leaves.Reckoner) leaves.Leaf {
	abv := strengthOf(d)
	us, old, _ := strength.Proofs(abv) // a strength that is set is one that can be
	set := d.Setting(abvDial, "Strength by volume", percent)
	foot := []leaves.Button{chosen("Set US proof", setDial, 1), chosen("Set old British", setDial, 2)}
	degrees := leaves.With("degrees")
	first := leaves.Button{Label: "Set by volume", Act: leaves.Put(leaves.Preset{Dial: setDial})}
	switch d.At(setDial) {
	case 1:
		set, foot[0] = d.Setting(usDial, "US proof", degrees), first
	case 2:
		set, foot[1] = d.Setting(oldDial, "Old British proof", degrees), first
	}
	left := []leaves.Block{settings(set), leaves.Big{Label: "By volume", Value: percent(abv)}, leaves.Big{Label: "US proof", Value: leaves.Digits(us, 4)}, leaves.Big{Label: "Old British proof", Value: leaves.Digits(old, 3), Fill: leaves.Cyan}}
	rest := []leaves.Block{
		leaves.Say{Words: b.tell("subject/proof")}, leaves.Note{Words: "Two sums, never one word for both. The old British measure ended on 1 January 1980; 57.15% by volume was its 100 degrees, itself rounded."},
		refused("210 US proof", "Pure alcohol is 200 US proof. Nothing is stronger."),
	}
	draw := []leaves.Block{leaves.Draw{What: ladders(abv, us, old), Low: 560, Weight: 1, Most: 1040}}
	return leaves.Leaf{
		Title: "Strength and proof", Kind: compendium.WorkedOut, Credit: "Words: " + wiki + ". US proof: 27 CFR 5.1, public domain.", Middle: back(Laboratory),
		Wide: []leaves.Column{{Share: 1, Blocks: flat(left, rest)}, {Share: 1.05, Blocks: draw}}, Tall: flat(left, draw, rest), Foot: append(foot, again(abvDial, usDial, oldDial, setDial)),
	}
}

// millilitres is the amount that is set, by whichever unit it is set in.
func millilitres(d leaves.Reckoner) float64 {
	switch d.At(unitDial) {
	case 1:
		return d.In(gallons) * strength.USGallon
	case 2:
		return d.In(ounces) * strength.USOunce
	}
	return d.In(litreDial) * strength.Litre
}

// in is so many millilitres in a unit, as a page writes it.
func in(ml, unit float64) string {
	v, _ := strength.To(ml, unit) // no dial goes under nothing
	return leaves.Digits(v, 4)
}

func twoGallons(r leaves.Room) []leaves.Mark {
	const larger = strength.ImperialGallon * 1.06
	foot, full := r.H-110, r.H-130
	out := poursInto(r.W*.26, foot, r.W*.3, full, larger, []leaves.Year{{Value: strength.USGallon}}, []leaves.Fill{maltFill}, "US gallon", leaves.Exact(math.Round(strength.USGallon))+" mL")
	return append(out, poursInto(r.W*.74, foot, r.W*.3, full, larger, []leaves.Year{{Value: strength.ImperialGallon}}, []leaves.Fill{grainFill}, "Imperial gallon", leaves.Exact(math.Round(strength.ImperialGallon))+" mL")...)
}

// volume is an amount in litres and in the gallons and ounces of two countries (FR-089).
func (b *Book) volume(d leaves.Reckoner) leaves.Leaf {
	ml := millilitres(d)
	set := d.Setting(litreDial, "Amount", inL)
	foot := []leaves.Button{chosen("Set US gallons", unitDial, 1), chosen("Set US ounces", unitDial, 2)}
	first := leaves.Button{Label: "Set litres", Act: leaves.Put(leaves.Preset{Dial: unitDial})}
	switch d.At(unitDial) {
	case 1:
		set, foot[0] = d.Setting(gallons, "Amount", leaves.With("US gallons")), first
	case 2:
		set, foot[1] = d.Setting(ounces, "Amount", leaves.With("US fl oz")), first
	}
	left := []leaves.Block{settings(set), leaves.Big{Label: "Litres", Value: in(ml, strength.Litre)}, leaves.Big{Label: "US gallons", Value: in(ml, strength.USGallon)}, leaves.Big{Label: "Imperial gallons", Value: in(ml, strength.ImperialGallon), Fill: leaves.Cyan},
		leaves.Facts{Rows: [][2]string{{"US fluid ounces", in(ml, strength.USOunce)}, {"Imperial fluid ounces", in(ml, strength.ImperialOunce)}, {"1 US fluid ounce", hundredth(strength.USOunce) + " mL"}, {"1 imperial fluid ounce", hundredth(strength.ImperialOunce) + " mL"}}}}
	rest := []leaves.Block{says("The ounce of the United States is the larger of the two; its gallon is the smaller. One holds 128 ounces, the other 160."), refused("12 fluid ounces", "Whose ounce? This page sets those of the United States and shows both.")}
	draw := []leaves.Block{leaves.Draw{What: twoGallons, Low: 460, Weight: 1, Most: 1000}}
	return leaves.Leaf{
		Title: "Volumes", Kind: compendium.WorkedOut, Credit: "Units as their definitions fix them.", Middle: back(Laboratory), Wide: []leaves.Column{{Share: 1, Blocks: flat(left, rest)}, {Share: 1, Blocks: draw}}, Tall: flat(left, draw, rest),
		Foot: append(foot, again(litreDial, gallons, ounces, unitDial)),
	}
}

// upright is a cylinder seen from the side, a little from above.
func upright(x, foot, w, h float64, fill leaves.Fill) []leaves.Mark {
	const lip, edge = .11, 6
	plain := leaves.Fill{Hue: fill.Hue}
	return []leaves.Mark{
		compendium.Area(compendium.Oval(x, foot, w/2, w*lip, 0, 360), plain, edge), leaves.Box(x-w/2, foot-h, w, h, fill, 0), leaves.Line(x-w/2, foot-h, x-w/2, foot, edge, ""), leaves.Line(x+w/2, foot-h, x+w/2, foot, edge, ""),
		compendium.Area(compendium.Oval(x, foot-h, w/2, w*lip, 0, 360), white, edge),
	}
}

// fourSizes are cylinders of one shape on one scale, with their square centimetres of wood to a litre.
func fourSizes(first, tall float64) leaves.Drawing {
	sizes := []float64{first, hogsheadHolds, buttHolds, lawHolds}
	largest, _ := barrels.Holding(max(first, lawHolds), tall) // the dials begin at 1
	return func(r leaves.Room) (out []leaves.Mark) {
		const text = 190
		across := 4
		if r.H > r.W*.7 {
			across = 2
		}
		rows := len(sizes) / across
		deep, w := r.H/float64(rows), r.W/float64(across)
		scale := min((deep-text)/largest.High, w*.84/(2*largest.Radius))
		for i, v := range sizes {
			c, _ := barrels.Holding(v, tall)
			x, foot := w*(float64(i%across)+.5), deep*float64(i/across+1)-128
			fill := plateFill
			if i == 0 {
				fill = washFill
			}
			out = append(out, upright(x, foot, 2*c.Radius*scale, c.High*scale, fill)...)
			out = append(out, leaves.Text{Words: inL(v), X: x, Y: foot + 76, Px: 42, Looks: leaves.Bold, Anchor: leaves.Middle}, leaves.Text{Words: leaves.Digits(c.PerLitre(), 3), X: x, Y: foot + 114, Px: 38, Anchor: leaves.Middle})
		}
		return out
	}
}

// shapeOf is how much wood touches a litre in a cask as a plain cylinder (FR-090).
func (b *Book) shapeOf(d leaves.Reckoner) leaves.Leaf {
	const cm = 100
	holds, tall := d.In(holdsDial), d.In(tallDial)
	set := settings(d.Setting(holdsDial, "It holds", inL), d.Setting(tallDial, "Height to width", leaves.With("to 1")))
	other := chosen("Set two lengths", twoDial, 1)
	if d.At(twoDial) == 1 {
		across := d.In(acrossD) / cm
		c := barrels.Cylinder{Radius: across / 2, High: d.In(highDial) / cm}
		holds, tall = c.Litres(), c.High/across
		set = settings(d.Setting(highDial, "Height", leaves.With("cm")), d.Setting(acrossD, "Width", leaves.With("cm")))
		other = chosen("Set what it holds", twoDial, 0)
	}
	c, _ := barrels.Holding(holds, tall) // the dials begin over nothing
	first := math.Round(holds)
	left := []leaves.Block{set, leaves.Big{Label: "Wood to a litre", Value: leaves.Digits(c.PerLitre(), 4) + " cm²"}, leaves.Facts{Rows: [][2]string{{"It holds", inL(math.Round(holds*10) / 10)}, {"Height", leaves.Digits(c.High*cm, 3) + " cm"}, {"Width", leaves.Digits(2*c.Radius*cm, 3) + " cm"}}}}
	draw := []leaves.Block{bar("Four sizes, one shape", "cm² to a litre"), leaves.Draw{What: fourSizes(max(first, 1), tall), Low: 540, Weight: 1, Most: 900}}
	rest := []leaves.Block{leaves.Say{Words: b.tell("subject/size")}, leaves.Note{Words: "A plain cylinder with flat ends, all of it full. A cask bulges and is not full, so this is an idea of a cask. It says nothing about how long a whisky should lie."}, refused("a height of 0", "Without a height it holds nothing.")}
	return leaves.Leaf{
		Title: "Wood to a litre", Kind: compendium.WorkedOut, Credit: "Words: " + wiki + ". The sum is a cylinder's.", Middle: back(Laboratory), Wide: []leaves.Column{{Share: 1, Blocks: flat(left, rest)}, {Share: 1.2, Blocks: draw}}, Tall: flat(left, draw, rest),
		Foot: []leaves.Button{other, again(holdsDial, tallDial, highDial, acrossD, twoDial)},
	}
}

// lossBars is a row of the table: what is lost at one warmth in air of every dampness.
func (b *Book) lossBars(warm, damp int) leaves.Drawing {
	row := b.Sets.Angels[warm-b.Sets.Angels[0].Warm]
	most := 0.0
	for _, v := range row.Lost {
		most = max(most, v)
	}
	top, parts := leaves.Nice(most * 1.05)
	axes := leaves.Axes{X: [2]float64{0, float64(len(b.Sets.Humid))}, Y: [2]float64{0, top}, YTicks: leaves.Ticks(top, parts), XTicks: []float64{}, YName: "Lost in a year at " + figure(warm) + " °C, %", XName: "damp of the air, %"}
	for i := range b.Sets.Humid {
		axes.XTicks = append(axes.XTicks, float64(i)+.5)
	}
	axes.SayX = func(v float64) string { return figure(b.Sets.Humid[int(v)]) }
	return leaves.Charted(axes, func(c leaves.Chart, _ leaves.Room) (out []leaves.Mark) {
		for i, v := range row.Lost {
			a, z := c.At(float64(i)+.12, v), c.At(float64(i)+.88, 0)
			fill, edge, px, looks := white, 4.0, 30, leaves.Plain
			if i == damp {
				fill, edge, px, looks = rackFill, 7, 38, leaves.Bold
			}
			out = append(out, leaves.Box(a[0], a[1], z[0]-a[0], z[1]-a[1], fill, edge), leaves.Text{Words: leaves.Exact(v), X: (a[0] + z[0]) / 2, Y: a[1] - 12, Px: px, Looks: looks, Anchor: leaves.Middle, Halo: true})
		}
		return out
	})
}

// lossAt is one cell of the table of the angels' share (FR-091).
func (b *Book) lossAt(d leaves.Reckoner) leaves.Leaf {
	warm, damp := d.At(warmDial), d.At(dampDial)
	humid := b.Sets.Humid
	cell, _ := b.Sets.Share(warm, humid[damp]) // the dials have only what the table has
	air := d.Setting(dampDial, "Damp of the air", func(v float64) string { return figure(humid[int(v)]) + "%" })
	air.Limits = figure(humid[0]) + " to " + figure(humid[len(humid)-1]) + "% by fives"
	coldest := b.Sets.Angels[0].Warm
	left := []leaves.Block{settings(d.Setting(warmDial, "Warmth of the store", leaves.With("°C")), air), leaves.Big{Label: "Lost in a year", Value: leaves.Exact(cell) + "%"}}
	draw := []leaves.Block{leaves.Draw{What: b.lossBars(warm, damp), Low: 540, Weight: 1, Most: 1000}}
	rest := []leaves.Block{
		says("One year only. In the second year the cask holds less and its strength has changed, so the figure may not simply be used again."),
		leaves.Note{Words: cuban + " It shows a cell of that table; nothing between the cells is worked out."}, refused("5 °C", "The table begins at "+figure(coldest)+" °C. Nothing is known here below that."),
	}
	return leaves.Leaf{
		Title: "A year in the store", Kind: compendium.Measured, Credit: rum + ".", Middle: back(Laboratory), Wide: []leaves.Column{{Share: 1, Blocks: flat(left, rest)}, {Share: 1.15, Blocks: draw}}, Tall: flat(left, draw, rest),
		Foot: []leaves.Button{{Label: "The whole table", Act: leaves.To(opened(Time))}, again(warmDial, dampDial)},
	}
}
