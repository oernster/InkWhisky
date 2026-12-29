package application

import (
	"slices"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"
)

// The views of Kinds and laws.
const (
	kindView     = "kind"
	lawView      = "law"
	lawsView     = "laws"
	fiveView     = "five"
	americanView = "american"
	askView      = "ask"
)

const (
	read       = "Read on 29 December 2026; not legal advice."
	lawsCredit = "Laws. Britain: " + ogl + ". Ireland, Australia: CC BY 4.0. Others: facts only."
)

func (b *Book) kinds(at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.everyKind(), true
	case kindView:
		return b.kind(at.ID)
	case lawView:
		return b.law(at.ID)
	case lawsView:
		return b.lawsSide(), true
	case fiveView:
		return b.five(), true
	case americanView:
		return b.american(), true
	case askView:
		return b.ask(at.ID)
	}
	return leaves.Leaf{}, false
}

// kindGroups are the groups of the kinds in the order of the page.
var kindGroups = []string{"By what is in it", "On the label", "By country"}

// everyKind are the kinds in their groups (FR-060).
func (b *Book) everyKind() leaves.Leaf {
	group := func(name string, across, low, most int) []leaves.Block {
		of := b.Almanac.Group(kind, name)
		rows := leaves.Items{Across: across, Low: low, Most: most, Lines: 1}
		for _, t := range of {
			rows.Rows = append(rows.Rows, leaves.Item{Name: t.Name, Act: b.pages.Act(told.Ref(kind + "/" + t.ID))})
		}
		return []leaves.Block{bar(name, figure(len(of))), rows}
	}
	out := leaves.Leaf{
		Title: subjects[Kinds-1], Kind: compendium.Sourced, Credit: "Words: " + wiki + ".",
		Foot: []leaves.Button{way("Laws side by side", Kinds, lawsView, ""), way("The five of Scotland", Kinds, fiveView, ""), way("Share of grain", Kinds, americanView, ""), b.leads("Whisky or whiskey", "subject/whisky")},
	}
	out.Wide = []leaves.Column{
		{Share: 1, Blocks: group(kindGroups[0], 1, 90, 104)}, {Share: 1, Blocks: append(group(kindGroups[1], 1, 90, 104), leaves.Say{Words: b.tell("subject/whisky")})}, {Share: 1.3, Blocks: group(kindGroups[2], 2, 90, 104)},
	}
	for _, name := range kindGroups {
		out.Tall = append(out.Tall, group(name, 3, 90, 104)...)
	}
	return out
}

// lawOf is the law that a kind has its rule from.
var lawOf = map[string]told.Ref{
	"scotch": "law/scotch", "malt": "page/five", "single-malt": "page/five", "blended-malt": "page/five", "grain": "page/five", "blended-scotch": "page/five", "irish": "law/irish", "pot-still": "law/irish", "bourbon": "law/us", "tennessee": "law/us", "rye": "law/us",
	"corn": "law/us", "wheat": "law/us", "straight": "law/us", "bonded": "law/us", "rye-malt": "law/us", "canadian": "law/canada", "indian": "law/india", "english": "law/english", "welsh": "law/welsh", "australian": "law/australia", "taiwanese": "law/taiwan",
}

// heap is a heap of grain on a foot.
func heap(x, foot, w float64, fill leaves.Fill) leaves.Mark {
	return compendium.Area(compendium.Curve([][2]float64{{x - w/2, foot}, {x - w*.3, foot - w*.1}, {x - w*.16, foot - w*.42}, {x, foot - w*.42}}, [][2]float64{{x, foot - w*.42}, {x + w*.16, foot - w*.42}, {x + w*.3, foot - w*.1}, {x + w/2, foot}}), fill, 6)
}

// mixed is what a pot still whiskey is made of (FR-061).
func mixed(r leaves.Room) (out []leaves.Mark) {
	const under, px, line = 100, 36, 40
	foot, u := r.H-under, r.W/100
	word := func(x float64, lines ...string) {
		for i, w := range lines {
			out = append(out, leaves.Text{Words: w, X: x, Y: foot + 48 + line*float64(i), Px: px, Looks: leaves.Bold, Anchor: leaves.Middle})
		}
	}
	out = append(out, heap(13*u, foot, 21*u, leaves.Fill{Hue: leaves.Yellow, Pattern: "dots"}), heap(37*u, foot, 21*u, leaves.Fill{Hue: leaves.Green, Pattern: "up"}), leaves.Text{Words: "+", X: 25 * u, Y: foot - 5*u, Px: 70, Looks: leaves.Bold, Anchor: leaves.Middle})
	word(13*u, "malted", "barley")
	word(37*u, "unmalted", "barley")
	word(80*u, "one distillery")
	out = append(out, compendium.Arrow([][2]float64{{50 * u, foot - 5*u}, {59 * u, foot - 5*u}}, 9)...)
	return append(out, leaves.Shifted(stillSign(leaves.Room{W: 40 * u, H: foot, Width: r.Width}), 60*u, 0)...)
}

func (b *Book) kind(id string) (leaves.Leaf, bool) {
	return b.thing(kind, id, b.all(kind), func(t *almanac.Thing, p *compendium.Page) {
		p.Beside = compendium.Refs(kind, b.Almanac.Group(kind, t.Group))
		if id == "pot-still" {
			p.First, p.Credit = []leaves.Block{leaves.Draw{What: mixed, Low: 340, Weight: 1, Most: 560}}, drawn
		}
		if ref, has := lawOf[id]; has {
			p.Foot = append(p.Foot, b.leads("The law", ref))
		}
		p.Foot = append(p.Foot, way("Laws side by side", Kinds, lawsView, ""))
	})
}

