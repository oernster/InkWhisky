package application_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/told"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/testkit/leafkit"

	"inkwhisky/internal/application"
	"inkwhisky/testkit"
)

func at(s leaves.Subject, view string) leaves.Link { return leaves.At(s, view, "") }

func to(dial string, n int) leaves.Preset { return leaves.Preset{Dial: dial, To: n} }

// page is one of the app's own with some dials put.
func page(t *testing.T, at leaves.Link, puts ...leaves.Preset) leafkit.Page {
	t.Helper()
	b := testkit.Book()
	set := dials.Set{}
	for _, p := range puts {
		set = b.Settled(b.Rack().With(set, p.Dial, p.To), p.Dial)
	}
	of, has := b.Leaf(at, set)
	if !has {
		t.Fatalf("there is no page at %v", at)
	}
	return leafkit.Of(of)
}

func leads(ref string) leaves.Link { return testkit.Book().Leads(told.Ref(ref)) }

// see is the page that a name in the data leads to.
func see(t *testing.T, ref string, puts ...leaves.Preset) leafkit.Page {
	t.Helper()
	return page(t, leads(ref), puts...)
}

// holds says which of some words a page has not.
func holds(t *testing.T, p leafkit.Page, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(p.Says(), w) {
			t.Errorf("%q is not in: %.900s", w, p.Says())
		}
	}
}

func lacks(t *testing.T, p leafkit.Page, never ...string) {
	t.Helper()
	for _, w := range never {
		if strings.Contains(p.Says(), w) {
			t.Errorf("%q is on the page: %.900s", w, p.Says())
		}
	}
}

// inOrder says whether a page has some words one after another.
func inOrder(t *testing.T, p leafkit.Page, words ...string) {
	t.Helper()
	said := p.Says()
	for _, w := range words {
		_, after, has := strings.Cut(said, w)
		if !has {
			t.Errorf("%q does not come next in: %.600s", w, said)
			return
		}
		said = after
	}
}

// goes says which of some things a page has no way to.
func goes(t *testing.T, p leafkit.Page, to ...string) {
	t.Helper()
	for _, ref := range to {
		link := leads(ref)
		if link.Subject == 0 || !slices.ContainsFunc(p.Acts, func(a leaves.Act) bool { return a.Kind == leaves.Goes && a.Link == link }) {
			t.Errorf("no way to %s from: %.300s", ref, p.Says())
		}
	}
}

// ids are the IDs of the things of a sort.
func ids(sort string) (out []string) {
	for _, one := range testkit.Held().Almanac.Things {
		if one.Sort == sort {
			out = append(out, one.ID)
		}
	}
	return out
}

// every is each page of a list.
func every(t *testing.T, at leaves.Link, puts ...leaves.Preset) (out []leafkit.Page) {
	t.Helper()
	set := dials.Set{}
	for _, p := range puts {
		set = testkit.Book().Rack().With(set, p.Dial, p.To)
	}
	for {
		of, has := testkit.Book().Leaf(at, set)
		if !has {
			t.Fatalf("there is no page at %v", at)
		}
		out = append(out, leafkit.Of(of))
		if of.Listing.Tall == 0 || at.From+of.Listing.Tall >= of.Listing.Rows {
			return out
		}
		at.From += of.Listing.Tall
	}
}

// drawnWith is a page over what is built in with something changed, for what the data has no case of.
func drawnWith(change func(*application.Held), at leaves.Link, puts ...leaves.Preset) string {
	h := testkit.Fresh()
	change(&h)
	b := testkit.Over(h)
	set := dials.Set{}
	for _, p := range puts {
		set = b.Rack().With(set, p.Dial, p.To)
	}
	of, has := b.Leaf(at, set)
	return fmt.Sprint(has, " ", leafkit.Of(of).Says())
}

const leastPages = 1000

// few is the book with one page alone on which another distillery is chosen: every comparison leads to such a page,
// so with all of them there would be millions. The others open one comparison.
type few struct{ *application.Book }

func (f few) Leaf(at leaves.Link, set dials.Set) (leaves.Leaf, bool) {
	const two = "ardbeg-distillery,lagavulin-distillery"
	if at.Subject == application.Distilleries && at.View == "pick" && at.ID != two {
		at = leaves.At(application.Distilleries, application.CompareView, two)
	}
	return f.Book.Leaf(at, set)
}

