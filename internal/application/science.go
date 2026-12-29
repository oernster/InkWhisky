package application

import (
	"math"
	"slices"
	"strings"
	"unicode/utf8"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"

	"inkwhisky/internal/domain/strength"
	"inkwhisky/internal/domain/trade"
)

// The views of Science.
const (
	subjectView   = "subject"
	subjectsView  = "subjects"
	groupView     = "group"
	moleculeView  = "molecule"
	moleculesView = "molecules"
	studyView     = "study"
	studiesView   = "studies"
	TableView     = "table"
	mixingView    = "mixing"
	dangerView    = "danger"
)

func (b *Book) science(at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.sciences(), true
	case subjectView:
		return b.subject(at.ID)
	case subjectsView:
		all := b.all(subject)
		slices.SortFunc(all, func(a, b *almanac.Thing) int {
			return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
		})
		return b.list("Subjects by name", subject, all, at.From), true
	case groupView:
		return b.group(at.ID, at.From)
	case moleculeView:
		return b.molecule(at.ID)
	case moleculesView:
		return b.moleculeList(at.From), true
	case studyView:
		return b.study(at.ID)
	case studiesView:
		return b.list("Studies", study, b.all(study), at.From), true
	case TableView:
		return b.figures(at.ID, at.From)
	case mixingView:
		return b.mixing(), true
	case dangerView:
		return both(leaves.Leaf{Title: "Two warnings", Kind: compendium.Sourced, Credit: "Each warning is in the words of the authority it names.", Middle: back(Science)},
			append(b.pages.Warned("home-distilling", "methanol"), b.pages.See("", "subject/methanol", "subject/moonshine", "kind/moonshine")...)...), true
	}
	return leaves.Leaf{}, false
}

// list is a page of things as rows.
func (b *Book) list(title, sort string, of []*almanac.Thing, from int) leaves.Leaf {
	return compendium.List{Title: title, Credit: "Each page names its sources.", Rows: b.pages.Rows(sort, of), Middle: back(Science)}.Leaf(from)
}

// twoGlasses are two glasses poured into one, the sign for spirit and water.
func twoGlasses(r leaves.Room) (out []leaves.Mark) {
	w := r.W / 5
	for i, g := range []struct {
		fill leaves.Fill
		full float64
	}{{maltFill, .5}, {leaves.Fill{Hue: leaves.Cyan, Pattern: "level"}, .5}, {leaves.Fill{Hue: leaves.Green, Pattern: "up"}, .93}} {
		x := w * (.2 + 1.7*float64(i))
		out = append(out, leaves.Box(x, r.H*(1-.8*g.full), w, r.H*.8*g.full-4, g.fill, 3), leaves.Poly{At: [][2]float64{{x, r.H * .15}, {x, r.H - 4}, {x + w, r.H - 4}, {x + w, r.H * .15}}, Edge: 6})
		if i < 2 {
			out = append(out, leaves.Text{Words: []string{"+", "="}[i], X: x + w*1.35, Y: r.H * .65, Px: 60, Looks: leaves.Bold, Anchor: leaves.Middle})
		}
	}
	return out
}

// subjectGroups are the groups of the subjects with how many each has, in the order of the data.
func (b *Book) subjectGroups() (out []trade.Counted) {
	for _, t := range b.all(subject) {
		if i := slices.IndexFunc(out, func(c trade.Counted) bool { return c.Name == t.Group }); i >= 0 {
			out[i].N++
		} else {
			out = append(out, trade.Counted{Name: t.Group, N: 1})
		}
	}
	return out
}

