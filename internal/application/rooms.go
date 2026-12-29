package application

import (
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/countries"
	"remarkablepro-common/domain/told"
)

func room(name string, s leaves.Subject, view, id string) compendium.Room {
	return compendium.Room{Name: name, Link: leaves.At(s, view, id)}
}

// rooms are the pages that are of no one thing, by the names that the data gives them.
var rooms = map[string]compendium.Room{
	"scotland":    room("Map of Scotland", World, scotlandView, ""),
	"most":        room("Who has most stills", Distilleries, stillsView, ""),
	"rise":        room("Rise and fall", Distilleries, riseView, ""),
	"ireland":     room("Ireland: the fall", Distilleries, fallView, ""),
	"closed":      room("The closed ones", Distilleries, closedView, ""),
	"registered":  room("Bottlings of a register", Distilleries, registeredView, ""),
	"grains":      room("Grains", Grain, grainsView, ""),
	"crops":       room("Harvests of grain", Grain, cropsView, ""),
	"pot":         room("Pot still, cut open", Stills, potView, ""),
	"column":      room("Column still, cut open", Stills, columnView, ""),
	"safe-ardbeg": room("The spirit safe", Stills, safeView, ""),
	"casks":       room("Casks", Casks, "", ""),
	"hogshead":    room("From barrel to hogshead", Casks, hogsheadView, ""),
	"oaks":        room("Four oaks", Casks, oaksView, ""),
	"oakchem":     room("What is in the oak", Casks, chemistryView, ""),
	"angels":      room("Map of the angels' share", Time, "", ""),
	"years":       room("Eight years in a barrel", Time, yearsView, ""),
	"glow":        room("Colour, year by year", Time, yearsView, "Colour"),
	"left":        room("What is left", Time, leftView, ""),
	"walls":       room("Black walls", Time, wallsView, ""),
	"mixing":      room("Two make less than two", Science, mixingView, ""),
	"home":        room("Two warnings", Science, dangerView, ""),
	"glasses":     room("Glasses", Nose, glassesView, ""),
	"nose":        room("Words for the nose", Nose, "", ""),
	"tears":       room("Tears on the glass", Nose, tearsView, ""),
	"laws":        room("Laws side by side", Kinds, lawsView, ""),
	"five":        room("The five of Scotland", Kinds, fiveView, ""),
	"american":    room("How much of which grain", Kinds, americanView, ""),
	"customs":     room("Customs", History, customsView, ""),
	"barnard":     room("Barnard's round", Barnard, "", ""),
	"dilute":      room("Diluting", Laboratory, diluteView, ""),
	"proof":       room("Strength and proof", Laboratory, proofView, ""),
	"volume":      room("Volumes", Laboratory, volumeView, ""),
	"shape":       room("Wood against whisky", Laboratory, shapeView, ""),
	"loss":        room("What the angels take", Laboratory, lossView, ""),
}

// Pages are the names of the app's own pages, for the check of what the data leads to.
func Pages() (out []string) {
	for name := range rooms {
		out = append(out, name)
	}
	return out
}

// Leads is the way to a page by what the data calls it; the front page for what there is not.
func (b *Book) Leads(ref told.Ref) leaves.Link {
	to, _ := b.pages.Link(ref)
	return to.Link
}

// studied stands for the papers whose figures a subject shows.
const studied = "The papers that Studies names"

// behind is, for each subject, whose words and figures it is told by, for About these figures (FR-004).
var behind = [][]string{
	{wiki, "The Scotch Whisky Regulations 2009, " + ogl, countries.Told},
	{wiki, "Wikidata, CC0", register},
	{wiki, fao, "The Scotch Whisky technical file of the United Kingdom, " + ogl},
	{wiki, drawn},
	{wiki, studied, drawn},
	{studied, wiki},
	{wiki, pubchem, studied},
	{wiki, "Papers on aroma, named at each word", drawn},
	{wiki, "The laws themselves, named on their pages"},
	{"Alfred Barnard, The Whisky Distilleries of the United Kingdom, 1887, public domain", wiki},
	{wiki},
	{"Bureau of Standards, Circular 19, 1924, public domain", studied},
	{"What you wrote down", wiki, outlines},
}