// FR-004, FR-005, FR-018, FR-020, FR-021, NFR-COLOUR-001: every page that a tap leads to is there and is told by
// somebody, each dial of it at its least and its most as well.
func TestEveryPageIsThere(t *testing.T) {
	leafkit.Walk{Book: named{few: few{testkit.Book()}, wiki: wikipedias(), seen: map[string]bool{}, t: t}, Least: leastPages}.Everywhere(t)
}

// named is a book that tells of each page with a sentence of Wikipedia and no word of whose it is (FR-011).
type named struct {
	few
	wiki, seen map[string]bool
	t          *testing.T
}

func (n named) Leaf(of leaves.Link, set dials.Set) (leaves.Leaf, bool) {
	l, has := n.few.Leaf(of, set)
	if has && !n.seen[l.Title] && !strings.Contains(l.Credit, "Wikipedia") {
		for _, w := range leafkit.Of(l).Words {
			if n.wiki[w] {
				n.seen[l.Title] = true
				n.t.Errorf("%s says %q and credits %q", l.Title, w, l.Credit)
				break
			}
		}
	}
	return l, has
}

// wikipedias are the sentences held that are Wikipedia's.
func wikipedias() map[string]bool {
	all := map[string]bool{}
	add := func(of []cited.Words) {
		for _, w := range of {
			for _, s := range w.Sentences {
				all[s] = strings.HasPrefix(w.From.Name, "Wikipedia")
			}
		}
	}
	held := testkit.Held().Almanac
	for i := range held.Things {
		add(held.Things[i].Words)
	}
	for _, m := range held.Moments.All() {
		add(m.Words)
	}
	for _, p := range held.People.All() {
		add(p.Words)
	}
	return all
}

// FR-001, FR-019: thirteen subjects under the distillery of the day, which is another one every day until each has come
// once.
func TestTheFrontPage(t *testing.T) {
	t.Parallel()
	b := testkit.Book()
	front := b.Front()
	if len(front.Tiles) != 13 || len(b.Subjects()) != 13 {
		t.Errorf("%d tiles", len(front.Tiles))
	}
	for i, tile := range front.Tiles {
		if tile.Name != b.Subjects()[i] || tile.Count == "" {
			t.Errorf("the tile %d is %q, %q", i, tile.Name, tile.Count)
		}
	}
	holds(t, leafkit.Of(front), "23 countries", "339 distilleries", "8 steps", "186 subjects", "93 words", "34 kinds", "89 moments", "five instruments", "yours to write")
	days, seen := testkit.Fronts(), map[leaves.Link]bool{}
	for i, f := range days {
		if f.Picture.Key == "" || seen[f.Link] {
			t.Errorf("after %d days %s comes again or has no photograph", i, f.Name)
		}
		seen[f.Link] = true
	}
	pictured := 0
	for _, id := range ids("distillery") {
		if one := testkit.Held().Almanac.Of("distillery").One(id); len(one.Photographs) > 0 && len(one.Words) > 0 {
			pictured++
		}
	}
	if len(days) != pictured || !seen[front.Link] {
		t.Errorf("%d days for %d distilleries with a photograph and words", len(days), pictured)
	}
}

// FR-019: the distillery of the day may be one whose state is not known; the page says so.
func TestTheDayMayHaveAStateNotKnown(t *testing.T) {
	t.Parallel()
	for _, f := range testkit.Fronts() {
		if d := testkit.Held().Distilleries.One(f.Link.ID); d.State == "" {
			t.Errorf("%s has no state", d.ID)
		}
	}
}

// found is whether Find would come upon a page by the beginning of a word of its names.
func found(typed, ref string) bool {
	link := leads(ref)
	for _, e := range testkit.Book().Entries(link.Subject) {
		if e.Link != link {
			continue
		}
		for _, called := range append(slices.Clone(e.Also), e.Name, e.Under) {
			for _, w := range strings.Fields(strings.ToLower(called)) {
				if strings.HasPrefix(w, typed) {
					return true
				}
			}
		}
	}
	return false
}