// sciences is what the subject opens on (FR-070).
func (b *Book) sciences() leaves.Leaf {
	groups := b.subjectGroups()
	rows := leaves.Items{Across: 2, Low: 90, Most: 118}
	for _, g := range groups {
		of := b.Almanac.Group(subject, g.Name)
		rows.Rows = append(rows.Rows, leaves.Item{Name: g.Name, Under: of[0].Name + ", " + of[1].Name, End: figure(g.N), Act: leaves.To(leaves.At(Science, groupView, g.Name))})
	}
	cards := leaves.Grid{Across: 2, Low: 290, Px: 40, Cards: []leaves.Card{
		{Name: "Two make less than two", Under: []string{"spirit and water"}, Draw: twoGlasses, Act: b.pages.Act("page/mixing")}, {Name: "Whisky lactone", Under: []string{"an oak molecule"}, Draw: b.shape(cisLactone), Act: b.pages.Act("molecule/" + cisLactone)},
		{Name: "Black walls", Under: []string{"what lives by the vapour"}, Picture: b.face("subject/baudoinia"), Act: b.pages.Act("page/walls")}, {Name: "Peat", Under: []string{"cut, dried and burned"}, Picture: b.face("subject/peat"), Act: b.pages.Act("subject/peat")},
	}}
	return beside(leaves.Leaf{
		Title: subjects[Science-1], Kind: compendium.Sourced, Credit: "Words: " + wiki + ". " + eachOwn,
		Foot: []leaves.Button{way("By name", Science, subjectsView, ""), way("Molecules", Science, moleculesView, ""), way("The studies", Science, studiesView, ""), way("Two warnings", Science, dangerView, "")},
	}, .75, []leaves.Block{cards}, []leaves.Block{bar(b.many(subject, "subjects"), count(len(groups), "groups")), rows})
}

func (b *Book) group(name string, from int) (leaves.Leaf, bool) {
	of := b.Almanac.Group(subject, name)
	if len(of) == 0 {
		return leaves.Leaf{}, false
	}
	return b.list(name, subject, of, from), true
}

// subject is the page of one; that of a grain has its harvest as well.
func (b *Book) subject(id string) (leaves.Leaf, bool) {
	t := b.one(subject, id)
	if t == nil {
		return leaves.Leaf{}, false
	}
	list := b.Almanac.Group(subject, t.Group)
	group := leaves.Button{Label: "Group", Act: leaves.To(leaves.At(Science, groupView, t.Group))}
	if grown := b.harvested(id); len(grown) > 0 {
		i := slices.IndexFunc(b.Crops, func(c Crop) bool { return c.Grain == id })
		compare := leaves.Button{Label: "Compare", Act: leaves.To(leaves.At(Grain, cropsView, ""), leaves.Preset{Dial: oneDial, To: i}, leaves.Preset{Dial: otherDial, To: (i + 1) % len(b.Crops)})}
		out := leaves.Leaf{Title: t.Name, Kind: compendium.Sourced, Credit: b.pages.Credit(t.Words, t.Photographs[:min(1, len(t.Photographs))]...) + " Harvest: " + fao + ".", Middle: group, Foot: []leaves.Button{compare}}
		return b.own(subject, t, list, b.laid(t, out, grown, nil)), true
	}
	return b.thing(subject, id, list, func(t *almanac.Thing, p *compendium.Page) {
		p.Facts = [][2]string{{"Group", t.Group}}
		p.Back = group
		if id == "methanol" || id == "moonshine" {
			p.First = b.pages.Warned("home-distilling")
		}
	})
}

// cited is whose a study is.
func (b *Book) cited(id string) string {
	f := b.one(study, id).Facts[0]
	return "Figures: " + f.From.Name + ", " + f.From.Licence + "."
}

// tablesOf are the tables of a study.
func (b *Book) tablesOf(id string) (out []Table) {
	for _, t := range b.Tables {
		if t.Study == id {
			out = append(out, t)
		}
	}
	return out
}

// study is the page of a paper: where it stood and what of it is held here (FR-074).
func (b *Book) study(id string) (leaves.Leaf, bool) {
	return b.thing(study, id, b.all(study), func(_ *almanac.Thing, p *compendium.Page) {
		of := b.tablesOf(id)
		if len(of) == 0 {
			p.More = append(p.More, says("None of its figures are shown here; its words are used where a page names it."))
			return
		}
		rows := leaves.Items{Low: 90, Most: 110}
		for _, t := range of {
			rows.Rows = append(rows.Rows, leaves.Item{Name: t.Title, Under: count(len(t.Rows), "rows"), Act: leaves.To(leaves.At(Science, TableView, t.ID))})
		}
		p.More = append(p.More, bar("What of it is here", figure(len(of))), rows)
		p.See = append(p.See, shown[id]...)
	})
}

