package application_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/told"

	"inkwhisky/internal/application"
	"inkwhisky/testkit"
)

// FR-060, FR-061, FR-066: 34 kinds in three groups of 11, 7 and 16; the way to who writes it how.
func TestTheKinds(t *testing.T) {
	t.Parallel()
	groups := map[string]int{}
	for _, one := range testkit.Held().Almanac.Things {
		if one.Sort == "kind" {
			groups[one.Group]++
			see(t, "kind/"+one.ID)
		}
	}
	var n []int
	for _, v := range groups {
		n = append(n, v)
	}
	slices.Sort(n)
	if !slices.Equal(n, []int{7, 11, 16}) {
		t.Errorf("the groups have %v", groups)
	}
	kinds := page(t, at(application.Kinds, ""))
	spelt := false
	for name := range kinds.Ways {
		spelt = spelt || strings.Contains(name, "hisk")
	}
	if !spelt {
		t.Errorf("no way to whisky or whiskey among %v", kinds.Ways)
	}
}

// FR-062, FR-063, FR-064, FR-065: what a law leaves open reads "not said"; Japan's rule is no law and no row; the five
// names are those of the regulation; England's name is under appeal.
func TestTheLaws(t *testing.T) {
	t.Parallel()
	laws := see(t, "page/laws")
	holds(t, laws, "not said", "voluntary", "Japan", "Read on 29 December 2026")
	for _, l := range testkit.Held().Laws {
		if l.Land == "Japan" {
			t.Error("Japan is a row of the laws")
		}
	}
	holds(t, see(t, "page/five"), "Single malt", "Single grain", "Blended malt", "Blended grain", "Blended Scotch")
	holds(t, see(t, "law/english"), "under appeal", "29 December 2026")
	holds(t, see(t, "law/scotch"), "Read on 29 December 2026")
	holds(t, see(t, "page/american"), "51%")
	for _, a := range testkit.Held().Asks {
		holds(t, page(t, leaves.At(application.Kinds, "ask", a.ID)), a.Name)
	}
	for _, id := range ids("law") {
		see(t, "law/"+id)
	}
}

// FR-067, FR-068: 93 words in 14 groups; vanilla has four of five compounds drawn and leads back to its group.
func TestTheWords(t *testing.T) {
	t.Parallel()
	groups := map[string]int{}
	for _, id := range ids("word") {
		groups[testkit.Held().Almanac.Of("word").One(id).Under]++
		see(t, "word/"+id)
	}
	sum := 0
	for _, n := range groups {
		sum += n
	}
	if len(groups) != 14 || sum != 93 {
		t.Errorf("%d words in %d groups", sum, len(groups))
	}
	vanilla := see(t, "word/sweet-vanilla")
	holds(t, vanilla, "4 of 5 drawn", "does not prove", "The words of sweet")
	for _, p := range every(t, at(application.Nose, "")) {
		holds(t, p, "InkWhisky")
	}
}

// FR-069: no glass has a score; each way on is there.
func TestTheGlasses(t *testing.T) {
	t.Parallel()
	glasses := see(t, "page/glasses")
	lacks(t, glasses, "best", "out of ten", "stars")
	goes(t, glasses, "page/tears")
	holds(t, see(t, "page/tears"), "Marangoni", "not measured here")
}

// FR-070, FR-071: 186 subjects in 14 groups; every one opens.
func TestTheSubjects(t *testing.T) {
	t.Parallel()
	groups := map[string]int{}
	for _, id := range ids("subject") {
		groups[testkit.Held().Almanac.Of("subject").One(id).Group]++
		see(t, "subject/"+id)
	}
	sum := 0
	for _, n := range groups {
		sum += n
	}
	if len(groups) != 14 || sum != 186 {
		t.Errorf("%d subjects in %d groups", sum, len(groups))
	}
	home := page(t, at(application.Science, "")).Says()
	for name, n := range groups {
		if !strings.Contains(home, name) || !strings.Contains(home, strconv.Itoa(n)) {
			t.Errorf("%s with %d is not on the page", name, n)
		}
	}
	if len(every(t, at(application.Science, "subjects"))) < 2 {
		t.Error("the subjects take one page")
	}
}

// FR-071: the pages of distilling, copper and vapour are words with no chart.
func TestNoChartOfAStill(t *testing.T) {
	t.Parallel()
	for _, id := range []string{"vle", "azeotrope", "reflux", "distillation", "copper"} {
		of, _ := testkit.Book().Leaf(leads("subject/"+id), nil)
		for _, c := range of.Wide {
			for _, b := range c.Blocks {
				if _, is := b.(leaves.Draw); is {
					t.Errorf("%s has a drawing", id)
				}
			}
		}
	}
}