// law is the page of one: what it says, in its own words where they may be shown (FR-061).
func (b *Book) law(id string) (leaves.Leaf, bool) {
	return b.thing(law, id, b.all(law), func(_ *almanac.Thing, p *compendium.Page) {
		p.More = append(p.More, leaves.Note{Words: "As much of its own words as fits. " + read})
		if i := slices.IndexFunc(b.Laws, func(l Least) bool { return l.Law == id }); i >= 0 {
			p.Foot = append(p.Foot, way("Side by side", Kinds, lawsView, ""))
		}
		if id == "scotch" {
			p.Foot = append(p.Foot, way("The five of Scotland", Kinds, fiveView, ""), way("Regions and line", World, scotlandView, ""))
		}
	})
}

// rowsOfLaw has a cask for every year that each law asks for (FR-062).
func (b *Book) rowsOfLaw(wide bool) leaves.Draw {
	const head, px, small, ball, apart, drop = 60, 36, 32, 27, 62, 13
	most := 124
	at := []float64{.35, .60, .99}
	if wide {
		most, at = 104, []float64{.27, .47, .75}
	}
	return leaves.Draw{Low: head + 90*len(b.Laws), Most: head + most*len(b.Laws), Weight: 1, What: func(r leaves.Room) (out []leaves.Mark) {
		for i, h := range []string{"Land", "Least years", "In what", "Largest cask"} {
			t := leaves.Text{Words: h, Y: 36, Px: 34, Looks: leaves.Bold}
			if i > 0 {
				t.X = at[i-1] * r.W
			}
			if i == 3 {
				t.Anchor = leaves.End
			}
			out = append(out, t)
		}
		out = append(out, leaves.Line(0, 54, r.W, 54, 4, ""))
		h := (r.H - head) / float64(len(b.Laws))
		for i, l := range b.Laws {
			y := head + h*float64(i)
			mid, room := y+h/2, at[0]*r.W-20
			name := leaves.Text{Words: l.Land, Y: mid + drop, Px: px + 2, Looks: leaves.Bold, Room: room, Least: 30}
			more := leaves.Text{Words: l.More, X: r.W, Y: mid + drop, Px: small, Looks: leaves.Slanted, Anchor: leaves.End, Room: r.W * (1 - at[2]), Least: 30}
			if !wide {
				if l.More != "" {
					name.Y = mid - 6
				}
				more = leaves.Text{Words: l.More, Y: mid + 34, Px: small, Looks: leaves.Slanted, Room: room, Least: 30}
			}
			out = append(out, name, more)
			x, years := at[0]*r.W, "none"
			for k := range l.Years {
				out = append(out, lying(x+ball+3+apart*float64(k), mid, ball, rackFill)...)
			}
			if l.Years > 0 {
				years, x = figure(l.Years), x+apart*float64(l.Years)+12
			}
			largest := "not said"
			if l.Most > 0 {
				largest = figure(l.Most) + " L"
			}
			out = append(out, leaves.Text{Words: years, X: x, Y: mid + drop, Px: 40, Looks: leaves.Bold}, leaves.Text{Words: l.Wood, X: at[1] * r.W, Y: mid + drop, Px: px, Room: (at[2]-at[1])*r.W - 150, Least: 30},
				leaves.Text{Words: largest, X: at[2] * r.W, Y: mid + drop, Px: px, Anchor: leaves.End}, leaves.Line(0, y+h, r.W, y+h, 2, leaves.Grey), leaves.Tap{Y: y, W: r.W, H: h, Act: b.pages.Act(told.Ref(law + "/" + l.Law))})
		}
		return out
	}}
}

// questions are buttons to what else the laws ask.
func (b *Book) questions(but string) (out []leaves.Button) {
	for _, a := range b.Asks {
		if a.ID != but {
			out = append(out, way(a.Name, Kinds, askView, a.ID))
		}
	}
	return out
}

func (b *Book) lawsSide() leaves.Leaf {
	note := leaves.Note{Words: read + " Japan has a standard of its makers instead of a law, so it is not in the rows."}
	of := b.tell("kind/japanese")
	say := leaves.Say{Words: of[len(of)-1:]}
	return leaves.Leaf{
		Title: "Laws side by side", Kind: compendium.Sourced, Credit: lawsCredit + " Words: " + wiki + ".", Middle: back(Kinds), Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{b.rowsOfLaw(true), say, note}}}, Tall: []leaves.Block{b.rowsOfLaw(false), say, note},
		Foot: b.questions(""),
	}
}

// ask is what each law answers to one question (FR-062).
func (b *Book) ask(id string) (leaves.Leaf, bool) {
	i := slices.IndexFunc(b.Asks, func(a Ask) bool { return a.ID == id })
	if i < 0 {
		return leaves.Leaf{}, false
	}
	a := b.Asks[i]
	table := leaves.Table{Heads: a.Heads, Rows: a.Rows, Px: 36, Low: 92, Most: 130}
	for range a.Heads {
		table.Shares = append(table.Shares, 1)
	}
	table.Shares[len(table.Shares)-1] = 1.8
	for _, l := range a.Laws {
		act := leaves.Act{}
		if l != "" {
			act = b.pages.Act(told.Ref(law + "/" + l))
		}
		table.Acts = append(table.Acts, act)
	}
	return both(leaves.Leaf{Title: a.Name + ", by law", Kind: compendium.Sourced, Credit: lawsCredit, Middle: way("Side by side", Kinds, lawsView, ""), Foot: b.questions(id)},
		table, leaves.Note{Words: read + " In our words; a law's own page has more of it."}), true
}
