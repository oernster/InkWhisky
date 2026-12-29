// Package application is what InkWhisky tells: a book of twelve subjects over what is built in and one of the
// reader's own, each subject in files of its own.
package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/countries"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/molecules"
	"remarkablepro-common/domain/told"

	"inkwhisky/internal/domain/barrels"
	"inkwhisky/internal/domain/trade"
)

// Name and Motto are what the app is called and what stands under it.
const (
	Name  = "InkWhisky"
	Motto = "From grain to glass"
)

// The subjects, in the order of the front page (FR-001).
const (
	World leaves.Subject = iota + 1
	Distilleries
	Grain
	Stills
	Casks
	Time
	Science
	Nose
	Kinds
	Barnard
	History
	Laboratory
	Mine
)

// The sorts of the things.
const (
	distillery = "distillery"
	region     = "region"
	country    = "country"
	step       = "step"
	subject    = "subject"
	cask       = "cask"
	kind       = "kind"
	custom     = "custom"
	law        = "law"
	study      = "study"
	molecule   = "molecule"
	word       = "word"
	plate      = "plate"
)

// Whose the words, the outlines and the figures are.
const (
	wiki     = "Wikipedia, CC BY-SA 4.0"
	outlines = "Outlines: Natural Earth."
	eachOwn  = "Each photograph is credited on its own page."
	drawn    = "Drawn for InkWhisky."
	pubchem  = "PubChem, public domain"
	fao      = "FAO, FAOSTAT, CC BY 4.0"
	register = "Iowa Liquor Products, State of Iowa, CC BY 4.0"
	ogl      = "Open Government Licence v3.0"
)

// Settings are the dials as the reader left them, which the tablet keeps.
type Settings = dials.Set

// Point is a named place of the line between Highland and Lowland as the law draws it.
type Point struct {
	Name     string
	Lat, Lon float64
}

// Crop is what the world harvests of a grain by the year, in tonnes, with who harvests the most in the last one.
type Crop struct {
	Grain, Name string
	Lands       int
	World       struct {
		Years  []int
		Values []float64
		Flags  string
	}
	Largest []Grown
}

// Grown is the harvest of a country in the last year, in tonnes.
type Grown struct {
	Name   string
	Tonnes float64
}

// Table is figures of a study as they are printed, by its own ID and that of the study.
type Table struct {
	ID, Study, Title string
	Heads            []string
	Rows             [][]string
	Note             string    `json:",omitempty"`
	Shares           []float64 `json:",omitempty"`
}

// Smelt is the ID of a word of the nose with its group and the compounds that a source uses the word for. Molecule
// is the ID of one that has a page.
type Smelt struct {
	ID, Group string
	Compounds []Smells `json:",omitempty"`
}

// Smells is a compound with what is said of it and by whom.
type Smells struct {
	Name, Said, By string
	Molecule       string `json:",omitempty"`
}

// Least is the least that a law asks of a whisky: years in wood, what wood and how large a cask in litres; 0 for
// what it does not say. Law is the ID of its page.
type Least struct {
	Land  string
	Years int `json:",omitempty"`
	Wood  string
	Most  int    `json:",omitempty"`
	More  string `json:",omitempty"`
	Law   string
}

// Ask is one question with what each law answers; Laws are the IDs behind the rows, empty for none.
type Ask struct {
	ID, Name string
	Heads    []string
	Rows     [][]string
	Laws     []string
}

// Held is what is built in.
type Held struct {
	Almanac      *almanac.Almanac
	Outlines     *countries.Outlines
	Distilleries trade.List
	Roll         trade.Roll
	Bottles      trade.Shelf
	Plates       []trade.Plate
	Line         []Point
	Crops        []Crop
	Sets         *barrels.Sets
	Tables       []Table
	Molecules    []*molecules.Molecule
	Nose         []Smelt
	Laws         []Least
	Asks         []Ask
}

// Book is the app. It answers leaves.Book.
type Book struct {
	Held
	pages   compendium.Pages
	history *compendium.History
	mine    *diary.Diary
	houses  map[string]*trade.Distillery // the distilleries by their names in small letters
	today   func() dates.Date
}

