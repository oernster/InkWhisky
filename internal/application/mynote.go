package application

import (
	"math"
	"slices"
	"strings"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/domain/told"
)

// usualGlass is the outline that stands for a glass that is not written down.
const usualGlass = "glencairn"

// glassed are the glasses a note may name, each with its outline and its page; one with no outline is not drawn.
var glassed = []struct{ name, outline, page string }{
	{"Nosing glass", usualGlass, "glencairn"}, {"Copita", "copita", "copita"}, {"Tumbler", "tumbler", "tumbler"}, {"Snifter", "snifter", "snifter"},
	{"Highball", "highball", "highball"}, {"Shot glass", "shot", "shot"}, {"Quaich", "quaich", "quaich"}, {"Another", "", ""},
}

func glassNames() (out []string) {
	for _, g := range glassed {
		out = append(out, g.name)
	}
	return out
}

// outlineOf is the outline of the glass that a note names; false where none can be drawn.
func outlineOf(e record.Entry) (string, bool) {
	for _, g := range glassed {
		if g.name == e.Facts[inGlass] && g.outline != "" {
			return g.outline, true
		}
	}
	return "", false
}

// itsGlass is the glass of a note as it stands in a box: dashed and empty where no note says which it was.
func itsGlass(e record.Entry) func(x, y, w, h float64) []leaves.Mark {
	name, known := outlineOf(e)
	return func(x, y, w, h float64) []leaves.Mark {
		switch {
		case !known:
			return dashedGlass(x, y, w, h)
		case name == "quaich":
			const across = 1.1 // its two ears and some air, by its height
			high := min(h, w/across)
			return leaves.Shifted(drawnQuaich(leaves.Room{W: w, H: high}), x, y+(h-high)/2)
		}
		return glassIn(name, x, y, w, h)
	}
}

// dashedGlass is the outline of a glass nobody named.
func dashedGlass(x, y, w, h float64) []leaves.Mark {
	const wide, edge = 1.2, 5
	s, cx := min(h, w*wide), x+w/2
	top := y + (h-s)/2
	var side, other [][2]float64
	for _, p := range smooth(outlined[usualGlass].sides) {
		side, other = append(side, [2]float64{cx - p[1]*s, top + p[0]*s}), append(other, [2]float64{cx + p[1]*s, top + p[0]*s})
	}
	slices.Reverse(other)
	return []leaves.Mark{leaves.Poly{At: append(side, other...), Edge: edge, Dash: [2]float64{16, 12}}}
}

// noteFoot are the ways between the pages of one note, all save the one that shows.
func (b *Book) noteFoot(e record.Entry, here string) (out []leaves.Button) {
	for _, of := range [][2]string{{"By hand", MyNote}, {"Its facts", FactsView}, {"Its words", NosedView}} {
		if of[1] != here {
			out = append(out, b.goes(of[0], of[1], e.No, ""))
		}
	}
	return out
}

// ofDay begins the credit of a page about a note, so that it is plain which one it is of.
func ofDay(e record.Entry) string { return "Your note of " + record.Said(e) + ". " }

// leafOf is a page of a note whose arrows go to the same page of the ones beside it.
func (b *Book) leafOf(e record.Entry, title, view string, foot ...leaves.Button) leaves.Leaf {
	out := b.mine.Of(e, title, foot...)
	for _, to := range []*leaves.Act{&out.Before, &out.After} {
		if to.Does() {
			to.Link.View = view
		}
	}
	if view != MyNote {
		out.Credit = ofDay(e) + out.Credit
	}
	return out
}

// note is the page a note opens on: its name and what it was like, all by hand (FR-095).
func (b *Book) note(e record.Entry) leaves.Leaf {
	const nameLow, nameMost, low, tallLow, most = 190, 230, 300, 230, 620
	pens := func(low int, of ...record.Field) (out []leaves.Block) {
		for _, f := range of {
			out = append(out, b.mine.Pen(e, f, low, most))
		}
		return out
	}
	name := []leaves.Block{b.mine.Pen(e, itsName, nameLow, nameMost)}
	half, stars := len(senses)/2, []leaves.Block{b.mine.Rating(e)}
	out := b.leafOf(e, "A note", MyNote, append(b.noteFoot(e, MyNote), b.mine.Deleting(e)...)...)
	out.Wide = []leaves.Column{{Share: 1, Blocks: flat(name, pens(low, senses[:half]...))}, {Share: 1, Blocks: flat(pens(low, senses[half:]...), stars)}}
	out.Tall = flat(name, pens(tallLow, senses...), stars)
	return out
}

