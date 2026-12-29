package application

import (
	"cmp"
	"fmt"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/told"

	"inkwhisky/internal/domain/trade"
)

var (
	openFill = leaves.Fill{Hue: leaves.Green}
	shutFill = leaves.Fill{Hue: leaves.Red, Pattern: "up"}
)

// upAndDown is a bar for each ten years: what was founded over the line of years, what closed under it.
func upAndDown(of []trade.Decade, labelled int) leaves.Drawing {
	return func(r leaves.Room) (out []leaves.Mark) {
		const px, gap, head, edge, margin, drop = 32, 64, 45, 4, 3, 12
		up, down := 0, 0
		for _, d := range of {
			up, down = max(up, d.Founded), max(down, d.Shut)
		}
		each := r.W / float64(len(of))
		unit := (r.H - gap - 2*head) / float64(up+down)
		mid := head + float64(up)*unit
		number := func(n int, x, y float64) leaves.Mark {
			return leaves.Text{Words: figure(n), X: x, Y: y, Px: px, Looks: leaves.Bold, Anchor: leaves.Middle}
		}
		for i, d := range of {
			x := each * float64(i)
			if d.Founded > 0 {
				h := float64(d.Founded) * unit
				out = append(out, leaves.Box(x+margin, mid-h, each-2*margin, h, openFill, edge), number(d.Founded, x+each/2, mid-h-drop+2))
			}
			if d.Shut > 0 {
				h := float64(d.Shut) * unit
				out = append(out, leaves.Box(x+margin, mid+gap, each-2*margin, h, shutFill, edge), number(d.Shut, x+each/2, mid+gap+h+px))
			}
			if d.From%labelled == 0 {
				out = append(out, leaves.Text{Words: figure(d.From), X: x + each/2, Y: mid + gap/2 + drop, Px: px, Anchor: leaves.Middle})
			}
		}
		return append(out, leaves.Line(0, mid, r.W, mid, edge, ""), leaves.Line(0, mid+gap, r.W, mid+gap, edge, ""))
	}
}

// rise is Scotland's distilleries by the ten years they were founded and closed in (FR-038).
func (b *Book) rise() leaves.Leaf {
	const often, seldom = 20, 40
	of := b.Roll.Decades(trade.Scotland)
	open, shut := 0, 0
	for _, d := range of {
		open, shut = open+d.Founded, shut+d.Shut
	}
	key := leaves.Key{Across: 2, Rows: []leaves.Keyed{{Fill: openFill, Words: "founded: " + figure(open) + " that work now"}, {Fill: shutFill, Words: "closed: " + figure(shut) + " that are gone"}}}
	rest := []leaves.Block{
		leaves.Say{Words: b.tell("moment/stills-fall-silent", "moment/brora-wakes")},
		leaves.Note{Words: "Each bar is ten years of Scotland, from one list. When those that closed were founded the list does not say; those with no year are left out."},
	}
	page := func(labelled int) []leaves.Block {
		return append([]leaves.Block{key, leaves.Draw{What: upAndDown(of, labelled), Low: 520, Weight: 1, Most: 1100}}, rest...)
	}
	return leaves.Leaf{
		Title: "Rise and fall", Kind: compendium.Sourced, Credit: "Words: " + wiki + ": List of whisky distilleries in Scotland.", Middle: back(Distilleries),
		Wide: []leaves.Column{{Share: 1, Blocks: page(often)}}, Tall: page(seldom),
		Foot: []leaves.Button{way("Ireland: the fall", Distilleries, fallView, ""), way("The closed ones", Distilleries, closedView, "")},
	}
}

// counted are the distilleries of Ireland in three years, as the sentence of the moment gives them; packed's own
// check holds them to it.
var counted = []struct{ year, n int }{{1779, 1228}, {1790, 246}, {1821, 32}}

// dotted has a dot for every distillery of those years.
func dotted(r leaves.Room) (out []leaves.Mark) {
	const left, least, gap, px, small, share, edge, fewest, most = 200, 110, 34, 44, 40, .36, 2, 30, 100
	side, across := 0.0, fewest
	high := func(n int) float64 { return max(float64((n+across-1)/across)*side, least) }
	for ; across < most; across++ {
		side = (r.W - left - 8) / float64(across)
		total := float64(len(counted)-1) * gap
		for _, c := range counted {
			total += high(c.n)
		}
		if total <= r.H {
			break
		}
	}
	top := 0.0
	for i, c := range counted {
		fill := leaves.Fill{Hue: leaves.Yellow}
		if i == len(counted)-1 {
			fill.Hue = leaves.Red
		}
		out = append(out, leaves.Text{Words: figure(c.year), Y: top + px, Px: px, Looks: leaves.Bold}, leaves.Text{Words: leaves.Exact(float64(c.n)), Y: top + 2*px, Px: small})
		for k := range c.n {
			out = append(out, leaves.Disc{X: left + side*(float64(k%across)+.5), Y: top + side*(float64(k/across)+.5), R: side * share, Fill: fill, Edge: edge})
		}
		top += high(c.n) + gap
	}
	return out
}

// fall is Ireland's distilleries between 1779 and 1821 (FR-038).
func (b *Book) fall() leaves.Leaf {
	const fell = "moment/irish-distilleries-fall-away"
	now := b.Roll.Of("Ireland", false)
	return both(leaves.Leaf{
		Title: "Ireland: the fall", Kind: compendium.Sourced, Credit: "Words: " + wiki + ".", Middle: way("Rise and fall", Distilleries, riseView, ""),
		Foot: []leaves.Button{{Label: "On the line of years", Act: b.pages.Act(fell)}},
	}, append([]leaves.Block{
		leaves.Draw{What: dotted, Low: 560, Weight: 1, Most: 1200}, leaves.Say{Words: b.tell(fell, "moment/cooley-begins")},
		leaves.Note{Words: fmt.Sprintf("A dot is one distillery. The %d of %d are red. A list of Wikipedia now has %d that work.", counted[2].n, counted[2].year, len(now))},
	}, b.pages.See("", "country/ireland", "distillery/cooley-distillery")...)...)
}

// closed are those that a list says are gone, the last to close first (FR-038).
func (b *Book) closed(from int) leaves.Leaf {
	l := compendium.List{Title: "The closed ones", Credit: "Words: " + wiki + ": lists of the distilleries of Scotland and of Ireland.", First: 210, Middle: way("Rise and fall", Distilleries, riseView, "")}
	for _, e := range b.Roll.Shutting() {
		if !e.Gone {
			continue
		}
		row := leaves.Item{Before: cmp.Or(e.Closed, "no year"), Name: e.Name, Under: cmp.Or(e.Place, e.Region)}
		if row.Under == "" || row.Under == e.Name {
			row.Under = e.Land
		} else {
			row.Under += ", " + e.Land
		}
		if e.Distillery != "" {
			row.Act = b.pages.Act(told.Ref(distillery + "/" + e.Distillery))
		}
		l.Rows = append(l.Rows, row)
	}
	return l.Leaf(from)
}
