package application

import (
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/told"
)

// The views of Stills.
const (
	potView    = "pot"
	columnView = "column"
	safeView   = "safe"
)

// noPlan stands under every drawing of a still: the app guides no distilling.
const noPlan = "A drawing to understand, not to build from. No maker's still, no measures."

func (b *Book) stills(at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.copperwork(), true
	case potView:
		return b.potPage(), true
	case columnView:
		return b.columnPage(), true
	case safeView:
		return b.safePage(), true
	}
	return leaves.Leaf{}, false
}

const coffeyStill = "moment/the-still-of-aeneas-coffey"

// face is the first photograph of what a Ref names.
func (b *Book) face(ref told.Ref) leaves.Picture {
	return b.pages.Picture(b.Almanac.One(ref).Photographs[0])
}

// copperwork is what the subject opens on (FR-047).
func (b *Book) copperwork() leaves.Leaf {
	cards := []leaves.Card{
		{Name: "Pot still", Under: []string{"one batch after another"}, Picture: b.face("subject/pot-still"), Act: leaves.To(leaves.At(Stills, potView, ""))},
		{Name: "Column still", Under: []string{"without a stop"}, Picture: b.face("subject/column-still"), Act: leaves.To(leaves.At(Stills, columnView, ""))},
		{Name: "Spirit safe", Under: []string{"seen, not touched"}, Picture: b.face("subject/spirit-safe"), Act: leaves.To(leaves.At(Stills, safeView, ""))},
		{Name: "Worm", Under: []string{"a coil in cold water; this one in Madagascar"}, Picture: b.face("subject/condenser"), Act: b.pages.Act("subject/condenser")},
		{Name: "Copper", Under: []string{"what the metal takes away"}, Draw: stillSign, Act: b.pages.Act("subject/copper")},
		{Name: "Who has most", Under: []string{"sorted by stills"}, Draw: stillCrowd, Act: b.pages.Act("page/most")},
	}
	page := func(across int) []leaves.Block {
		return []leaves.Block{leaves.Grid{Cards: cards, Across: across, Low: 330, Px: 40}, leaves.Say{Words: b.tell("subject/pot-still", coffeyStill), Most: 3}}
	}
	return leaves.Leaf{
		Title: subjects[Stills-1], Kind: compendium.Sourced, Credit: "Words: " + wiki + ". " + eachOwn, Wide: []leaves.Column{{Share: 1, Blocks: page(3)}}, Tall: page(2),
		Foot: []leaves.Button{b.leads("Aeneas Coffey", "person/coffey"), b.leads("Distillation", "subject/distillation"), b.leads("Vapour and copper", "subject/reflux")},
	}
}

// cutOpen is the page of a drawing beside a photograph and words.
func (b *Book) cutOpen(title string, draw leaves.Drawing, key leaves.Key, shown told.Ref, words []string, more []leaves.Block, foot ...leaves.Button) leaves.Leaf {
	photo := b.Almanac.One(shown).Photographs[0]
	left := []leaves.Block{leaves.Draw{What: draw, Low: 640, Weight: 1, Most: 1000}, key}
	plan := leaves.Note{Words: noPlan}
	return leaves.Leaf{
		Title: title, Kind: compendium.Schematic, Credit: "Words: " + wiki + ". " + drawn + " " + b.pages.Credit(nil, photo), Middle: back(Stills),
		Wide: []leaves.Column{{Share: 1.4, Blocks: left}, {Share: 1, Blocks: flat(b.pages.Shot(photo, 300, 0, 1), []leaves.Block{leaves.Say{Words: words}, plan}, more)}},
		Tall: flat(left, []leaves.Block{pair(.8, b.pages.Shot(photo, 300, 460, 0), []leaves.Block{leaves.Say{Words: words, Most: 4}}), plan}, more), Foot: foot,
	}
}

func (b *Book) potPage() leaves.Leaf {
	key := leaves.Key{Across: 3, Rows: []leaves.Keyed{{Fill: vapourFill, Words: "vapour"}, {Fill: washFill, Words: "wash"}, {Fill: waterFill, Words: "cold water"}, {Fill: spiritFill, Words: "liquid again"}, {Fill: copperFill, Words: "copper"}}}
	return b.cutOpen("Pot still", potStill, key, "subject/pot-still", b.tell("subject/pot-still", "subject/copper"), b.pages.See("", "subject/pot-still", "subject/reflux", "distillery/dallas-dhu-distillery"), b.leads("Copper", "subject/copper"), b.leads("Who has most", "page/most"))
}

func (b *Book) columnPage() leaves.Leaf {
	key := leaves.Key{Across: 2, Rows: []leaves.Keyed{{Fill: vapourFill, Words: "vapour, going up"}, {Fill: leaves.Fill{Hue: leaves.Yellow}, Words: "wash, coming down"}, {Fill: spiritFill, Words: "spirit"}, {Fill: plateFill, Words: "plates"}}}
	return b.cutOpen("Column still", columnStill, key, "subject/column-still", b.tell("subject/column-still", coffeyStill), b.pages.See("", "subject/column-still", coffeyStill), b.leads("Aeneas Coffey", "person/coffey"), b.leads("Grain whisky", "kind/grain"))
}

// safePage is the spirit safe with the one of Glenkinchie and one of Ardbeg (FR-049).
func (b *Book) safePage() leaves.Leaf {
	shots := b.one(subject, "spirit-safe").Photographs
	draw := leaves.Draw{What: spiritSafe, Low: 360, Weight: 1, Most: 560}
	say := []leaves.Block{leaves.Say{Words: b.tell("subject/spirit-safe")}}
	see := b.pages.See("", "page/pot", "moment/the-excise-act", "distillery/glenkinchie-distillery", "distillery/ardbeg-distillery")
	return leaves.Leaf{
		Title: "Spirit safe", Kind: compendium.Sourced, Credit: "Words: " + wiki + ". " + drawn + " " + b.pages.Credit(nil, shots[0]), Middle: back(Stills),
		Wide: []leaves.Column{{Share: 1, Blocks: b.pages.Shot(shots[0], 500, 0, 1)}, {Share: 1, Blocks: flat([]leaves.Block{draw}, say, see)}},
		Tall: flat(b.pages.Shot(shots[0], 500, 0, 1.4), []leaves.Block{draw}, say, see), Foot: []leaves.Button{b.leads("The safe on its own page", "subject/spirit-safe")},
	}
}
