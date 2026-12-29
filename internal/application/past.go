package application

import (
	"cmp"
	"slices"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/told"

	"inkwhisky/internal/domain/trade"
)

// The views of History that are this app's own, with those of Barnard's round.
const (
	customView  = "custom"
	customsView = "customs"
	plateView   = "plate"
)

// The dials of the two lists that sort in two ways: the customs by country or name, the engravings by name or place.
const (
	customsDial = "customs.sort"
	platesDial  = "plates.sort"
)

func pastRack(r dials.Rack) { r[customsDial], r[platesDial] = upTo(1), upTo(1) }

// byUnder are things by the land under their names; those of one land stay as they stood.
func byUnder(all []*almanac.Thing) []*almanac.Thing {
	out := slices.Clone(all)
	slices.SortStableFunc(out, func(a, z *almanac.Thing) int { return cmp.Compare(a.Under, z.Under) })
	return out
}

// told is the line of time with the pages behind it (FR-077).
func (b *Book) told() compendium.History {
	return compendium.History{
		Pages: b.pages, Subject: History, Credit: "Words: " + wiki + ". Each moment is credited on its own page.",
		Pace:    dates.Pace{{From: -1500, To: 1400, Step: 1000, Share: 17}, {From: 1400, To: 1800, Step: 100, Share: 30}, {From: 1800, To: 2050, Step: 50, Share: 53}},
		Regions: []compendium.Region{{Name: "Scotland", Of: "Scotland"}, {Name: "Ireland", Of: "Ireland"}, {Name: "US and Canada", Of: "United States and Canada"}, {Name: "Elsewhere", Of: "Elsewhere"}},
		Ways:    []told.Ref{"page/customs", "page/rise", "page/barnard"},
	}
}

func (b *Book) past(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case customsView:
		return b.customs(at.From, d), true
	case customView:
		return b.thing(custom, at.ID, b.all(custom), nil)
	}
	of, has := b.history.Leaf(at)
	if at.View == compendium.PeopleView {
		of.Credit = "Words: " + wiki + ". Each person is credited on their own page."
	}
	return of, has
}

// customs are those of drinking and giving whisky; none tells how much to drink (FR-081).
func (b *Book) customs(from int, d leaves.Reckoner) leaves.Leaf {
	const each = 12
	var cards []leaves.Card
	for _, id := range []string{"quaich", "irish-coffee", "julep"} {
		t := b.one(custom, id)
		cards = append(cards, leaves.Card{Name: t.Name, Under: []string{t.Under}, Picture: b.pages.Face(t), Act: b.pages.Act(told.Ref(custom + "/" + id))})
	}
	cards = append(cards, leaves.Card{Name: "The nosing glass", Under: []string{"a tulip for the nose"}, Draw: drawnGlass("glencairn"), Act: b.pages.Act("custom/glass")})
	all := slices.Clone(b.all(custom))
	sorted := chosen("By country", customsDial, 0)
	if d.At(customsDial) == 0 {
		all, sorted = byUnder(all), chosen("By name", customsDial, 1)
	} else {
		slices.SortFunc(all, func(a, z *almanac.Thing) int { return cmp.Compare(a.Name, z.Name) })
	}
	return compendium.List{Title: "Customs", Credit: "Words: " + wiki + ". " + eachOwn, Rows: b.pages.Rows(custom, all), Foot: []leaves.Button{sorted}, Wide: each, Tall: each, Middle: back(History), Over: []leaves.Block{leaves.Grid{Cards: cards, Across: len(cards), Low: 250, Most: 340}}}.Leaf(from)
}

// nowOf is what became of the distillery of an engraving.
func nowOf(p trade.Plate) string {
	if p.Working {
		return "working now"
	}
	return "closed " + figure(p.Shut)
}

const engraved = "Engravings: Alfred Barnard, 1887, public domain."

func (b *Book) barnard(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.round(d), true
	case plateView:
		return b.plate(at.ID)
	}
	return leaves.Leaf{}, false
}

