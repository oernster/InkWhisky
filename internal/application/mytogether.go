package application

import (
	"cmp"
	"slices"
	"strings"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/record"
)

// someOf is a page of some entries of a sort by their numbers.
func someOf(view, sort, numbers string) leaves.Link {
	return leaves.Link{Subject: Mine, Place: leaves.Place{View: view, ID: sort, With: numbers}}
}

// picking is the page that entries of a sort are chosen on to stand side by side (FR-097).
func (b *Book) picking(at leaves.Link) (leaves.Leaf, bool) {
	sort := b.mine.SortOf(at.ID)
	if sort.ID == "" {
		return leaves.Leaf{}, false
	}
	var other []leaves.Button
	for _, s := range mySorts {
		if s.ID != sort.ID && len(b.mine.All(s.ID)) > 1 {
			other = append(other, leaves.Button{Label: strings.ToUpper(s.Many[:1]) + s.Many[1:], Act: leaves.To(b.mine.Picking(s.ID, ""))})
		}
	}
	return b.mine.Pick(b.mine.All(sort.ID), sort.ID, at, saysOf[sort.ID], func(with string) leaves.Link { return someOf(SideView, sort.ID, with) }, other...), true
}

// besideFields are the fields that stand side by side, by the sort of the entries.
var besideFields = map[string][]string{
	MyNote: {house, alcohol, onDay, inGlass, water, seen, smelled, tasted, finish, ownWords}, MyVisit: {onDay, like}, MyBottle: {state, house, alcohol, volumeOf, onDay, stood, paid},
}

// sideBySide is two or three entries in words; what one lacks reads so (FR-097).
func (b *Book) sideBySide(at leaves.Link) (leaves.Leaf, bool) {
	const low, most = 76, 118
	of, sort := b.mine.Chosen(at.ID, at.With), b.mine.SortOf(at.ID)
	if len(of) == 0 {
		return leaves.Leaf{}, false
	}
	rated := slices.ContainsFunc(of, func(e record.Entry) bool { return e.Rating != leaves.NoRating })
	side := b.mine.Compare(of, rated, sort.Some(besideFields[sort.ID]...)...)
	side.Low, side.Most = low, most
	foot := []leaves.Button{{Label: "Choose others", Act: leaves.To(b.mine.Picking(at.ID, at.With))}}
	if slices.ContainsFunc(of, func(e record.Entry) bool { return len(e.Marks) > 0 }) {
		foot = append(foot, leaves.Button{Label: "Their words, drawn", Act: leaves.To(someOf(DrawnView, at.ID, at.With))})
	}
	return both(b.mine.Leaf("Side by side", "", leaves.Button{}, foot...), side, says("What one of them lacks says so. An empty place is never taken for a no.")), true
}

// drawnTogether are the words of two or three notes over their glasses; a word that more than one has stands out.
func (b *Book) drawnTogether(at leaves.Link) (leaves.Leaf, bool) {
	const wideLow, tallLow = 460, 180
	of := b.mine.Chosen(MyNote, at.With)
	if at.ID != MyNote || len(of) == 0 {
		return leaves.Leaf{}, false
	}
	shared := inMoreThanOne(of)
	out := b.mine.Leaf("Their words, drawn", "", leaves.Button{}, leaves.Button{Label: "In words", Act: leaves.To(someOf(SideView, MyNote, at.With))}, leaves.Button{Label: "Choose others", Act: leaves.To(b.mine.Picking(MyNote, at.With))})
	split := leaves.Split{Weight: 1}
	var tall []leaves.Block
	for _, e := range of {
		words := b.chosenWords(e, func(name string) bool { return slices.Contains(shared, name) })
		name := b.headed(e, "Distillery: "+cmp.Or(e.Facts[house], "not written down"))
		drawn := func(what leaves.Drawing, low int) []leaves.Block {
			out := []leaves.Block{name}
			if len(e.Marks) == 0 {
				out = append(out, says("No words are chosen for it."))
			}
			return append(out, leaves.Draw{What: what, Low: low, Weight: 1})
		}
		split.Parts = append(split.Parts, leaves.Column{Share: 1, Blocks: drawn(over(itsGlass(e), usualHigh, words), wideLow)})
		tall = append(tall, drawn(beyond(itsGlass(e), words), tallLow)...)
	}
	key := leaves.Key{Across: 2, Rows: []leaves.Keyed{{Fill: loudFill, Words: "in more than one of them"}, {Fill: white, Words: "in this one alone"}}}
	if len(shared) == 0 {
		key.Rows, key.Across = key.Rows[1:], 1
	}
	out.Wide = []leaves.Column{{Share: 1, Blocks: []leaves.Block{split, key}}}
	out.Tall = append(tall, key)
	return out, true
}

// inMoreThanOne are the words that more than one of some notes has.
func inMoreThanOne(of []record.Entry) (out []string) {
	n := map[string]int{}
	for _, e := range of {
		for _, w := range e.Marks {
			if n[w]++; n[w] == 2 {
				out = append(out, w)
			}
		}
	}
	return out
}
