package application

import (
	"slices"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/told"

	"inkwhisky/internal/domain/trade"
)

// fromYear and toYear are the years between which the front page marks the moments.
const fromYear, toYear = 1500, 2000

// Front is the distillery of the day with the subjects (FR-001, FR-019).
func (b *Book) Front() leaves.Front {
	f := leaves.Front{Heading: "Distillery of the day", Note: "Yellow: countries with a distillery in this book. " + eachOwn}
	if ref, of := b.pages.Daily(b.today(), distillery); of != nil {
		room, _ := b.pages.Link(ref)
		_, id := ref.Of()
		f.Name, f.Under, f.Words, f.Picture, f.Link = of.Name, dayUnder(*b.Distilleries.One(id)), of.Says(), b.pages.Face(of), room.Link
	}
	face := func(ref told.Ref) leaves.Drawing { return b.pages.Beside(b.Almanac.One(ref).Photographs[0]) }
	for i, d := range []struct {
		count string
		draw  leaves.Drawing
	}{
		{count(len(b.Distilleries.Countries()), "countries"), b.worldSign}, {count(len(b.Distilleries), "distilleries"), face("distillery/highland-park-distillery")}, {b.many(step, "steps"), face("step/malting")}, {"copper at work", face("subject/pot-still")},
		{"oak and coopers", face("subject/stave")}, {"the angels' share", b.shareSign}, {b.many(subject, "subjects"), b.shape(cisLactone)}, {b.many(word, "words"), drawnGlass("glencairn")},
		{b.many(kind, "kinds"), lawSign}, {"then and now", face("plate/bow-street")}, {count(len(b.Almanac.Moments.All()), "moments"), b.history.Ticks(fromYear, toYear)}, {"five instruments", measure},
		{"yours to write", leaves.Slip("warm copper,", "pear drops,", "rain outside")},
	} {
		f.Tiles = append(f.Tiles, leaves.Tile{Name: subjects[i], Count: d.count, Draw: d.draw})
	}
	return f
}

// dayUnder is where the distillery of the day is, with its state where that is not that it works.
func dayUnder(d trade.Distillery) string {
	out := d.Country
	if d.Region != "" {
		out = d.Region + ", " + out
	}
	if d.State != trade.Working {
		out += "; " + said(d.State)
	}
	return out
}

func (b *Book) worldSign(r leaves.Room) []leaves.Mark {
	m := b.lands(r, worldOf, worldOf.Whole(), 1)
	m.Fills = map[string]leaves.Fill{}
	for _, c := range b.Distilleries.Countries() {
		m.Fills[codes[c.Name]] = leaves.Fill{Hue: leaves.Yellow}
	}
	return []leaves.Mark{m}
}

// shareSign is a coarse part of the table of the angels' share.
func (b *Book) shareSign(r leaves.Room) (out []leaves.Mark) {
	const down, across = 3, 2
	rows, cols := (len(b.Sets.Angels)+down-1)/down, (len(b.Sets.Humid)+across-1)/across
	w, h := r.W/float64(cols), r.H/float64(rows)
	for i := range rows {
		for k := range cols {
			out = append(out, leaves.Box(w*float64(k), h*float64(i), w, h, lossFill(b.Sets.Angels[i*down].Lost[k*across]), 2))
		}
	}
	return out
}

// lawSign is a page of law with its seal.
func lawSign(r leaves.Room) []leaves.Mark {
	const pad, edge, lines, seal = 24, 7, 6, 32
	w := min(r.W*.62, r.H*.78)
	x := (r.W - w) / 2
	out := []leaves.Mark{leaves.Box(x, 4, w, r.H-8, white, edge)}
	for i := range lines {
		end := x + w - pad
		if i%3 == 0 {
			end -= 2 * pad
		}
		y := 34 + float64(i)*r.H*.1
		out = append(out, leaves.Line(x+pad, y, end, y, 5, ""))
	}
	return append(out, leaves.Disc{X: x + w - 52, Y: r.H - 56, R: seal, Fill: leaves.Fill{Hue: leaves.Red}, Edge: 5})
}

// measure is a measuring glass, part full: the sign of the laboratory.
func measure(r leaves.Room) []leaves.Mark {
	const marks = 8
	w, x, foot := r.W*.26, r.W/2, r.H*.9
	out := []leaves.Mark{leaves.Box(x-w/2, r.H*.42, w, foot-r.H*.42, washFill, 3), leaves.Poly{At: [][2]float64{{x - w/2, 6}, {x - w/2, foot}, {x + w/2, foot}, {x + w/2, 6}}, Edge: 7}, leaves.Line(x-w*.95, r.H*.93, x+w*.95, r.H*.93, 12, "")}
	for i := range marks {
		y, long := r.H*(.82-float64(i)*.1), w*.25
		if i%2 == 1 {
			long = w * .45
		}
		out = append(out, leaves.Line(x+w/2, y, x+w/2-long, y, 4, ""))
	}
	return out
}

// The views of Laboratory.
const (
	diluteView = "dilute"
	proofView  = "proof"
	volumeView = "volume"
	shapeView  = "shape"
	lossView   = "loss"
)

func (b *Book) laboratory(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.instruments(), true
	case diluteView:
		return b.dilute(d), true
	case proofView:
		return b.proof(d), true
	case volumeView:
		return b.volume(d), true
	case shapeView:
		return b.shapeOf(d), true
	case lossView:
		return b.lossAt(d), true
	}
	return leaves.Leaf{}, false
}

// instruments is what the subject opens on (FR-085).
func (b *Book) instruments() leaves.Leaf {
	photo := b.one(subject, "hydrometer").Photographs[0]
	cards := []leaves.Card{
		{Name: "Diluting", Under: []string{"how much water"}, Draw: diluteSign}, {Name: "Strength and proof", Under: []string{"three measures, one glass"}, Draw: proofSign}, {Name: "Volumes", Under: []string{"litres, gallons and ounces"}, Draw: volumeSign},
		{Name: "Wood to a litre", Under: []string{"the size of a cask"}, Draw: shapeSign}, {Name: "A year in the store", Under: []string{"what the angels take"}, Draw: lossSign}, {Name: "The hydrometer", Under: []string{"how strength is read"}, Picture: b.pages.Picture(photo), Act: b.pages.Act("subject/hydrometer")},
	}
	for i, view := range []string{diluteView, proofView, volumeView, shapeView, lossView} {
		cards[i].Act = leaves.To(leaves.At(Laboratory, view, ""))
	}
	page := func(across int) []leaves.Block {
		return []leaves.Block{leaves.Grid{Cards: slices.Clone(cards), Across: across, Low: 380, Px: 42}, leaves.Note{Words: "The first five are instruments you set; the sixth is a page to read. Its picture shows a spirit meter afloat in cognac."}}
	}
	return leaves.Leaf{Title: subjects[Laboratory-1], Kind: compendium.WorkedOut, Credit: "Sums and tables, each named on its own page. " + b.pages.Credit(nil, photo), Wide: []leaves.Column{{Share: 1, Blocks: page(3)}}, Tall: page(2)}
}