// facts are what a note says that is no handwriting: lines to tap beside the glass with its water (FR-095).
func (b *Book) facts(e record.Entry) leaves.Leaf {
	const low, lineLow, lineMost = 320, 84, 130
	sort := b.mine.SortOf(MyNote)
	out := b.leafOf(e, "Its facts", FactsView, append(b.noteFoot(e, FactsView), b.mine.Deleting(e)...)...)
	left := []leaves.Block{b.headed(e, ""), leaves.Lines{Title: "Tap a line to change it", Rows: b.mine.Asked(e, sort.Some(house, alcohol, onDay, inGlass, water)...), Low: lineLow, Most: lineMost}}
	if d := b.houseOf(e); d != nil {
		left = append(left, b.inShort(d)...)
		out.Credit = ofDay(e) + b.whose(d, false)
	}
	refs := []told.Ref{"page/glasses"}
	if w := e.Facts[water]; w != "" && w != noWater {
		refs = append(refs, "page/mixing")
	}
	for _, g := range glassed {
		if g.name == e.Facts[inGlass] && g.page != "" {
			refs = append([]told.Ref{told.Ref("subject/" + g.page)}, refs...)
		}
	}
	right := append([]leaves.Block{bar("The glass", ""), leaves.Draw{What: withWater(e), Low: low, Weight: 1}, says(glassSaid(e))}, b.pages.See("", refs...)...)
	return beside(out, 1, left, right)
}

// glassSaid is the glass and its water in a sentence.
func glassSaid(e record.Entry) string {
	name, went := e.Facts[inGlass], e.Facts[water]
	first := "Yours: " + strings.ToLower(name)
	switch name {
	case "":
		first = "Which glass it was is not written down"
	case "Another":
		first = "Another glass than those drawn here"
	}
	switch went {
	case "":
		return first + ". Water is not written down."
	case noWater:
		return first + ", no water."
	case onIce:
		return first + ", with ice."
	case asMuch:
		return first + ", with as much water as whisky."
	}
	return first + ", with " + strings.ToLower(went) + " of water."
}

// fallen is how many drops are drawn over a glass for the water that went in: a sign, not a measure.
var fallen = map[string]int{drops: 3, splash: 6, asMuch: 10}

// withWater is the glass of a note with the water that went into it over it.
func withWater(e record.Entry) leaves.Drawing {
	glass := itsGlass(e)
	return func(r leaves.Room) []leaves.Mark {
		const up, across, part, edge = .3, 5, .3, 5
		n, ice := fallen[e.Facts[water]], e.Facts[water] == onIce
		if n == 0 && !ice {
			return glass(0, r.H*part/across, r.W, r.H*(1-part/across))
		}
		out := glass(0, r.H*up, r.W, r.H*(1-up))
		high := r.H * up
		if ice {
			side := high * .55
			for i := range 2 {
				x := r.W/2 + (float64(i)*1.3-1.15)*side
				out = append(out, leaves.Box(x, high*.2, side, side, leaves.Fill{Hue: leaves.Cyan}, edge), leaves.Line(x+side*.25, high*.2+side*.65, x+side*.65, high*.2+side*.25, edge, leaves.White))
			}
			return out
		}
		tall := high * part
		for i := range n {
			row := min(across, n-i/across*across)
			x := r.W/2 + (float64(i%across)-float64(row-1)/2)*tall
			out = append(out, dropOf(x, high*.05+float64(i/across)*tall*1.35+float64(i%2)*tall*.35, tall, edge))
		}
		return out
	}
}

// dropOf is a drop of water that falls, its point up.
func dropOf(x, y, tall, edge float64) leaves.Poly {
	const steps, wide = 40, .38
	at := make([][2]float64, 0, steps+1)
	for i := range steps + 1 {
		a := 2 * math.Pi * float64(i) / steps
		at = append(at, [2]float64{x + wide*tall*math.Sin(a)*math.Pow(math.Sin(a/2), 1.5), y + tall*(1-math.Cos(a))/2})
	}
	fill := leaves.Fill{Hue: leaves.Cyan}
	return leaves.Poly{At: at, Fill: &fill, Edge: edge}
}

// wordOf is a word of the app's own by its name; nil for one it does not have.
func (b *Book) wordOf(name string) *almanac.Thing {
	all := b.all(word)
	if i := slices.IndexFunc(all, func(t *almanac.Thing) bool { return t.Name == name }); i >= 0 {
		return all[i]
	}
	return nil
}