// FR-072: the atoms drawn equal the formula.
func TestTheMolecules(t *testing.T) {
	t.Parallel()
	under := strings.NewReplacer("₀", "0", "₁", "1", "₂", "2", "₃", "3", "₄", "4", "₅", "5", "₆", "6", "₇", "7", "₈", "8", "₉", "9")
	for _, m := range testkit.Held().Molecules {
		of := map[string]int{}
		for _, a := range m.Atoms {
			of[a.Sign]++
		}
		p := see(t, "molecule/"+m.ID)
		holds(t, p, "PubChem")
		said := under.Replace(p.Says())
		for sign, n := range of {
			want := sign
			if n > 1 {
				want += strconv.Itoa(n)
			}
			if !strings.Contains(said, want) {
				t.Errorf("%s has %d of %s, which its page does not say", m.ID, n, sign)
			}
		}
	}
	goes(t, see(t, "molecule/cis-whisky-lactone"), "molecule/trans-whisky-lactone")
	page(t, at(application.Science, "molecules"))
}

// FR-073, FR-074, FR-075: 96.47 mL; every study and every table as printed.
func TestTheStudies(t *testing.T) {
	t.Parallel()
	holds(t, see(t, "page/mixing"), "96.47", "20 °C")
	if n := len(ids("study")); n != 15 {
		t.Errorf("%d studies", n)
	}
	for _, id := range ids("study") {
		see(t, "study/"+id)
	}
	for _, table := range testkit.Held().Tables {
		link := leaves.At(application.Science, application.TableView, table.ID)
		said := ""
		for _, p := range every(t, link) {
			said += p.Says()
		}
		for _, row := range table.Rows {
			for _, cell := range row {
				if !strings.Contains(said, cell) {
					t.Errorf("%s does not show %q", table.ID, cell)
				}
			}
		}
	}
	page(t, at(application.Science, "studies"))
}

// FR-076: both warnings in the words of who gives them.
func TestTheWarnings(t *testing.T) {
	t.Parallel()
	holds(t, see(t, "page/home"), "Methanol", "Distilling at home", "Alcohol and Tobacco Tax and Trade Bureau", "Foreign, Commonwealth and Development Office")
}

// FR-077 to FR-081: the moments, the people and the customs.
func TestThePast(t *testing.T) {
	t.Parallel()
	contested := 0
	for _, m := range testkit.Held().Almanac.Moments.All() {
		p := see(t, "moment/"+m.ID)
		if m.Contested != "" {
			contested++
			holds(t, p, m.Contested)
		}
		lacks(t, p, "before release", "say so")
	}
	if n := len(testkit.Held().Almanac.Moments.All()); n != 89 || contested != 16 {
		t.Errorf("%d moments, %d contested", n, contested)
	}
	holds(t, see(t, "moment/nearest-green-is-named"), "enslaved", "proof is thin", "Note")
	lacks(t, see(t, "moment/nearest-green-is-named"), "Mind")
	people, _ := testkit.Book().Leaf(at(application.History, "people"), nil)
	if !strings.Contains(people.Credit, "Each person") || strings.Contains(people.Credit, "moment") {
		t.Errorf("the people are credited %q", people.Credit)
	}
	if n := len(testkit.Held().Almanac.People.All()); n != 25 {
		t.Errorf("%d people", n)
	}
	byLand := see(t, "page/customs")
	inOrder(t, byLand, "Bottles on Hans Island", "Irish coffee", "Burns supper")
	inOrder(t, see(t, "page/customs", to("customs.sort", 1)), "By country")
	if n := len(ids("custom")); n != 27 || leads(string(told.Ref("custom/pledge"))).Subject == 0 {
		t.Errorf("%d customs", n)
	}
}

// What has little still has its page: a distillery with bottlings and no photograph; a law with no words.
func TestThingsWithLittle(t *testing.T) {
	t.Parallel()
	link := leads("distillery/talisker-distillery")
	bare := drawnWith(func(h *application.Held) {
		h.Bottles, h.Plates = nil, h.Plates[:6]
		one := h.Almanac.Of("distillery").One("talisker-distillery")
		one.Photographs, one.Words, one.Asides = nil, nil, nil
		h.Distilleries.One("talisker-distillery").AsOf = "last week"
	}, link)
	if !strings.Contains(bare, "last week") {
		t.Error("a day that is no date is not shown as it stands")
	}
	unsaid := drawnWith(func(h *application.Held) { h.Nose = nil }, leads("word/sweet-vanilla"))
	if !strings.HasPrefix(unsaid, "true") || strings.Contains(unsaid, "drawn") {
		t.Errorf("a word used of no compound: %.300s", unsaid)
	}
	if _, has := testkit.Book().Leaf(leaves.At(application.Nose, "words", "none"), nil); has {
		t.Error("there is a group of words called none")
	}
	if thin := drawnWith(func(h *application.Held) { h.Sets.Density = nil }, leads("page/mixing")); !strings.HasPrefix(thin, "true") {
		t.Errorf("without its table: %.300s", thin)
	}
	if !strings.HasPrefix(bare, "true") || strings.Contains(bare, "Its bottlings") {
		t.Errorf("a bare distillery: %.400s", bare)
	}
}