// shown are the pages that draw the figures of a study.
var shown = map[string][]told.Ref{
	"crampton1908": {"page/years", "page/left"}, "circ19": {"page/mixing", "page/dilute"}, "volumeloss2019": {"page/angels", "page/loss"}, "oak2023": {"page/oakchem"}, "vle2026": {"subject/vle", "subject/azeotrope"},
	"dudley1908": {"subject/lincoln"}, "toast2015": {"subject/toasting"}, "oxygen2021": {"subject/oxygen"}, "grains2024": {"page/grains"}, "sherry2025": {"subject/sherry-cask"}, "potale2022": {"subject/draff"}, "wood_review2023": {"page/nose"}, "wall2018": {"subject/cellulose"},
}

// longest is the most letters of a word that stands in a column of a table.
func longest(t Table, column int) (most int) {
	said := []string{t.Heads[column]}
	for _, r := range t.Rows {
		said = append(said, r[column])
	}
	for _, s := range said {
		for _, one := range strings.Fields(s) {
			most = max(most, utf8.RuneCountInString(one))
		}
	}
	return most
}

// figures are a table of a study, as many rows to a page as fit (FR-074).
const leastHead = 6 // letters a column of figures has room for at the least

func (b *Book) figures(id string, from int) (leaves.Leaf, bool) {
	i := slices.IndexFunc(b.Tables, func(t Table) bool { return t.ID == id })
	if i < 0 {
		return leaves.Leaf{}, false
	}
	t := b.Tables[i]
	wide, tall := 11, 18
	if strings.Contains(t.Rows[0][len(t.Rows[0])-2], "(") { // a spread stands under each figure
		wide, tall = 8, 13
	}
	page := func(each int) []leaves.Block {
		of := leaves.PartOf(len(t.Rows), each, from)
		shares := t.Shares
		if len(shares) == 0 {
			for range t.Heads {
				shares = append(shares, float64(max(leastHead, longest(t, len(shares)))))
			}
		}
		out := []leaves.Block{leaves.Name{Name: b.one(study, t.Study).Name, Under: b.one(study, t.Study).Under, Px: 44}, leaves.Table{Heads: t.Heads, Rows: t.Rows[of.From:of.To], Shares: shares, Px: 34, Low: 58, Most: 86}}
		if t.Note != "" {
			out = append(out, leaves.Note{Words: t.Note})
		}
		return out
	}
	out := leaves.Leaf{
		Title: t.Title, Kind: compendium.Measured, Credit: b.cited(t.Study), Middle: b.leads("The study", told.Ref(study+"/"+t.Study)), Listing: leaves.Listing{Rows: len(t.Rows), Wide: wide, Tall: tall},
		Wide: []leaves.Column{{Share: 1, Blocks: page(wide)}}, Tall: page(tall),
	}
	if of := b.tablesOf(t.Study); len(of) > 1 {
		k := slices.IndexFunc(of, func(o Table) bool { return o.ID == id })
		out.Foot = []leaves.Button{way("Next: "+of[(k+1)%len(of)].Title, Science, TableView, of[(k+1)%len(of)].ID)}
	}
	return out, true
}

const (
	circular = "Densities: Bureau of Standards, Circular 19, 1924, public domain."
	half     = 50.0
)

// densities are those of the circular.
func (b *Book) densities() strength.Densities { return b.Sets.Density }

// makes is what so many millilitres of ethanol come to with water up to a hundred.
func (b *Book) makes(ethanol float64) float64 {
	v, err := b.densities().Together(ethanol, whole-ethanol)
	if err != nil { // the table is whole: packed's own check has it so
		return whole
	}
	return v
}

