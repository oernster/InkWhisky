package application

import (
	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
)

// first is the page before anything is written down: three ways to begin, none before another.
func (b *Book) first() leaves.Leaf {
	const low, wideMost, tallMost, px, across = 420, 640, 900, 46, 3
	out := b.mine.First(back(Nose), nil, b.begins("New visit", MyVisit), b.begins("New note", MyNote), b.begins("New bottle", MyBottle), b.mine.Bringing())
	cards := []leaves.Card{
		{Name: "A visit", Under: []string{"a distillery you went to,", "with or without a glass"}, Draw: stillSign, Act: b.mine.Beginning(MyVisit)},
		{Name: "A note", Under: []string{"what you saw, smelled", "and tasted"}, Draw: glassSign, Act: b.mine.Beginning(MyNote)},
		{Name: "A bottle", Under: []string{"what stands on your shelf,", "opened or never"}, Draw: bottleSign, Act: b.mine.Beginning(MyBottle)},
	}
	page := func(most int) (blocks []leaves.Block) {
		blocks = []leaves.Block{leaves.Name{Name: "Nothing written down yet"}}
		if b.mine.Lost() {
			blocks = append(blocks, diary.Loud(diary.NotRead))
		}
		return append(blocks, leaves.Grid{Cards: cards, Across: across, Low: low, Most: most, Px: px},
			says("A visit is as good a beginning as a note. You need never have tasted whisky to keep these pages."),
			says("Write with the pen wherever there is a box; every box may stay empty. What you write stays on this tablet until you delete it, through every update."),
			says("What you choose from its lists, InkWhisky ties to its own pages: a distillery to its page and its place on the map, a word to what is told of it."))
	}
	out.Wide, out.Tall = []leaves.Column{{Share: 1, Blocks: page(wideMost)}}, page(tallMost)
	return out
}

// glassSign is a glass with the air round it that its rim needs in a card.
func glassSign(r leaves.Room) []leaves.Mark {
	const air = .05
	return glassIn(usualGlass, 0, r.H*air, r.W, r.H*(1-2*air))
}

// home is the page My whisky opens on: the notes and the visits as one diary, the shelf and the ways on.
func (b *Book) home(at leaves.Link) leaves.Leaf {
	if b.mine.Empty() {
		return b.first()
	}
	const each, share, low, most, rowLow = 6, 1.6, 100, 176, 112
	sorts := []string{MyNote, MyVisit}
	if at.With == MyNote || at.With == MyVisit {
		sorts = []string{at.With}
	}
	all := b.written(sorts...)
	part := leaves.PartOf(len(all), each, at.From)
	out := b.mine.Leaf(subjects[Mine-1], "", back(Nose), b.begins("New note", MyNote), b.begins("New visit", MyVisit), b.begins("New bottle", MyBottle))
	out.Listing = leaves.Listing{Rows: len(all), Wide: each, Tall: each}
	var list []leaves.Block
	if b.mine.Lost() {
		list = append(list, diary.Loud(diary.NotRead))
	}
	if len(b.mine.All(MyNote)) > 0 && len(b.mine.All(MyVisit)) > 0 {
		list = append(list, b.shows(at.With))
	} else {
		list = append(list, bar("Notes and visits", "latest first"))
	}
	if len(all) == 0 {
		list = append(list, says("There is no note yet and no visit."))
	} else {
		list = append(list, leaves.Entries{Rows: b.kept(all[part.From:part.To]), Low: rowLow, Most: most})
	}
	ways := leaves.Items{Rows: b.onward(), Low: low, Most: most}
	strip := b.strip()
	out.Wide = []leaves.Column{{Share: share, Blocks: list}, {Share: 1, Blocks: append(strip[:len(strip):len(strip)], ways)}}
	out.Tall = append(list[:len(list):len(list)], leaves.Split{Parts: []leaves.Column{{Share: 1.25, Blocks: strip}, {Share: 1, Blocks: []leaves.Block{bar("More of yours", ""), ways}}}})
	if len(strip) == 0 {
		out.Wide[1].Blocks = []leaves.Block{bar("More of yours", ""), ways}
		out.Tall = append(list[:len(list):len(list)], bar("More of yours", ""), ways)
	}
	return out
}

// shows are the buttons for what the list has: all of it, the notes or the visits.
func (b *Book) shows(now string) leaves.Choices {
	out := leaves.Choices{Across: 3, Low: 90, Most: 90}
	for _, of := range [][2]string{{"All of it", ""}, {"Notes", MyNote}, {"Visits", MyVisit}} {
		out.Of = append(out.Of, b.among(of[0], "", 0, of[1], of[1] == now))
	}
	return out
}

// strip is the beginning of the shelf; nothing while no bottle stands on it.
func (b *Book) strip() []leaves.Block {
	const across, low, most = 3, 390, 640
	all := b.written(MyBottle)
	if len(all) == 0 {
		return nil
	}
	return []leaves.Block{bar("My bottles", ""), leaves.Draw{What: b.boards(all[:min(len(all), across)], across, 1, false), Low: low, Most: most}}
}

// onward are the ways from the page My whisky opens on, those that lead somewhere.
func (b *Book) onward() (out []leaves.Item) {
	add := func(name, under string, to leaves.Link) {
		out = append(out, leaves.Item{Name: name, Under: under, Act: leaves.To(to)})
	}
	if len(b.mine.All(MyBottle)) > 0 {
		add("The whole shelf", "every bottle to look at", b.mine.Link(ShelfView, 0, ""))
	}
	if len(b.mine.All(MyNote))+len(b.mine.All(MyVisit)) > 0 {
		add("My map", "where you went or wrote of", b.mine.Link(MapView, 0, ""))
	}
	if len(b.mine.All(MyNote)) > 1 {
		add("Side by side", "two or three notes", b.mine.Picking(MyNote, ""))
	}
	add("A copy", "out to files or in from them", b.mine.Link(diary.CopyView, 0, ""))
	return out
}
