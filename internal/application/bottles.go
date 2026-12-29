package application

import (
	"fmt"
	"math"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/told"

	"inkwhisky/internal/domain/trade"
)

// sortedBy are the ways to sort bottlings, in the order of trade's.
var sortedBy = []string{"strength", "name", "age"}

const (
	covers = "What one American state, Iowa, registers for sale: 1 December 2026. It is not a full list of this distillery's whiskies."
	about  = "Strengths are worked out from a whole number of US proof: up to half a per cent out. An age stands only where the name states one."
)

// short is the name of a bottling without that of its distillery.
func short(name, of string) string {
	if rest, has := strings.CutPrefix(name, of+" "); has {
		name = rest
	}
	return strings.ReplaceAll(name, " - ", ", ")
}

// strengths are bottlings by their strength on one scale, those of a register (FR-037).
func strengths(of trade.Shelf, name string, by trade.Order, left float64) leaves.Draw {
	const low, most, foot, step, px, small, dot, margin, drop = 48, 62, 60, 5, 36, 34, 15, 90, 12
	least, top := math.Inf(1), 0.0
	for _, e := range of {
		least, top = min(least, e.ABV), max(top, e.ABV)
	}
	least, top = math.Floor(least/step)*step, math.Ceil((top+1)/step)*step
	return leaves.Draw{Low: low*len(of) + foot, Most: most*len(of) + foot, Weight: 1, What: func(r leaves.Room) (out []leaves.Mark) {
		h := (r.H - foot) / float64(len(of))
		at := func(v float64) float64 { return left + (v-least)/(top-least)*(r.W-left-margin) }
		for v := least; v <= top; v += step {
			out = append(out, leaves.Line(at(v), 0, at(v), r.H-foot, 2, leaves.Grey), leaves.Text{Words: leaves.Num(v) + "%", X: at(v), Y: r.H - drop, Px: small, Anchor: leaves.Middle})
		}
		for i, e := range of {
			y := h * (float64(i) + .5)
			x := at(e.ABV)
			end := leaves.Num(e.ABV)
			if by == trade.ByAge && e.Age > 0 {
				end += ", " + count(e.Age, "years")
			}
			mark := leaves.Text{Words: end, X: x + dot + 10, Y: y + drop, Px: small, Looks: leaves.Bold, Halo: true}
			if mark.X+r.Width(end, small, leaves.Bold) > r.W {
				mark.X, mark.Anchor = x-dot-10, leaves.End
			}
			out = append(out, leaves.Text{Words: short(e.Name, name), Y: y + drop, Px: px, Looks: leaves.Bold, Room: left - 24, Least: 30, Cut: true}, leaves.Line(at(least), y, x, y, 5, ""),
				leaves.Disc{X: x, Y: y, R: dot, Fill: leaves.Fill{Hue: leaves.Red}, Edge: 4}, mark)
		}
		return out
	}}
}

// sorting are the buttons that sort a shelf another way.
func sorting(by trade.Order, at leaves.Link) (out []leaves.Button) {
	for i, name := range sortedBy {
		if i != int(by) {
			out = append(out, leaves.Button{Label: "Sort by " + name, Act: leaves.To(at, leaves.Preset{Dial: bottlesDial, To: i})})
		}
	}
	return out
}

// bottlings are those of a distillery that the register has (FR-037).
func (b *Book) bottlings(id string, from int, d leaves.Reckoner) (leaves.Leaf, bool) {
	const each = 20
	of := b.Bottles.Of(id)
	if len(of) == 0 {
		return leaves.Leaf{}, false
	}
	t := b.one(distillery, id)
	by := trade.Order(d.At(bottlesDial))
	of = of.Sorted(by)
	part := leaves.PartOf(len(of), each, from)
	showing := of[part.From:part.To]
	head := bar(count(len(of), "names"), "by "+sortedBy[by])
	says := says("The dot is the strength by volume.")
	credit := register + "."
	var shot []leaves.Block
	if len(t.Photographs) > 0 {
		shot = b.pages.Shot(t.Photographs[0], 240, 330, 0)
		credit += " " + b.pages.Credit(nil, t.Photographs[0])
	}
	see := b.pages.See("", told.Ref(distillery+"/"+id), "page/proof")
	top := []leaves.Block{head, says, leaves.Note{Words: covers}}
	if len(shot) > 0 {
		top = []leaves.Block{pair(.7, shot, top)}
	}
	return leaves.Leaf{
		Title: t.Name + ": its bottlings", Kind: compendium.Sourced, Credit: credit, Middle: leaves.Button{Label: "Distillery", Act: leaves.To(leaves.At(Distilleries, distilleryView, id))}, Listing: leaves.Listing{Rows: len(of), Wide: each, Tall: each},
		Wide: []leaves.Column{{Share: 1, Blocks: flat(shot, []leaves.Block{head, says, leaves.Note{Words: covers}, leaves.Note{Words: about}}, see)}, {Share: 2.2, Blocks: []leaves.Block{strengths(showing, t.Name, by, 620)}}},
		Tall: append(append(top, strengths(showing, t.Name, by, 620), leaves.Note{Words: about}), see...),
		Foot: append(sorting(by, leaves.At(Distilleries, BottlesView, id)), way("All that are registered", Distilleries, registeredView, "")),
	}, true
}

// registered is every bottling of the register, tied to a distillery here or not (FR-037).
func (b *Book) registered(from int, d leaves.Reckoner) leaves.Leaf {
	const wide, tall = 8, 12
	by := trade.Order(d.At(bottlesDial))
	of := b.Bottles.Sorted(by)
	tied, places := b.Bottles.Tied()
	page := func(each int) []leaves.Block {
		part := leaves.PartOf(len(of), each, from)
		table := leaves.Table{Heads: []string{"Name", "Per cent", "Age", "Distillery"}, Shares: []float64{2.6, .6, .7, 1.1}, Px: 34, Low: 90, Most: 110}
		for _, e := range of[part.From:part.To] {
			age, whose := "not said", "not known here"
			act := leaves.Act{}
			if e.Age > 0 {
				age = count(e.Age, "years")
			}
			if e.Distillery != "" {
				whose = b.one(distillery, e.Distillery).Name
				act = b.pages.Act(told.Ref(distillery + "/" + e.Distillery))
			}
			table.Rows = append(table.Rows, []string{e.Name, leaves.Num(e.ABV), age, whose})
			table.Acts = append(table.Acts, act)
		}
		return []leaves.Block{bar("By "+sortedBy[by], count(len(of), "names")), table, leaves.Note{Words: fmt.Sprintf("Whiskies that Iowa, one American state, registers for sale: 1 December 2026. %d are tied by their name to one of %d distilleries here. ", tied, places) + about}}
	}
	return leaves.Leaf{
		Title: "Bottlings of a register", Kind: compendium.Sourced, Credit: register + ".", Middle: back(Distilleries), Listing: leaves.Listing{Rows: len(of), Wide: wide, Tall: tall},
		Wide: []leaves.Column{{Share: 1, Blocks: page(wide)}}, Tall: page(tall), Foot: sorting(by, leaves.At(Distilleries, registeredView, "")),
	}
}
