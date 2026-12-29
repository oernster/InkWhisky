package application

import (
	"cmp"
	"slices"
	"strings"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/record"

	"inkwhisky/internal/domain/trade"
)

// said by InkWhisky, over what is not the reader's.
const ourWords = "What InkWhisky says"

// some are the facts of a distillery that stand beside what the reader wrote.
func some(d *trade.Distillery, names ...string) (out [][2]string) {
	for _, f := range factsOf(d) {
		if slices.Contains(names, f[0]) {
			out = append(out, f)
		}
	}
	return out
}

// inShort is what the app knows of a distillery in three lines with the way to its page.
func (b *Book) inShort(d *trade.Distillery) []leaves.Block {
	rows := some(d, "Country", "Founded", "State")
	if in := some(d, "Region"); len(in) > 0 {
		rows[0][1] += ": " + in[0][1]
	}
	return append([]leaves.Block{bar(ourWords, b.one(distillery, d.ID).Name), leaves.Facts{Rows: rows}},
		leaves.See{Ways: []leaves.Button{b.leads("Its page", refOf(d)), b.goesTo("All of yours on it", d.ID)}})
}

// goesTo is a button to all of the reader's own on a distillery.
func (b *Book) goesTo(label, id string) leaves.Button {
	return way(label, Mine, HereView, id)
}

// tellingLow is telling for a tall page: the photograph beside the facts.
func (b *Book) tellingLow(d *trade.Distillery) []leaves.Block {
	const share = 1.55
	all := b.telling(d)
	drawing, rest := all[1:2], all[2:]
	switch all[1].(type) {
	case leaves.Shot, leaves.Draw:
	default:
		return all
	}
	life := b.itsLife(d)
	return flat(all[:1], []leaves.Block{leaves.Split{Parts: []leaves.Column{{Share: 1, Blocks: drawing}, {Share: share, Blocks: rest[len(life):]}}}}, life)
}

// stoodAt is where a distillery is, on a map of its country, which has a shore or a border to know it by.
func (b *Book) stoodAt(d *trade.Distillery) leaves.Drawing {
	const edge, size = 3, 20
	of := scotlandOf
	if d.Country != trade.Scotland {
		of = framing(b.Distilleries.In(d.Country).Placed())
	}
	return func(r leaves.Room) []leaves.Mark {
		place, _ := d.At()
		x, y := wholly(r, of)(place)
		return append([]leaves.Mark{b.lands(r, of, of.Whole(), edge)}, leaves.Dot(x, y, leaves.Round, stateHues[d.State], size)...)
	}
}

// telling is what the app knows of a distillery, apart from what the reader wrote: its photograph, its place on a
// map or some words of it, then its state and its founding, with the way to its page.
func (b *Book) telling(d *trade.Distillery) []leaves.Block {
	const low, most, mapLow, mapMost, mostSaid = 230, 520, 230, 440, 2
	t := b.one(distillery, d.ID)
	out := []leaves.Block{bar(ourWords, "")}
	if len(t.Photographs) > 0 {
		out = append(out, b.pages.Shot(t.Photographs[0], low, most, 1)...)
	} else if _, placed := d.At(); placed {
		out = append(out, leaves.Draw{What: b.stoodAt(d), Low: mapLow, Most: mapMost, Weight: 1})
	} else if says := t.Says(); len(says) > 0 {
		out = append(out, leaves.Say{Words: says, Most: mostSaid})
	}
	out = append(out, b.itsLife(d)...)
	out = append(out, leaves.Facts{Rows: some(d, "Country", "Region", "Founded", "State", "Stills")})
	return append(out, leaves.See{Ways: []leaves.Button{b.leads("Its page", refOf(d))}})
}

// itsLife is the line of years of a distillery that closed; nothing for any other (FR-034).
func (b *Book) itsLife(d *trade.Distillery) []leaves.Block {
	const most = 230
	if d.State != trade.Closed {
		return nil
	}
	gone := b.gone(d.ID)
	if gone == nil || gone.Shut <= d.Year || d.Year == 0 {
		return nil
	}
	return []leaves.Block{leaves.Draw{What: lifetime(d.Year, gone.Shut, d.Shown, b.today().Year), Low: lifeLow, Most: most}}
}

// whose is whose the words are on a page that has the reader's beside the app's.
func (b *Book) whose(d *trade.Distillery, pictured bool) string {
	out := "What you wrote stays on the tablet. InkWhisky's words: " + wiki + "."
	if t := b.one(distillery, d.ID); pictured && len(t.Photographs) > 0 {
		out += " " + b.pages.Credit(nil, t.Photographs[0])
	}
	return out
}

