package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"

	"inkwhisky/internal/domain/trade"
)

// firstGroup is the group of words that the subject opens on.
const firstGroup = "Fruit"

// usualHigh is how high the glass under the words of a group may be.
const usualHigh = 320

// groups are the groups of the words with how many each has, in the order of the data.
func (b *Book) groups() (out []trade.Counted) {
	for _, t := range b.all(word) {
		if i := slices.IndexFunc(out, func(c trade.Counted) bool { return c.Name == t.Group }); i >= 0 {
			out[i].N++
		} else {
			out = append(out, trade.Counted{Name: t.Group, N: 1})
		}
	}
	return out
}

// rising are the words of a group over a glass, each a way to its page (FR-067).
func (b *Book) rising(of []*almanac.Thing) leaves.Drawing {
	var all []lifted
	for _, t := range of {
		all = append(all, lifted{name: t.Name, act: b.pages.Act(told.Ref(word + "/" + t.ID))})
	}
	return over(func(x, y, w, h float64) []leaves.Mark { return glassIn(usualGlass, x, y, w, h) }, usualHigh, all)
}

// words are those of one group beside all the groups (FR-067).
func (b *Book) words(group string) (leaves.Leaf, bool) {
	of := b.Almanac.Group(word, group)
	if len(of) == 0 {
		return leaves.Leaf{}, false
	}
	var ways []leaves.Button
	for _, g := range b.groups() {
		one := leaves.Button{Label: fmt.Sprintf("%s, %d", g.Name, g.N), On: g.Name == group}
		if !one.On {
			one.Act = leaves.To(leaves.At(Nose, wordsView, g.Name))
		}
		ways = append(ways, one)
	}
	head := bar(group, count(len(of), "words"))
	all := bar("Groups", b.many(word, "words"))
	note := leaves.Note{Words: "Groups of our own, to help find a word. They are not the wheel of any institute."}
	say := leaves.Say{Words: b.tell("subject/nose-blind")}
	draw := leaves.Draw{What: b.rising(of), Low: 560, Weight: 1, Most: 900}
	return leaves.Leaf{
		Title: subjects[Nose-1], Called: "Words: " + strings.ToLower(group), Kind: compendium.Sourced, Credit: "Words: " + wiki + ". The list and its groups: InkWhisky.",
		Wide: []leaves.Column{{Share: 1.1, Blocks: []leaves.Block{head, draw, say, note}}, {Share: 1, Blocks: []leaves.Block{all, leaves.Choices{Of: ways, Across: 2, Low: 92, Most: 120}}}},
		Tall: []leaves.Block{head, draw, say, all, leaves.Choices{Of: ways, Across: 2, Low: 90, Most: 100}, note},
		Foot: []leaves.Button{way("Glasses", Nose, glassesView, ""), b.leads("The nose", "subject/olfaction"), b.leads("Taste", "subject/taste"), way("Molecules", Science, moleculesView, "")},
	}, true
}

// called is a word with the compounds that a source uses it for; nil for none.
func (b *Book) called(id string) []Smells {
	if i := slices.IndexFunc(b.Nose, func(s Smelt) bool { return s.ID == id }); i >= 0 {
		return b.Nose[i].Compounds
	}
	return nil
}

// oneOf is how a group's words are called.
func oneOf(group string) string { return "a word of the group " + strings.ToLower(group) }

// word is the page of one: what is told of it with the compounds a source uses it for (FR-068).
func (b *Book) word(id string) (leaves.Leaf, bool) {
	t := b.one(word, id)
	if t == nil {
		return leaves.Leaf{}, false
	}
	named := b.called(id)
	grid := leaves.Grid{Low: 230, Most: 460}
	var shown, more []string
	var who []string
	for _, c := range named {
		if !slices.Contains(who, c.By) {
			who = append(who, c.By)
		}
		if c.Molecule == "" || slices.Contains(shown, c.Molecule) {
			if c.Molecule == "" && !slices.Contains(more, c.Name) {
				more = append(more, c.Name)
			}
			continue
		}
		shown = append(shown, c.Molecule)
		grid.Cards = append(grid.Cards, leaves.Card{Name: b.one(molecule, c.Molecule).Name, Under: []string{formula(b.atomsOf(c.Molecule).Formula)}, Draw: b.shape(c.Molecule), Act: b.pages.Act(told.Ref(molecule + "/" + c.Molecule))})
	}
	group := b.Almanac.Group(word, t.Group)
	words := []leaves.Block{leaves.Name{Name: t.Name, Under: oneOf(t.Group)}}
	if says := t.Says(); len(says) > 0 {
		words = append(words, leaves.Say{Words: says})
	}
	credit := "Groups: InkWhisky."
	if len(t.Words) > 0 {
		credit = "Words: " + compendium.Tellers(t.Words) + ". " + credit
	}
	var left []leaves.Block
	if len(named) > 0 {
		credit += " Compounds: " + strings.Join(who, "; ") + "."
	}
	if len(shown) > 0 {
		grid.Across = min(len(shown), 2)
		key := map[string]bool{}
		for _, m := range shown {
			for _, s := range signs(b.atomsOf(m)) {
				key[s] = true
			}
		}
		left = []leaves.Block{bar("Compounds called so", fmt.Sprintf("%d of %d drawn", len(shown), len(shown)+len(more))), grid, atoms(3, key)}
		credit += " Shapes: PubChem."
	}
	if len(more) > 0 {
		words = append(words, says("Also called so, with no drawing here: "+leaves.Joined(more)+"."))
	}
	if len(named) > 0 {
		words = append(words, leaves.Note{Words: "A source uses this word of these compounds. That does not prove that a glass smells of it because of them."})
	} else {
		words = append(words, leaves.Note{Words: "None of the papers read here uses this word of a compound."})
	}
	words = append(words, b.pages.See("", t.See...)...)
	out := leaves.Leaf{Title: t.Name, Kind: compendium.Sourced, Credit: credit, Foot: []leaves.Button{{Label: "The words of " + strings.ToLower(t.Group), Act: leaves.To(leaves.At(Nose, wordsView, t.Group))}}}
	if len(left) == 0 {
		var beside []leaves.Item
		for _, o := range group {
			if o.ID != id {
				beside = append(beside, leaves.Item{Name: o.Name, Act: b.pages.Act(told.Ref(word + "/" + o.ID))})
			}
		}
		left = []leaves.Block{bar("Beside it", t.Group), leaves.Items{Rows: beside, Low: 90, Most: 100, Across: 1 + min(1, len(beside)/8)}}
	}
	out = beside(out, 1.4, left, words)
	out.Tall = flat(words[:1], left, words[1:])
	return b.own(word, t, group, out), true
}
