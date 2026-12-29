package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/molecules"
	"remarkablepro-common/domain/told"
)

// The two forms of the whisky lactone, which differ only in space.
const (
	cisLactone   = "cis-whisky-lactone"
	transLactone = "trans-whisky-lactone"
)

// signed is what the hues of the atoms stand for, in the order of a key.
var signed = []struct{ sign, hue, name string }{{"C", leaves.Black, "carbon"}, {"N", leaves.Blue, "nitrogen"}, {"O", leaves.Red, "oxygen"}, {"S", leaves.Yellow, "sulfur"}, {"H", leaves.White, "hydrogen"}}

// atoms is the key of a drawing with atoms of some signs.
func atoms(across int, has map[string]bool) leaves.Key {
	key := leaves.Key{Across: across}
	for _, s := range signed {
		if has[s.sign] {
			key.Rows = append(key.Rows, leaves.Keyed{Fill: leaves.Fill{Hue: s.hue}, Words: s.name})
		}
	}
	return key
}

// atomsOf is a molecule by its ID; packed's own check has one for every molecule told of.
func (b *Book) atomsOf(id string) *molecules.Molecule {
	return b.Molecules[slices.IndexFunc(b.Molecules, func(m *molecules.Molecule) bool { return m.ID == id })]
}

// formula is one with its figures set low, as chemistry writes them.
func formula(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return '₀' + r - '0'
		}
		return r
	}, s)
}

// signs are the elements of a molecule.
func signs(m *molecules.Molecule) []string {
	var out []string
	for _, a := range m.Atoms {
		if !slices.Contains(out, a.Sign) {
			out = append(out, a.Sign)
		}
	}
	return out
}

func held(of []string) map[string]bool {
	out := map[string]bool{}
	for _, s := range of {
		out[s] = true
	}
	return out
}

// shape is a molecule as a drawing.
func (b *Book) shape(id string) leaves.Drawing {
	m := b.atomsOf(id)
	var out leaves.Molecule
	place := map[int]int{}
	for i, a := range m.Atoms {
		place[a.N] = i
		out.Atoms = append(out.Atoms, leaves.Atom{Sign: a.Sign, X: a.X, Y: a.Y})
	}
	for _, o := range m.Bonds {
		out.Bonds = append(out.Bonds, leaves.Bond{A: place[o.From], B: place[o.To], Order: o.Order})
	}
	return out.Draw
}

// moleculeList are the molecules as cards (FR-072).
func (b *Book) moleculeList(from int) leaves.Leaf {
	const wide, tall = 12, 12
	all := b.all(molecule)
	page := func(each, across int) []leaves.Block {
		of := leaves.PartOf(len(all), each, from)
		grid := leaves.Grid{Across: across, Low: 240}
		has := map[string]bool{}
		for _, t := range all[of.From:of.To] {
			m := b.atomsOf(t.ID)
			for _, s := range signs(m) {
				has[s] = true
			}
			grid.Cards = append(grid.Cards, leaves.Card{Name: t.Name, Under: []string{formula(m.Formula)}, Draw: b.shape(t.ID), Act: b.pages.Act(told.Ref(molecule + "/" + t.ID))})
		}
		return []leaves.Block{grid, atoms(5, has)}
	}
	return leaves.Leaf{
		Title: "Molecules", Kind: compendium.Sourced, Credit: "Molecules: " + pubchem + ".", Middle: back(Science), Listing: leaves.Listing{Rows: len(all), Wide: wide, Tall: tall},
		Wide: []leaves.Column{{Share: 1, Blocks: page(wide, 4)}}, Tall: page(tall, 3),
	}
}

// said of it: the words of the nose that a source uses for a molecule.
func (b *Book) wordsFor(id string) (out []told.Ref) {
	for _, s := range b.Nose {
		if slices.ContainsFunc(s.Compounds, func(c Smells) bool { return c.Molecule == id }) {
			out = append(out, told.Ref(word+"/"+s.ID))
		}
	}
	return out
}

// molecule is the page of one: its drawing, what is known and the words used of it (FR-072).
func (b *Book) molecule(id string) (leaves.Leaf, bool) {
	t := b.one(molecule, id)
	if t == nil {
		return leaves.Leaf{}, false
	}
	m := b.atomsOf(id)
	facts := leaves.Facts{Rows: [][2]string{{"Formula", formula(m.Formula)}}}
	for _, f := range t.Facts {
		if f.Name != "Formula" {
			facts.Rows = append(facts.Rows, [2]string{f.Name, f.Value})
		}
	}
	named := b.wordsFor(id)
	if len(named) > 0 {
		var names []string
		for _, r := range named {
			names = append(names, strings.ToLower(b.Almanac.One(r).Name))
		}
		facts.Rows = append(facts.Rows, [2]string{"Words used of it", strings.Join(names, ", ")})
	}
	left := []leaves.Block{leaves.Draw{What: b.shape(id), Low: 520, Weight: 1, Most: 900}, atoms(4, held(signs(m)))}
	right := []leaves.Block{leaves.Name{Name: t.Name, Under: t.Under}, facts}
	credit := "Molecule: " + pubchem + "."
	note := "The places of its atoms are those PubChem records, laid flat."
	foot := []leaves.Button{}
	switch id {
	case cisLactone:
		foot, note = append(foot, b.leads("The trans form", "molecule/"+transLactone)), note+" The other form differs only in space, which a flat drawing cannot show."
	case transLactone:
		foot, note = append(foot, b.leads("The cis form", "molecule/"+cisLactone)), note+" The other form differs only in space, which a flat drawing cannot show."
	}
	right = append(append(right, leaves.Note{Words: note}), b.pages.See("See also", append(slices.Clone(t.See), named[:min(len(named), 3)]...)...)...)
	return b.own(molecule, t, b.all(molecule), beside(leaves.Leaf{Title: t.Name, Kind: compendium.Sourced, Credit: credit, Foot: foot}, 1.4, left, right)), true
}