// chosenWords are the words of a note as they stand over its glass; loud says which stand out.
func (b *Book) chosenWords(e record.Entry, loud func(string) bool) (out []lifted) {
	for _, name := range e.Marks {
		one := lifted{name: name, loud: loud != nil && loud(name)}
		if t := b.wordOf(name); t != nil {
			one.act = b.pages.Act(told.Ref(word + "/" + t.ID))
		}
		out = append(out, one)
	}
	return out
}

// nosed are the words chosen for a note, drawn as the app draws its own, with the reader's own beside them.
func (b *Book) nosed(e record.Entry) leaves.Leaf {
	const low, tallest, penLow, penMost, tallPen = 560, 640, 420, 860, 300
	own := b.field(MyNote, ownWords)
	name := []leaves.Block{b.headed(e, "")}
	choose := b.goes("Choose words", ChooseView, e.No, "")
	out := b.leafOf(e, "Its words", NosedView, append(b.noteFoot(e, NosedView), choose)...)
	tell := "None is chosen yet. InkWhisky has a list to choose from; words of your own need no list."
	if len(e.Marks) > 0 {
		tell = "A tap on a word opens what InkWhisky says of it."
	}
	drawing := []leaves.Block{bar("Chosen from InkWhisky's list", ""), leaves.Draw{What: over(itsGlass(e), tallest, b.chosenWords(e, nil)), Low: low, Weight: 2}}
	tells := []leaves.Block{says(tell)}
	if _, known := outlineOf(e); !known {
		tells = append(tells, says("The dashed glass only stands for one: yours is not written down."))
	}
	out.Wide = []leaves.Column{{Share: 1.25, Blocks: drawing}, {Share: 1, Blocks: flat(name, []leaves.Block{b.mine.Pen(e, own, penLow, penMost)}, tells)}}
	out.Tall = flat(name, drawing, tells, []leaves.Block{b.mine.Pen(e, own, tallPen, penMost)})
	return out
}

// choose is the page the words of a note are chosen on, group by group (FR-095).
func (b *Book) choose(e record.Entry, group string) (leaves.Leaf, bool) {
	const low, most, tallMost, wordLow, wordMost = 84, 124, 100, 90, 124
	if group == "" {
		group = firstGroup
	}
	of := b.Almanac.Group(word, group)
	if len(of) == 0 {
		return leaves.Leaf{}, false
	}
	here := b.mine.Link(ChooseView, e.No, group)
	groups := leaves.Choices{Across: 2, Low: low, Most: most}
	for _, g := range b.groups() {
		n := 0
		for _, t := range b.Almanac.Group(word, g.Name) {
			if slices.Contains(e.Marks, t.Name) {
				n++
			}
		}
		one := b.among(g.Name, ChooseView, e.No, g.Name, g.Name == group)
		if n > 0 {
			one.Label += ": " + figure(n)
		}
		groups.Of = append(groups.Of, one)
	}
	words := leaves.Choices{Across: 2, Low: wordLow, Most: wordMost}
	for _, t := range of {
		words.Of = append(words.Of, leaves.Button{Label: t.Name, On: slices.Contains(e.Marks, t.Name), Act: b.changes(e, here, func(now record.Entry) record.Entry { return now.Marked(t.Name) })})
	}
	foot := []leaves.Button{b.goes("Done", NosedView, e.No, "")}
	so := "None is chosen yet."
	if len(e.Marks) > 0 {
		so = "Chosen: " + leaves.Joined(e.Marks) + "."
		foot = append([]leaves.Button{{Label: "Clear them all", Act: b.changes(e, here, func(now record.Entry) record.Entry {
			now.Marks = nil
			return now
		})}}, foot...)
	}
	out := b.mine.Leaf("Choose words", ofDay(e)+"The list and its groups are InkWhisky's own.", b.goes("The note", MyNote, e.No, ""), foot...)
	left := []leaves.Block{bar("Groups", ""), groups, leaves.Note{Words: "A number says how many are chosen in a group."}}
	right := []leaves.Block{bar(group, "tap to choose or to take back"), words, says(so)}
	out.Wide = []leaves.Column{{Share: 1, Blocks: left}, {Share: 1, Blocks: right}}
	groups.Most = tallMost
	out.Tall = flat([]leaves.Block{left[0], groups, left[2]}, right)
	return out, true
}
