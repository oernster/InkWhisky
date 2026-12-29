package application

import (
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"
)

// finds are the sorts that Find finds under each subject.
var finds = map[leaves.Subject][]string{
	World: {country, region}, Distilleries: {distillery}, Grain: {step}, Casks: {cask}, Science: {subject, molecule, study}, Nose: {word}, Kinds: {kind, law}, Barnard: {plate},
	History: {almanac.MomentSort, almanac.PersonSort, custom},
}

// alone are the pages under each subject that are of no one thing, which Find finds by their titles.
var alone = map[leaves.Subject][]string{
	World: {scotlandView}, Distilleries: {stillsView, riseView, fallView, closedView, registeredView}, Grain: {grainsView, cropsView}, Stills: {potView, columnView, safeView}, Casks: {hogsheadView, oaksView, chemistryView},
	Time: {yearsView, leftView, wallsView}, Science: {mixingView, dangerView}, Nose: {glassesView, tearsView}, Kinds: {lawsView, fiveView, americanView}, Laboratory: {diluteView, proofView, volumeView, shapeView, lossView},
}

// FindTitle stands over the search.
func (b *Book) FindTitle() string { return "Find anything in InkWhisky" }

// Entries are what Find finds under a subject (FR-014).
func (b *Book) Entries(of leaves.Subject) []leaves.Entry {
	if of == Mine {
		return b.mine.Entries()
	}
	things := b.pages.Entries(finds[of]...)
	for i := range things {
		things[i].Within = b.Almanac.One(told.Ref(things[i].Key)).Says()
	}
	return append(leaves.PagesOf(b, of, alone[of]...), things...)
}