// New is the app over what is built in and what the reader has written down.
func New(held Held, keeps diary.Deps) *Book {
	b := &Book{Held: held, today: keeps.Today}
	b.pages = compendium.Pages{Of: held.Almanac, Rooms: rooms}
	h := b.told()
	b.pages.Homes = h.Stands()
	for sort, home := range homes {
		b.pages.Homes[sort] = home
	}
	h.Pages = b.pages
	b.history = h.Opened()
	b.houses, b.mine = b.byName(), b.diary(keeps)
	return b
}

// home is where the pages of a sort are and what one of them is called, with the way back to the page that lists them.
func home(one string, subject leaves.Subject, view, back string, to leaves.Link) compendium.Home {
	return compendium.Home{One: one, Subject: subject, View: view, Back: leaves.Button{Label: back, Act: leaves.To(to)}}
}

// opened is the page a subject opens on.
func opened(s leaves.Subject) leaves.Link { return leaves.At(s, "", "") }

// back is the way back to the page a subject opens on.
func back(s leaves.Subject) leaves.Button {
	return leaves.Button{Label: subjects[s-1], Act: leaves.To(opened(s))}
}

// way is a button that leads to a page.
func way(label string, s leaves.Subject, view, id string) leaves.Button {
	return leaves.Button{Label: label, Act: leaves.To(leaves.At(s, view, id))}
}

// leads is a button to a page by what the data calls it.
func (b *Book) leads(label string, ref told.Ref) leaves.Button {
	return leaves.Button{Label: label, Act: b.pages.Act(ref)}
}

var homes = map[string]compendium.Home{
	distillery: home("the distillery", Distilleries, distilleryView, "List", leaves.At(Distilleries, everyView, "")),
	region:     home("the region", World, regionView, "Scotland", leaves.At(World, scotlandView, "")),
	country:    home("the country", World, countryView, subjects[World-1], opened(World)),
	step:       home("the step", Grain, stepView, "Steps", opened(Grain)),
	subject:    home("the subject", Science, subjectView, "Subjects", leaves.At(Science, subjectsView, "")),
	cask:       home("the cask", Casks, caskView, subjects[Casks-1], opened(Casks)),
	kind:       home("the kind", Kinds, kindView, "Kinds", opened(Kinds)),
	custom:     home("the custom", History, customView, "Customs", leaves.At(History, customsView, "")),
	law:        home("the law", Kinds, lawView, "The laws", leaves.At(Kinds, lawsView, "")),
	study:      home("the study", Science, studyView, "Studies", leaves.At(Science, studiesView, "")),
	molecule:   home("the molecule", Science, moleculeView, "List", leaves.At(Science, moleculesView, "")),
	word:       home("the word", Nose, wordView, "Words", opened(Nose)),
	plate:      home("the engraving", Barnard, plateView, "His round", opened(Barnard)),
}

var subjects = []string{"World", "Distilleries", "Grain to glass", "Stills", "Casks", "Time in wood", "Science", "Nose and glass", "Kinds and laws", "Barnard's round", "History", "Laboratory", "My whisky"}

// Subjects are the names of the subjects.
func (*Book) Subjects() []string { return subjects }

// NotFor is why there is nothing to write on a page.
func (*Book) NotFor() string { return "Notes are for a page about one thing." }

// Rack is the dials of the whole app.
func (b *Book) Rack() dials.Rack {
	r := dials.Rack{}
	b.worldRack(r)
	b.distilleriesRack(r)
	b.grainRack(r)
	pastRack(r)
	b.laboratoryRack(r)
	return r
}

// Settled puts right what the dial turned has upset.
func (b *Book) Settled(set dials.Set, _ string) dials.Set { return b.settledStrength(set) }

// Leaf is a page, whose ways on can be told apart (FR-001 to FR-091).
func (b *Book) Leaf(at leaves.Link, set dials.Set) (leaves.Leaf, bool) {
	of, has := b.leaf(at, leaves.Reckoner{Rack: b.Rack(), Set: set})
	if !has {
		return leaves.Leaf{}, false
	}
	of.Clear = true
	return b.pages.Apart(at, of), true
}