// FR-014, FR-018: every sort of thing is among what Find looks through.
func TestFindsEverySort(t *testing.T) {
	t.Parallel()
	for typed, ref := range map[string]string{
		"talisker": "distillery/talisker-distillery", "japan": "country/japan", "speyside": "region/speyside", "vanillin": "molecule/vanillin",
		"peat": "word/smoke-peat-smoke", "hogshead": "cask/hogshead", "burns": "custom/burns", "coffey": "person/coffey", "bourbon": "kind/bourbon", "scotch": "law/scotch",
	} {
		if !found(typed, ref) {
			t.Errorf("%q does not find %s", typed, ref)
		}
	}
	if found("eat", "word/smoke-peat-smoke") {
		t.Error("the middle of a word finds")
	}
}

// FR-014, FR-015: what is found by its name comes first, then what tells of it, which says so; accents count for
// nothing.
func TestFindLooksInTheWords(t *testing.T) {
	t.Parallel()
	desk := leafkit.Desk(testkit.Book(), &commonkit.Kept[dials.Set]{})
	const named, all = 4, 15
	rows := desk.Find("peat").Rows
	if len(rows) != all || rows[0].Name != "Peat" {
		t.Errorf("peat finds %d: %+v", len(rows), rows)
	}
	for i, r := range rows {
		if within := strings.HasSuffix(r.Under, atlas.InItsWords); within != (i >= named) {
			t.Errorf("%d, %s, stands under %q", i, r.Name, r.Under)
		}
	}
	if rows = desk.Find("feis").Rows; len(rows) == 0 || rows[0].Name != "Fèis Ìle" {
		t.Errorf("feis finds %+v", rows)
	}
	if of := desk.Find("zzz"); of.Title != "Find anything in InkWhisky" || len(of.Rows) != 0 || !strings.Contains(of.None, of.Typed) {
		t.Errorf("zzz finds %+v", of)
	}
}

// FR-012, FR-016: a page about one thing has its article and its notes; a list has neither.
func TestArticlesAndNotes(t *testing.T) {
	t.Parallel()
	b := testkit.Book()
	one, _ := b.Leaf(leads("distillery/talisker-distillery"), nil)
	if one.Article == "" || one.Matter.Key == "" {
		t.Errorf("Talisker has the article %q and the notes %v", one.Article, one.Matter)
	}
	list, _ := b.Leaf(at(application.Distilleries, "every"), nil)
	if list.Article != "" || list.Matter.Key != "" || b.NotFor() == "" {
		t.Errorf("a list has the article %q and the notes %v", list.Article, list.Matter)
	}
	if _, has := see(t, "law/canada").Ways["Read about it"]; has {
		t.Error("a law without an article offers one")
	}
}

// FR-021: what there is not has no page.
func TestNoSuchPage(t *testing.T) {
	t.Parallel()
	b := testkit.Book()
	for i := range b.Subjects() {
		for _, view := range []string{"none", "country", "region", "distillery", "bottles", "compare", "step", "cask", "word", "kind", "law", "ask", "custom", "plate", "subject", "group", "molecule", "study", "table", "moment", "person"} {
			if _, has := b.Leaf(leaves.At(leaves.Subject(i+1), view, "none"), nil); has {
				t.Errorf("%s has a %s called none", b.Subjects()[i], view)
			}
		}
	}
	if _, has := b.Leaf(leaves.Link{}, nil); has {
		t.Error("no subject has a page")
	}
	if to := b.Leads("page/none"); to.Subject != 0 {
		t.Errorf("a page there is not leads to %v", to)
	}
}

// FR-003, FR-011: every sentence says whose it is.
func TestEverySentenceHasItsSource(t *testing.T) {
	t.Parallel()
	says := map[string][]cited.Words{}
	for _, one := range testkit.Held().Almanac.Things {
		says[one.Sort+"/"+one.ID] = one.Words
	}
	for _, m := range testkit.Held().Almanac.Moments.All() {
		says[almanac.MomentSort+"/"+m.ID] = m.Words
	}
	for _, p := range testkit.Held().Almanac.People.All() {
		says["person/"+p.ID] = p.Words
	}
	for id, words := range says {
		for _, w := range words {
			if w.From.Name == "" || w.From.Address == "" || w.From.Licence == "" || len(w.Sentences) == 0 {
				t.Errorf("%s: %+v", id, w)
			}
		}
	}
}

// FR-005: a data page that names no page of the app's own leads nowhere it should not.
func TestTheNamesOfThePages(t *testing.T) {
	t.Parallel()
	for _, name := range application.Pages() {
		if _, has := testkit.Book().Leaf(leads("page/"+name), nil); !has {
			t.Errorf("page/%s opens nothing", name)
		}
	}
}
