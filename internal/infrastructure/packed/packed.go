// Package packed holds the data built into the app. The files in data are lists written once from the research;
// cmd/packwhisky holds each to the published sources and makes the photographs (REQUIREMENTS.md 6).
package packed

import (
	"embed"
	"errors"
	"fmt"
	"image"
	"io/fs"
	"slices"

	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/told"
	"remarkablepro-common/infrastructure/compendium"
	"remarkablepro-common/infrastructure/countries"

	"inkwhisky/internal/application"
	"inkwhisky/internal/domain/barrels"
)

// The lists that are this app's own.
const (
	DistilleriesFile = "distilleries.json"
	RollFile         = "roll.json"
	BottlesFile      = "bottles.json"
	PlatesFile       = "plates.json"
	LineFile         = "line.json"
	CropsFile        = "crops.json"
	MeasuredFile     = "measured.json"
	TablesFile       = "tables.json"
	MoleculesFile    = "molecules.json"
	NoseFile         = "nose.json"
	LawsFile         = "laws.json"
	AsksFile         = "asks.json"
)

//go:embed data
var built embed.FS

// Folder is the data's folder within this one.
const Folder = "data"

func files() fs.FS {
	in, err := fs.Sub(built, Folder)
	if err != nil {
		panic(err) // the folder's name is written here and is a valid one
	}
	return in
}

// Load is everything built in, with the outlines of the countries.
func Load() (application.Held, error) { return Read(files()) }

// Read is everything in some files, held to itself: whatever a page leads to is there.
func Read(in fs.FS) (application.Held, error) {
	h := application.Held{Sets: &barrels.Sets{}}
	for name, into := range map[string]any{
		DistilleriesFile: &h.Distilleries, RollFile: &h.Roll, BottlesFile: &h.Bottles, PlatesFile: &h.Plates, LineFile: &h.Line, CropsFile: &h.Crops, MeasuredFile: h.Sets,
		TablesFile: &h.Tables, MoleculesFile: &h.Molecules, NoseFile: &h.Nose, LawsFile: &h.Laws, AsksFile: &h.Asks,
	} {
		if err := compendium.File(in, name, into); err != nil {
			return h, err
		}
	}
	var err error
	if h.Almanac, err = compendium.Read(in, application.Pages()...); err != nil {
		return h, err
	}
	outlines, err := countries.Load()
	if err != nil {
		return h, err
	}
	h.Outlines = outlines.Apart()
	return h, faults(h)
}

// held gathers what is wrong with some data.
type held struct {
	application.Held
	wrong []error
}

func (h *held) unless(right bool, words string, args ...any) {
	if !right {
		h.wrong = append(h.wrong, fmt.Errorf("%w: %s", compendium.ErrData, fmt.Sprintf(words, args...)))
	}
}

// has says that something names a thing that is not there.
func (h *held) has(sort, id, who string) {
	h.unless(h.Almanac.Of(sort).One(id) != nil, "%s: no %s %q", who, sort, id)
}

// faults are what the app's own lists name that is nowhere, with whatever is told of and has no row of its own.
func faults(of application.Held) error {
	h := &held{Held: of}
	h.places()
	h.papers()
	return errors.Join(h.wrong...)
}

// places are the lists of distilleries, bottlings, engravings and harvests.
func (h *held) places() {
	rows := map[string]bool{}
	for _, d := range h.Distilleries {
		rows[d.ID] = true
		h.has("distillery", d.ID, "distilleries")
		h.unless(slices.ContainsFunc(h.Almanac.Things, func(t almanac.Thing) bool { return t.Sort == "country" && t.Name == d.Country }), "%s: no country %q", d.ID, d.Country)
	}
	for _, t := range h.Almanac.Things {
		h.unless(t.Sort != "distillery" || rows[t.ID], "the distillery %q has no row", t.ID)
	}
	for _, b := range h.Bottles {
		h.unless(b.Distillery == "" || rows[b.Distillery], "%s: no distillery %q", b.Name, b.Distillery)
	}
	for _, p := range h.Plates {
		h.has("plate", p.ID, "plates")
		h.unless(p.Distillery == "" || rows[p.Distillery], "%s: no distillery %q", p.ID, p.Distillery)
	}
	for _, c := range h.Crops {
		h.has("subject", c.Grain, "crops")
		n := len(c.World.Years)
		h.unless(n > 0 && len(c.World.Values) == n && len(c.World.Flags) == n, "%s: a harvest of %d years has %d figures and %d letters", c.Name, n, len(c.World.Values), len(c.World.Flags))
	}
}

// papers are the lists of what is measured, drawn, smelt and asked by law.
func (h *held) papers() {
	drawn, smelt := map[string]bool{}, map[string]bool{}
	for _, m := range h.Molecules {
		drawn[m.ID] = true
	}
	for _, n := range h.Nose {
		smelt[n.ID] = true
		h.has("word", n.ID, "nose")
		for _, c := range n.Compounds {
			h.unless(c.Molecule == "" || drawn[c.Molecule], "%s: no molecule %q", n.ID, c.Molecule)
		}
	}
	for _, t := range h.Almanac.Things {
		h.unless(t.Sort != "molecule" || drawn[t.ID], "the molecule %q is not drawn", t.ID)
		h.unless(t.Sort != "word" || smelt[t.ID], "the word %q has no row", t.ID)
	}
	for _, t := range h.Tables {
		h.has("study", t.Study, t.ID)
		h.even(t.ID, t.Heads, t.Rows)
	}
	for _, l := range h.Laws {
		h.has("law", l.Law, l.Land)
	}
	for _, a := range h.Asks {
		h.even(a.ID, a.Heads, a.Rows)
		h.unless(len(a.Laws) == 0 || len(a.Laws) == len(a.Rows), "%s: %d laws for %d rows", a.ID, len(a.Laws), len(a.Rows))
		for _, l := range a.Laws {
			h.unless(l == "" || h.Almanac.Has(told.Ref("law/"+l)), "%s: no law %q", a.ID, l)
		}
	}
	for _, r := range h.Sets.Angels {
		h.unless(len(r.Lost) == len(h.Sets.Humid), "at %d °C there are %d figures for %d kinds of air", r.Warm, len(r.Lost), len(h.Sets.Humid))
	}
}

// even says that a row of a table has more or fewer cells than there are heads.
func (h *held) even(id string, heads []string, rows [][]string) {
	for _, r := range rows {
		h.unless(len(r) == len(heads), "%s: a row of %d cells under %d heads", id, len(r), len(heads))
	}
}

// Picture is a photograph by its ID, whole for its page or small for a list.
func Picture(id string, small bool) (image.Image, error) {
	return compendium.Picture(files(), id, small)
}

// Figures are the sources of the drawings that stand outside the almanac.
func Figures(h application.Held) (out []cited.Source) {
	for _, m := range h.Molecules {
		out = append(out, m.From)
	}
	return out
}