// hundredth is a volume to a hundredth of a millilitre.
func hundredth(v float64) string { return leaves.Exact(math.Round(v*whole) / whole) }

// poured are half of spirit and half of water with what they make (FR-073).
func (b *Book) poured(r leaves.Room) (out []leaves.Mark) {
	const top, under, px, edge, full = 70, 60, 38, 8, 105
	foot, w := r.H-under, r.W*.19
	high := func(v float64) float64 { return (foot - top) * v / full }
	made := b.makes(half)
	for i, g := range []struct {
		at, v float64
		fill  leaves.Fill
		words string
	}{{.12, half, maltFill, "50 mL spirit"}, {.42, half, leaves.Fill{Hue: leaves.Cyan, Pattern: "level"}, "50 mL water"}, {.8, made, leaves.Fill{Hue: leaves.Green, Pattern: "up"}, hundredth(made) + " mL"}} {
		x := r.W*g.at - w/2
		out = append(out, leaves.Box(x, foot-high(g.v), w, high(g.v), g.fill, 3), leaves.Poly{At: [][2]float64{{x, top - 20}, {x, foot}, {x + w, foot}, {x + w, top - 20}}, Edge: edge}, leaves.Text{Words: g.words, X: x + w/2, Y: foot + 48, Px: px, Looks: leaves.Bold, Anchor: leaves.Middle})
		if i < 2 {
			out = append(out, leaves.Text{Words: []string{"+", "="}[i], X: r.W * []float64{.27, .61}[i], Y: r.H * .55, Px: 76, Looks: leaves.Bold, Anchor: leaves.Middle})
		}
	}
	x := r.W * .8
	return append(out, leaves.Line(x-w/2-26, foot-high(whole), x+w/2+26, foot-high(whole), 7, leaves.Red), leaves.Text{Words: "100", X: x, Y: foot - high(whole) - 20, Px: px, Looks: leaves.Bold, Anchor: leaves.Middle, Halo: true})
}

// mixing is what spirit and water make together (FR-073).
func (b *Book) mixing() leaves.Leaf {
	const each = 5
	var points []leaves.Year
	least := leaves.Year{Value: whole}
	for v := 0; v <= whole; v += each {
		p := leaves.Year{Year: v, Value: b.makes(float64(v))}
		points = append(points, p)
		if p.Value < least.Value {
			least = p
		}
	}
	axes := leaves.Axes{X: [2]float64{0, whole}, Y: [2]float64{96, 100.4}, XTicks: []float64{0, 25, 50, 75, 100}, YTicks: []float64{96, 97, 98, 99, 100}, XName: "mL of spirit in 100 mL before mixing", YName: "What 100 mL makes, mL"}
	dip := leaves.Charted(axes, func(c leaves.Chart, _ leaves.Room) (out []leaves.Mark) {
		var line [][2]float64
		for _, p := range points {
			line = append(line, c.At(float64(p.Year), p.Value))
		}
		out = append(out, leaves.Poly{At: line, Edge: 6})
		for _, p := range line {
			out = append(out, leaves.Disc{X: p[0], Y: p[1], R: 11, Fill: spiritFill, Edge: 3})
		}
		return out
	})
	say := says("The least of these is " + hundredth(least.Value) + " mL, from " + figure(least.Year) + " mL of spirit and " + figure(whole-least.Year) + " mL of water.")
	return beside(leaves.Leaf{Title: "Two make less than two", Kind: compendium.WorkedOut, Credit: circular + " Words: " + wiki + ".", Middle: back(Science)}, 1,
		[]leaves.Block{leaves.Draw{What: b.poured, Low: 480, Weight: 1, Most: 900}, say},
		append([]leaves.Block{leaves.Draw{What: dip, Low: 420, Weight: 1, Most: 700}, leaves.Say{Words: b.tell("subject/excess")}, leaves.Note{Words: "Spirit here is pure ethanol at 20 °C. Worked out by us from the densities the Bureau of Standards printed in 1924. The scale of the chart begins at 96."}},
			b.pages.See("", "subject/excess", "page/dilute", "study/circ19")...))
}