// round is the engravings of Barnard's book that are held (FR-040 to FR-042).
func (b *Book) round(d leaves.Reckoner) leaves.Leaf {
	all, sorted := b.all(plate), chosen("By place", platesDial, 1)
	if d.At(platesDial) == 1 {
		all, sorted = byUnder(all), chosen("By name", platesDial, 0)
	}
	p := b.Almanac.People.One("barnard")
	face := p.Photographs[0]
	grid := func(across int) leaves.Grid {
		out := leaves.Grid{Across: across, Low: 250}
		for _, t := range all {
			e := b.Plates[slices.IndexFunc(b.Plates, func(p trade.Plate) bool { return p.ID == t.ID })]
			out.Cards = append(out.Cards, leaves.Card{Name: t.Name, Under: []string{t.Under + ", " + nowOf(e)}, Picture: b.pages.Face(t), Act: b.pages.Act(told.Ref(plate + "/" + e.ID))})
		}
		return out
	}
	top := func(share float64) leaves.Block {
		return leaves.Split{Parts: []leaves.Column{{Share: share, Blocks: []leaves.Block{leaves.Shot{Picture: b.pages.Picture(face), Low: 230, Tall: 300}}}, {Share: 1, Blocks: []leaves.Block{leaves.Say{Words: append(p.Says()[:1:1], p.Asides[0].Words.Sentences...)}, bar(count(len(b.Plates), "of his engravings"), "a tap opens one")}}}}
	}
	working := b.Plates[slices.IndexFunc(b.Plates, func(e trade.Plate) bool { return e.Working && e.Now != "" })]
	return leaves.Leaf{
		Title: subjects[Barnard-1], Kind: compendium.Sourced, Credit: engraved + " Words: " + wiki + ".", Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{top(.17), grid(4)}}}, Tall: []leaves.Block{top(.24), grid(3)},
		Foot: []leaves.Button{b.leads("Then and now", told.Ref(plate+"/"+working.ID)), sorted, b.leads("Alfred Barnard", "person/barnard")},
	}
}

// plate is an engraving beside a photograph of our time, where there is one (FR-040 to FR-042).
func (b *Book) plate(id string) (leaves.Leaf, bool) {
	t := b.one(plate, id)
	i := slices.IndexFunc(b.Plates, func(p trade.Plate) bool { return p.ID == id })
	if t == nil || i < 0 {
		return leaves.Leaf{}, false
	}
	p := b.Plates[i]
	then := t.Photographs[0]
	title, ids := t.Name+", then and now", []string(nil)
	left := []leaves.Block{leaves.Shot{Picture: b.pages.Picture(then), Says: "Barnard's book, 1887", Low: 460, Weight: 1}}
	words := []leaves.Block{leaves.Name{Name: t.Name, Under: t.Under + "; " + nowOf(p)}}
	credit := engraved
	if p.Distillery != "" {
		of := b.one(distillery, p.Distillery)
		if says := of.Says(); len(says) > 0 {
			words, credit = append(words, leaves.Say{Words: says}), credit+" Words: "+compendium.Tellers(of.Words)+"."
		}
	} else {
		words = append(words, says("This one has no page of its own here. A list of Wikipedia has the year it closed."))
		credit += " Year: " + wiki + "."
	}
	out := leaves.Leaf{Kind: compendium.Sourced}
	see := b.pages.See("", append(slices.Clone(t.See), "page/closed")...)
	if p.Now != "" {
		now := leaves.Shot{Picture: b.pages.Picture(p.Now), Says: "A photograph of our time", Low: 460, Weight: 1}
		out.Wide = []leaves.Column{{Share: 1, Blocks: append([]leaves.Block{leaves.Split{Weight: 1, Parts: []leaves.Column{{Share: 1, Blocks: left}, {Share: 1, Blocks: []leaves.Block{now}}}}}, append(words, see...)...)}}
		out.Tall = append(append(left, now), append(words, see...)...)
		ids = append(ids, p.Now)
	} else {
		title = t.Name + " in 1887"
		words = append(words, leaves.Note{Words: "No photograph of our time that may be shown is held."})
		out = beside(out, 1.5, left, append(words, see...))
	}
	out.Title, out.Credit = title, credit
	if len(ids) > 0 {
		out.Credit += " " + b.pages.Credit(nil, ids...)
	}
	for step := 1; step < len(b.Plates); step++ {
		if next := b.Plates[(i+step)%len(b.Plates)]; next.Working {
			out.Foot = []leaves.Button{b.leads("Next that still works", told.Ref(plate+"/"+next.ID))}
			break
		}
	}
	return b.own(plate, t, b.all(plate), out), true
}