func (b *Book) leaf(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.Subject {
	case World:
		return b.world(at, d)
	case Distilleries:
		return b.distilleries(at, d)
	case Grain:
		return b.grain(at, d)
	case Stills:
		return b.stills(at)
	case Casks:
		return b.casks(at)
	case Time:
		return b.time(at)
	case Science:
		return b.science(at)
	case Nose:
		return b.nose(at)
	case Kinds:
		return b.kinds(at)
	case Barnard:
		return b.barnard(at, d)
	case History:
		return b.past(at, d)
	case Laboratory:
		return b.laboratory(at, d)
	case Mine:
		return b.ours(at)
	}
	return leaves.Leaf{}, false
}

// Behind are the subjects' sources that About these figures names besides those on their pages (FR-004).
func (b *Book) Behind(of leaves.Subject) []string { return behind[of-1] }

// one is a thing by its sort and ID; nil for none.
func (b *Book) one(sort, id string) *almanac.Thing { return b.Almanac.Of(sort).One(id) }

// all are the things of a sort.
func (b *Book) all(sort string) []*almanac.Thing {
	return b.Almanac.Of(sort).Where(func(*almanac.Thing) bool { return true })
}

func (b *Book) many(sort, what string) string { return count(len(b.all(sort)), what) }

// thing is the page of one of a sort, with what stands beside it in the list it is from.
func (b *Book) thing(sort, id string, beside []*almanac.Thing, more func(*almanac.Thing, *compendium.Page)) (leaves.Leaf, bool) {
	t := b.one(sort, id)
	if t == nil {
		return leaves.Leaf{}, false
	}
	p := compendium.Page{Ref: told.Ref(sort + "/" + id), Thing: t, Beside: compendium.Refs(sort, beside)}
	if more != nil {
		more(t, &p)
	}
	return b.pages.Leaf(p), true
}

// own makes a page that of a thing: its arrows, its article, its notes and its way back.
func (b *Book) own(sort string, of *almanac.Thing, beside []*almanac.Thing, out leaves.Leaf) leaves.Leaf {
	like := b.pages.Leaf(compendium.Page{Ref: told.Ref(sort + "/" + of.ID), Thing: of, Beside: compendium.Refs(sort, beside)})
	out.Matter, out.Article, out.Arrows, out.Before, out.After = like.Matter, like.Article, like.Arrows, like.Before, like.After
	if !out.Middle.Act.Does() {
		out.Middle = like.Middle
	}
	if of.Article() != "" {
		out.Foot = append(out.Foot, leaves.Button{Label: compendium.ReadAbout, Act: leaves.Read()})
	}
	return out
}

// tell is what some things say, run together, each whole.
func (b *Book) tell(refs ...told.Ref) (out []string) {
	for _, r := range refs {
		for _, s := range b.Almanac.One(r).Says() {
			if !slices.Contains(out, s) {
				out = append(out, s)
			}
		}
	}
	return out
}

// laid is the page of a thing with its picture and its words in one column and what is known of it in the other;
// it leads to first, then to what the data says and to ways.
func (b *Book) laid(t *almanac.Thing, out leaves.Leaf, known []leaves.Block, first []leaves.Button, ways ...told.Ref) leaves.Leaf {
	var left []leaves.Block
	if len(t.Photographs) > 0 {
		left = b.pages.Shot(t.Photographs[0], 300, 760, 1)
	}
	if words := t.Says(); len(words) > 0 {
		left = append(left, leaves.Say{Words: words, Plus: 4})
	}
	if len(t.Asides) > 0 {
		var parts [][2]string
		for _, a := range t.Asides {
			parts = append(parts, [2]string{a.Label, strings.Join(a.Words.Sentences, " ")})
		}
		known = append(known, leaves.Told{Parts: parts})
	}
	see := leaves.See{Ways: first}
	for _, block := range b.pages.See("", append(slices.Clone(t.See), ways...)...) {
		see.Ways = append(see.Ways, block.(leaves.See).Ways...)
	}
	if len(see.Ways) > 0 {
		known = append(known, see)
	}
	if len(left) == 0 {
		return both(out, known...)
	}
	return beside(out, 1, left, known)
}
