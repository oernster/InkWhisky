package application

import (
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/told"
)

// glass is an outline of ours of a glass: how far it is from its middle to its side going down it, both as shares of
// its height, with the shares between which a drink would stand.
type glass struct {
	sides [][2]float64
	drink [2]float64
}

// outlined are the glasses; none is to a scale or of one maker (FR-069).
var outlined = map[string]glass{
	"glencairn": {[][2]float64{{0, .2}, {.12, .2}, {.3, .235}, {.5, .31}, {.62, .3}, {.74, .17}, {.8, .11}, {.86, .17}, {1, .22}}, [2]float64{.44, .78}},
	"copita":    {[][2]float64{{0, .17}, {.2, .22}, {.36, .24}, {.48, .2}, {.56, .06}, {.6, .03}, {.92, .03}, {.95, .1}, {1, .2}}, [2]float64{.3, .55}},
	"tumbler":   {[][2]float64{{.42, .3}, {.95, .27}, {1, .265}}, [2]float64{.72, .93}},
	"snifter":   {[][2]float64{{.12, .2}, {.3, .33}, {.48, .38}, {.62, .3}, {.72, .1}, {.76, .04}, {.92, .04}, {.95, .14}, {1, .24}}, [2]float64{.46, .71}},
	"highball":  {[][2]float64{{.05, .19}, {1, .17}}, [2]float64{.35, .95}},
	"shot":      {[][2]float64{{.58, .16}, {1, .12}}, [2]float64{.68, .93}},
}

// smooth is a side with points between those given, so that it bends.
func smooth(of [][2]float64) (out [][2]float64) {
	const between = 8
	if len(of) <= 3 {
		return of
	}
	for i := range len(of) - 1 {
		a, b, c, d := of[max(0, i-1)], of[i], of[i+1], of[min(len(of)-1, i+2)]
		for k := range between {
			t := float64(k) / between
			v := .5 * (2*b[1] + (c[1]-a[1])*t + (2*a[1]-5*b[1]+4*c[1]-d[1])*t*t + (3*b[1]-a[1]-3*c[1]+d[1])*t*t*t)
			out = append(out, [2]float64{b[0] + (c[0]-b[0])*t, v})
		}
	}
	return append(out, of[len(of)-1])
}

// drawnGlass is a glass with where a drink would stand in yellow.
func drawnGlass(name string) leaves.Drawing {
	return func(r leaves.Room) []leaves.Mark { return glassIn(name, 0, 0, r.W, r.H) }
}

func glassIn(name string, x, y, w, h float64) []leaves.Mark {
	const wide, edge, rim = 1.2, 7, .03
	g := outlined[name]
	s, cx := min(h, w*wide), x+w/2
	top := y + (h-s)/2
	rows := smooth(g.sides)
	var shape [][2]float64
	for _, p := range rows {
		shape = append(shape, [2]float64{cx - p[1]*s, top + p[0]*s})
	}
	for i := len(rows) - 1; i >= 0; i-- {
		shape = append(shape, [2]float64{cx + rows[i][1]*s, top + rows[i][0]*s})
	}
	drink := above(below(shape, top+g.drink[0]*s), top+g.drink[1]*s)
	return []leaves.Mark{compendium.Area(shape, white, 0), compendium.Area(drink, washFill, 4), leaves.Poly{At: shape, Edge: edge}, compendium.Area(compendium.Oval(cx, top+rows[0][0]*s, rows[0][1]*s, s*rim, 0, 360), white, edge-2)}
}

// drawnQuaich is a shallow cup with two handles.
func drawnQuaich(r leaves.Room) []leaves.Mark {
	const wide, edge = 1.2, 6
	s, cx, m := min(r.H, r.W*wide), r.W/2, r.H*.42
	var out []leaves.Mark
	for _, k := range []float64{-1, 1} {
		out = append(out, compendium.Area([][2]float64{{cx + k*s*.32, m}, {cx + k*s*.52, m}, {cx + k*s*.5, m + s*.07}, {cx + k*s*.3, m + s*.1}}, white, edge))
	}
	bowl := compendium.Curve([][2]float64{{cx - s*.33, m}, {cx - s*.28, m + s*.3}, {cx + s*.28, m + s*.3}, {cx + s*.33, m}})
	return append(out, compendium.Area(bowl, leaves.Fill{Hue: leaves.White, Pattern: "up"}, edge+1), compendium.Area(compendium.Oval(cx, m, s*.33, s*.05, 0, 360), washFill, edge), leaves.Box(cx-s*.13, m+s*.222, s*.26, s*.05, white, edge))
}