// visit is the page of one: the day and what it was like by hand, with the app's own words apart (FR-096).
func (b *Book) visit(e record.Entry) leaves.Leaf {
	const nameLow, nameMost, low, tallLow, most, lineLow, lineMost = 190, 230, 420, 300, 1300, 90, 110
	sort, d := b.mine.SortOf(MyVisit), b.houseOf(e)
	rows := b.mine.Asked(e, sort.Some(house, onDay)...)
	name := e.Facts[house]
	head := leaves.Block(leaves.Name{Name: name})
	if name == "" {
		head = b.mine.Pen(e, b.field(MyVisit, diary.Name), nameLow, nameMost)
		rows[0].Label, rows[0].Value = "Choose it from the list", count(len(b.Distilleries), "to choose from")
	}
	box := func(low int) leaves.Block { return b.mine.Pen(e, b.field(MyVisit, like), low, most) }
	yours := func(low int) []leaves.Block {
		return []leaves.Block{head, leaves.Lines{Rows: rows, Low: lineLow, Most: lineMost}, box(low)}
	}
	foot := []leaves.Button{b.goes("My map", MapView, 0, "")}
	if d != nil && len(b.hereOf(d)) > 1 {
		foot = append(foot, b.goesTo("All of yours on it", d.ID))
	}
	out := b.mine.Of(e, sort.Title, append(foot, b.mine.Deleting(e)...)...)
	if d == nil {
		tell := "InkWhisky has no page on this one. What you write here is what there is; on your map it stands in words, for want of a place."
		if name == "" && e.Words[diary.Name].Empty() {
			tell = "Write its name by hand or choose it from the list. One that InkWhisky holds brings its own page along."
		}
		out.Wide = []leaves.Column{{Share: 1, Blocks: append(yours(low), says(tell))}}
		out.Tall = out.Wide[0].Blocks
		return out
	}
	out.Credit = b.whose(d, true)
	out.Wide = []leaves.Column{{Share: 1.15, Blocks: yours(low)}, {Share: 1, Blocks: b.telling(d)}}
	out.Tall = flat(yours(tallLow)[1:], b.tellingLow(d)) // its first line names it
	return out
}

// hereOf are all of the reader's own on a distillery, the latest first.
func (b *Book) hereOf(d *trade.Distillery) []record.Entry {
	return slices.DeleteFunc(b.written(MyVisit, MyNote, MyBottle), func(e record.Entry) bool { return b.houseOf(e) != d })
}

// here is all of the reader's own on a distillery beside what the app says of it: where its own page leads.
func (b *Book) here(id string) (leaves.Leaf, bool) {
	const each, low, most = 5, 132, 190
	d := b.Distilleries.One(id)
	if d == nil {
		return leaves.Leaf{}, false
	}
	d = b.houses[strings.ToLower(b.one(distillery, id).Name)]
	all, name := b.hereOf(d), b.one(distillery, d.ID).Name
	yours := []leaves.Block{bar("Yours", "")}
	if len(all) == 0 {
		yours = append(yours, says("Nothing of yours is on it yet. A visit or a note that begins here has its distillery already."))
	} else {
		rows := b.kept(all[:min(each, len(all))])
		yours = append(yours, leaves.Entries{Rows: rows, Low: low, Most: most})
	}
	out := b.mine.Leaf(name, b.whose(d, true), leaves.Button{}, b.beginsAt("New visit here", MyVisit, name), b.beginsAt("New note", MyNote, name), b.beginsAt("New bottle", MyBottle, name))
	out.Called = "Yours: " + name
	out.Wide = []leaves.Column{{Share: 1.2, Blocks: yours}, {Share: 1, Blocks: b.telling(d)}}
	out.Tall = flat(yours, b.tellingLow(d))
	return out, true
}

// letters is the page a distillery is chosen on: a letter, then the names that begin with it.
func (b *Book) letters(e record.Entry, letter string, from int) (leaves.Leaf, bool) {
	const wide, tall, low, most, wideAcross, tallAcross = 24, 26, 90, 90, 12, 8
	const rowLow, rowMost, wideRows, tallRows = 90, 96, 3, 2
	begins := func(d trade.Distillery) string { return strings.ToUpper(b.one(distillery, d.ID).Name[:1]) }
	var of []string
	for _, d := range b.Distilleries {
		if l := begins(d); !slices.Contains(of, l) {
			of = append(of, l)
		}
	}
	slices.Sort(of)
	now := e.Facts[house]
	if letter == "" {
		letter = "A"
		if now != "" && slices.Contains(of, strings.ToUpper(now[:1])) {
			letter = strings.ToUpper(now[:1])
		}
	}
	these := b.Distilleries.Where(func(d trade.Distillery) bool { return begins(d) == letter })
	if len(these) == 0 {
		return leaves.Leaf{}, false
	}
	back := leaves.Link{Subject: Mine, Place: standsOn(e, house)}
	puts := func(name string) leaves.Act {
		return b.changes(e, back, func(now record.Entry) record.Entry { return now.With(house, name) })
	}
	choices := leaves.Choices{Low: low, Most: most}
	for _, l := range of {
		choices.Of = append(choices.Of, b.among(l, LetterView, e.No, l, l == letter))
	}
	page := func(each, across, down int) []leaves.Block {
		part := leaves.PartOf(len(these), each, from)
		rows := leaves.Items{Low: rowLow, Most: rowMost, Across: down}
		for _, d := range these[part.From:part.To] {
			name := b.one(distillery, d.ID).Name
			rows.Rows = append(rows.Rows, leaves.Item{Name: name, Under: stands(d), Act: puts(name)})
		}
		choices.Across = across
		return []leaves.Block{choices, bar("Begins with "+letter, paged(part)), rows}
	}
	foot := []leaves.Button{b.goes("Write another", diary.TypeView, e.No, house)}
	if now != "" {
		foot = append(foot, leaves.Button{Label: "Leave it empty", Act: puts("")})
	}
	out := b.mine.Leaf("Which distillery", "Those with a page in InkWhisky. One that is not here can be written.", leaves.Button{Label: cmp.Or(b.mine.SortOf(e.Sort).Title, Name), Act: leaves.To(back)}, foot...)
	out.Listing = leaves.Listing{Rows: len(these), Wide: wide, Tall: tall}
	out.Wide, out.Tall = []leaves.Column{{Share: 1, Blocks: page(wide, wideAcross, wideRows)}}, page(tall, tallAcross, tallRows)
	return out, true
}
