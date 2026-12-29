package application

import (
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/told"

	"inkwhisky/internal/domain/trade"
)

// mostCompared is how many distilleries stand side by side at the most; between stands between their IDs in a link.
const (
	mostCompared = 3
	between      = ","
)

// firstThree are those a comparison begins with.
const firstThree = "ardbeg-distillery,lagavulin-distillery,laphroaig-distillery"

// compared is some distilleries as the ID of a comparison.
func compared(of trade.List) string {
	var ids []string
	for _, d := range of {
		ids = append(ids, d.ID)
	}
	return strings.Join(ids, between)
}

// comparing are the distilleries of a comparison; false where one is not there or there are too many or too few.
func (b *Book) comparing(id string) (out trade.List, ok bool) {
	for _, one := range strings.Split(id, between) {
		d := b.Distilleries.One(one)
		if d == nil {
			return nil, false
		}
		out = append(out, *d)
	}
	return out, len(out) > 1 && len(out) <= mostCompared
}

// kindsOfStill is how many of a kind there are, in words.
func kindsOfStill(n int) string {
	if n == 0 {
		return notKnown
	}
	return figure(n)
}

func orNotKnown(s string) string {
	if s == "" {
		return notKnown
	}
	return s
}

// asked is what a comparison says of each.
var asked = []struct {
	name string
	of   func(trade.Distillery) string
}{
	{"Stands in", stands}, {"Founded", func(d trade.Distillery) string { return orNotKnown(d.Founded) }}, {"State", func(d trade.Distillery) string { return string(d.State) }},
	{"Wash stills", func(d trade.Distillery) string { return kindsOfStill(d.Wash) }}, {"Spirit stills", func(d trade.Distillery) string { return kindsOfStill(d.Spirit) }},
	{"Water", func(d trade.Distillery) string { return orNotKnown(d.Water) }}, {"Owner", func(d trade.Distillery) string { return orNotKnown(d.Owner) }},
}

// compare is two or three distilleries side by side; what is the same can be left out (FR-036).
func (b *Book) compare(id string, d leaves.Reckoner) (leaves.Leaf, bool) {
	of, has := b.comparing(id)
	if !has {
		return leaves.Leaf{}, false
	}
	differ := d.At(differDial) == 1
	const names, others = 1, 1.25
	table := leaves.Table{Heads: []string{""}, Shares: []float64{names}, Px: 36, Low: 70, Most: 124}
	for _, one := range of {
		table.Heads = append(table.Heads, b.one(distillery, one.ID).Name)
		table.Shares = append(table.Shares, others)
	}
	for _, a := range asked {
		row := []string{a.name}
		for _, one := range of {
			row = append(row, a.of(one))
		}
		if !differ || slices.ContainsFunc(row[2:], func(s string) bool { return s != row[1] }) {
			table.Rows = append(table.Rows, row)
		}
	}
	var ids []string
	faces := leaves.Split{Parts: []leaves.Column{{Share: names, Blocks: []leaves.Block{leaves.Note{Words: "What the page of each says."}}}}}
	for _, one := range of {
		t := b.one(distillery, one.ID)
		column := leaves.Column{Share: others}
		if len(t.Photographs) > 0 {
			ids = append(ids, t.Photographs[0])
			column.Blocks = []leaves.Block{leaves.Shot{Picture: b.pages.Picture(t.Photographs[0]), Low: 230, Tall: 400}}
		} else {
			column.Blocks = []leaves.Block{leaves.Note{Words: "No photograph of it is held."}}
		}
		faces.Parts = append(faces.Parts, column)
	}
	blocks := []leaves.Block{table}
	if len(ids) > 0 {
		blocks = []leaves.Block{faces, table}
	}
	var ways []told.Ref
	for _, one := range of {
		ways = append(ways, told.Ref(distillery+"/"+one.ID))
	}
	blocks = append(blocks, b.pages.See("", ways...)...)
	same := chosen("Differences only", differDial, 1)
	if differ {
		same = chosen("All of it", differDial, 0)
	}
	foot := []leaves.Button{{Label: "Change one", Act: leaves.To(leaves.Link{Subject: Distilleries, Place: leaves.Place{View: pickView, ID: id, With: "0"}})}}
	if len(of) < mostCompared {
		foot = append(foot, leaves.Button{Label: "Add one", Act: leaves.To(leaves.Link{Subject: Distilleries, Place: leaves.Place{View: pickView, ID: id, With: figure(len(of))}})})
	} else {
		foot = append(foot, way("Leave one out", Distilleries, CompareView, compared(of[:len(of)-1])))
	}
	credit := "Words: " + wiki + "."
	if len(ids) > 0 {
		credit += " " + b.pages.Credit(nil, ids...)
	}
	return both(leaves.Leaf{Title: "Side by side", Kind: compendium.Sourced, Credit: credit, Middle: back(Distilleries), Foot: append(foot, same)}, blocks...), true
}

// pick is the list from which one of a comparison is chosen anew: With is the number of the one it takes the place
// of, one more than there are to add it.
func (b *Book) pick(at leaves.Place) (leaves.Leaf, bool) {
	of, has := b.comparing(at.ID)
	slot, err := strconv.Atoi(at.With)
	if !has || err != nil || slot < 0 || slot > len(of) || slot >= mostCompared {
		return leaves.Leaf{}, false
	}
	title := "Add which one?"
	if slot < len(of) {
		title = "Instead of " + b.one(distillery, of[slot].ID).Name
	}
	l := compendium.List{Title: title, Credit: "Words: " + wiki + ".", Wide: 12, Tall: 12, Middle: way("Side by side", Distilleries, CompareView, at.ID)}
	for i := range of {
		one := leaves.Button{Label: b.one(distillery, of[i].ID).Name, On: i == slot}
		if !one.On {
			one.Act = leaves.To(leaves.Link{Subject: Distilleries, Place: leaves.Place{View: pickView, ID: at.ID, With: figure(i)}})
		}
		l.Foot = append(l.Foot, one)
	}
	for _, d := range b.Distilleries {
		if slices.ContainsFunc(of, func(o trade.Distillery) bool { return o.ID == d.ID }) {
			continue
		}
		next := slices.Clone(of)
		if slot == len(of) {
			next = append(next, d)
		} else {
			next[slot] = d
		}
		row := b.row(d, founded(d))
		row.Act = leaves.To(leaves.At(Distilleries, CompareView, compared(next)))
		l.Rows = append(l.Rows, row)
	}
	return l.Leaf(at.From), true
}