// The views of Nose and glass, which opens on the words.
const (
	wordsView   = "words"
	wordView    = "word"
	glassesView = "glasses"
	tearsView   = "tears"
)

func (b *Book) nose(at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.words(firstGroup)
	case wordsView:
		return b.words(at.ID)
	case wordView:
		return b.word(at.ID)
	case glassesView:
		return b.glasses(), true
	case tearsView:
		return b.tears(), true
	}
	return leaves.Leaf{}, false
}

const ours = "Outlines of ours, not to one scale and of no one maker's glass. Yellow stands for the drink."

// glasses are the shapes a whisky is drunk from (FR-069).
func (b *Book) glasses() leaves.Leaf {
	cards := []leaves.Card{
		{Name: "Nosing glass", Under: []string{"wide below, narrow above"}, Draw: drawnGlass("glencairn"), Act: b.pages.Act("subject/glencairn")},
		{Name: "Copita", Under: []string{"a tulip on a stem"}, Draw: drawnGlass("copita"), Act: b.pages.Act("subject/copita")},
		{Name: "Tumbler", Under: []string{"short and wide"}, Draw: drawnGlass("tumbler"), Act: b.pages.Act("subject/tumbler")},
		{Name: "Snifter", Under: []string{"a bowl for the hand"}, Draw: drawnGlass("snifter"), Act: b.pages.Act("subject/snifter")},
		{Name: "Highball", Under: []string{"tall, for a long drink"}, Draw: drawnGlass("highball"), Act: b.pages.Act("subject/highball")},
		{Name: "Shot glass", Under: []string{"small and thick"}, Draw: drawnGlass("shot"), Act: b.pages.Act("subject/shot")},
		{Name: "Quaich", Under: []string{"a cup with two handles"}, Draw: drawnQuaich, Act: b.pages.Act("subject/quaich")},
		{Name: "Julep cup", Under: []string{"silver"}, Picture: b.pages.Face(b.one(custom, "julep")), Act: b.pages.Act("custom/julep")},
	}
	page := func(across int) []leaves.Block {
		return []leaves.Block{leaves.Grid{Cards: cards, Across: across, Low: 280}, leaves.Say{Words: b.tell("subject/glencairn", "subject/copita")}, leaves.Note{Words: ours}}
	}
	return leaves.Leaf{
		Title: "Glasses", Kind: compendium.Schematic, Credit: "Words: " + wiki + ". " + eachOwn, Middle: back(Nose),
		Wide: []leaves.Column{{Share: 1, Blocks: page(4)}}, Tall: page(2),
		Foot: []leaves.Button{b.leads("Tears on the glass", "page/tears"), b.leads("The quaich", "custom/quaich"), b.leads("Water in the glass", "page/mixing")},
	}
}

// weeping is a glass with drops running down its inside: what is seen, not why.
func weeping(r leaves.Room) []leaves.Mark {
	const drops, edge, rim = 7, 3, 20 // rim is what the curve of the mouth stands up
	out := glassIn("copita", 0, rim, r.W, r.H-rim)
	s := min(r.H-rim, r.W*1.2)
	top := rim + (r.H-rim-s)/2
	for i := range drops {
		f := float64(i-drops/2) / drops
		x := r.W/2 + f*s*.36
		foot := top + s*(.17+.07*float64(i*3%drops)/drops)
		out = append(out, leaves.Line(x, top+s*.07, x, foot, edge, ""), leaves.Disc{X: x, Y: foot, R: s * .013, Fill: leaves.Fill{Hue: leaves.Cyan}, Edge: edge})
	}
	return out
}

// tears are the drops on the inside of a glass (FR-069).
func (b *Book) tears() leaves.Leaf {
	refs := []told.Ref{"subject/tears", "subject/marangoni"}
	return beside(leaves.Leaf{Title: "Tears on the glass", Kind: compendium.Schematic, Credit: "Words: " + wiki + ". " + drawn, Middle: way("Glasses", Nose, glassesView, "")}, 1,
		[]leaves.Block{leaves.Draw{What: weeping, Low: 560, Weight: 1, Most: 900}, leaves.Key{Rows: []leaves.Keyed{{Fill: leaves.Fill{Hue: leaves.Cyan}, Words: "a drop that runs back"}, {Fill: washFill, Words: "the drink"}}, Across: 2}},
		append([]leaves.Block{leaves.Told{Parts: [][2]string{{"Tears of wine", strings.Join(b.tell(refs[0]), " ")}, {"Marangoni effect", strings.Join(b.tell(refs[1]), " ")}}}, leaves.Note{Words: "A sketch: how many drops there are and how large they grow is not measured here."}}, b.pages.See("Read on", append(refs, "subject/coffee-ring")...)...))
}
