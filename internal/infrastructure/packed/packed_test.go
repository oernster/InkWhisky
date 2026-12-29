package packed

import (
	"errors"
	"testing"
	"testing/fstest"

	"remarkablepro-common/infrastructure/compendium"
)

// What is built in reads and holds together, as many of each as the research has; every photograph is there in
// both sizes and every source of a figure has its terms.
func TestWhatIsBuiltIn(t *testing.T) {
	t.Parallel()
	h, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	a := h.Almanac
	sorts := map[string]int{}
	for _, one := range a.Things {
		sorts[one.Sort]++
	}
	for what, want := range map[string]int{
		"distillery": 339, "subject": 186, "word": 93, "molecule": 62, "kind": 34, "custom": 27, "country": 23, "cask": 16, "study": 15, "plate": 12, "law": 11, "step": 8, "region": 6,
	} {
		if sorts[what] != want {
			t.Errorf("%d of the sort %s, not %d", sorts[what], what, want)
		}
	}
	for what, c := range map[string]struct{ got, want int }{
		"moments": {len(a.Moments.All()), 89}, "people": {len(a.People.All()), 25}, "warnings": {len(a.Warnings.All()), 2}, "distilleries": {len(h.Distilleries), 339}, "bottlings": {len(h.Bottles), 759},
		"engravings": {len(h.Plates), 12}, "grains": {len(h.Crops), 10}, "tables": {len(h.Tables), 34}, "molecules": {len(h.Molecules), 62}, "words": {len(h.Nose), 93},
	} {
		if c.got != c.want {
			t.Errorf("%d %s, not %d", c.got, what, c.want)
		}
	}
	for _, p := range a.Gallery.All() {
		for _, small := range []bool{true, false} {
			if _, err := Picture(p.ID, small); err != nil {
				t.Errorf("%s: %v", p.ID, err)
			}
		}
	}
	if _, err := Picture("none", true); err == nil {
		t.Error("a photograph of nothing")
	}
	for _, s := range Figures(h) {
		if s.Name == "" || s.Address == "" || s.Licence == "" {
			t.Errorf("a source of a figure is %+v", s)
		}
	}
}

// folder is a whole set of lists, empty but for some files.
func folder(files map[string]string) fstest.MapFS {
	in := fstest.MapFS{}
	put := func(name, body string) { in[name] = &fstest.MapFile{Data: []byte(body)} }
	for _, f := range append([]string{DistilleriesFile, RollFile, BottlesFile, PlatesFile, LineFile, CropsFile, TablesFile, MoleculesFile, NoseFile, LawsFile, AsksFile}, compendium.Lists...) {
		put(f, "[]")
	}
	put(MeasuredFile, "{}")
	for name, body := range files {
		put(name, body)
	}
	return in
}

// thing is a list of one thing of a sort.
func thing(sort string) string { return `[{"ID": "a", "Name": "A", "Sort": "` + sort + `"}]` }

// Files that are missing, are no data or name what is not there are refused.
func TestBadDataIsRefused(t *testing.T) {
	t.Parallel()
	if _, err := Read(folder(nil)); err != nil {
		t.Errorf("good data: %v", err)
	}
	for what, files := range map[string]map[string]string{
		"no data":                       {LawsFile: "{"},
		"a misspelt field":              {CropsFile: `[{"Nmae": "a"}]`},
		"a thing with no name":          {compendium.ThingsFile: `[{"ID": "a", "Sort": "cask"}]`},
		"a distillery told of nowhere":  {DistilleriesFile: `[{"ID": "a", "Country": "Japan"}]`},
		"a distillery in no country":    {compendium.ThingsFile: thing("distillery"), DistilleriesFile: `[{"ID": "a", "Country": "Japan"}]`},
		"a distillery with no row":      {compendium.ThingsFile: thing("distillery")},
		"a bottling of no distillery":   {BottlesFile: `[{"Name": "a", "Distillery": "b"}]`},
		"an engraving there is not":     {PlatesFile: `[{"ID": "a"}]`},
		"an engraving of no distillery": {compendium.ThingsFile: thing("plate"), PlatesFile: `[{"ID": "a", "Distillery": "b"}]`},
		"a harvest of no years":         {compendium.ThingsFile: thing("subject"), CropsFile: `[{"Grain": "a", "Name": "A"}]`},
		"a word with no row":            {compendium.ThingsFile: thing("word")},
		"a word of no molecule":         {compendium.ThingsFile: thing("word"), NoseFile: `[{"ID": "a", "Compounds": [{"Molecule": "b"}]}]`},
		"a molecule not drawn":          {compendium.ThingsFile: thing("molecule")},
		"a table of no study":           {TablesFile: `[{"ID": "a", "Study": "b"}]`},
		"a row longer than its header":  {compendium.ThingsFile: thing("study"), TablesFile: `[{"ID": "b", "Study": "a", "Heads": ["c"], "Rows": [["d", "e"]]}]`},
		"a law there is not":            {LawsFile: `[{"Land": "A", "Law": "b"}]`},
		"a question of no law":          {AsksFile: `[{"ID": "a", "Heads": ["b"], "Rows": [["c"]], "Laws": ["d"]}]`},
		"a question short of laws":      {AsksFile: `[{"ID": "a", "Heads": ["b"], "Rows": [["c"], ["d"]], "Laws": [""]}]`},
		"a warmth without its figures":  {MeasuredFile: `{"Humid": [40], "Angels": [{"Warm": 10}]}`},
	} {
		_, err := Read(folder(files))
		if !errors.Is(err, compendium.ErrData) {
			t.Errorf("%s: answered %v", what, err)
		}
		t.Logf("%s: %v", what, err)
	}
	if _, err := Read(fstest.MapFS{}); err == nil {
		t.Error("nothing at all is read")
	}
}
