// Package shot draws the app's screens as the tablet shows them, one of each kind in both layouts. They are the
// pictures in the README, written by cmd/screenshot; they are also how a change to a screen is looked at.
package shot

import (
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/surface"
	data "remarkablepro-common/domain/told"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/leaf"
	"remarkablepro-common/ui/screens"

	"inkwhisky/internal/application"
	"inkwhisky/internal/ui/look"
)

// Screen is a page by the name of its drawing. Over is what the reader has written by then, nil for nothing; Taps
// are the buttons under the page that are tapped there, one after another.
type Screen struct {
	Name string
	At   leaves.Link
	Over *Written
	Taps []string
}

// All are the screens that were drawn before the app was written.
func All(b *application.Book) []Screen {
	see := func(name, ref string) Screen { return Screen{Name: name, At: b.Leads(data.Ref(ref))} }
	home := func(name string, s leaves.Subject) Screen { return Screen{Name: name, At: leaves.At(s, "", "")} }
	return append([]Screen{
		{Name: "front"},
		home("world", application.World), see("scotland", "page/scotland"), see("region", "region/speyside"), see("islands", "region/islands"), see("country", "country/japan"),
		home("distilleries", application.Distilleries), see("sorted", "page/most"), see("talisker", "distillery/talisker-distillery"), see("closed", "distillery/dallas-dhu-distillery"),
		{Name: "bottlings", At: leaves.At(application.Distilleries, application.BottlesView, "ardbeg-distillery")}, {Name: "compare", At: leaves.At(application.Distilleries, application.CompareView, "ardbeg-distillery,lagavulin-distillery,laphroaig-distillery")},
		see("rise", "page/rise"), see("ireland", "page/ireland"), home("barnard", application.Barnard), see("then-now", "plate/bowmore"),
		home("steps", application.Grain), see("step", "step/kiln"), see("grains", "page/grains"), see("grain", "subject/barley"), see("crops", "page/crops"),
		home("stills", application.Stills), see("pot", "page/pot"), see("column", "page/column"), see("safe", "page/safe-ardbeg"),
		see("glasses", "page/glasses"), home("words", application.Nose), see("word", "word/sweet-vanilla"), see("tears", "page/tears"),
		home("styles", application.Kinds), see("style", "kind/pot-still"), see("law", "page/laws"), see("law-one", "law/scotch"), see("five", "page/five"), see("american", "page/american"),
		home("casks", application.Casks), see("cask", "cask/parts"), see("hogshead", "page/hogshead"), see("oaks", "page/oaks"), see("chemistry", "page/oakchem"),
		home("angels", application.Time), see("years", "page/years"), see("colour", "page/glow"), see("shrank", "page/left"), see("walls", "page/walls"),
		home("science", application.Science), see("subject", "subject/copper"), see("molecule", "molecule/cis-whisky-lactone"), see("mixing", "page/mixing"), see("study", "study/crampton1908"), {Name: "table", At: leaves.At(application.Science, application.TableView, "years-average")}, see("warnings", "page/home"),
		home("history", application.History), see("moment", "moment/nearest-green-is-named"), see("fire", "moment/fire-in-the-liberties-of-dublin"),
		{Name: "people", At: leaves.At(application.History, compendium.PeopleView, "")}, see("person", "person/taketsuru"), see("customs", "page/customs"), see("custom", "custom/quaich"),
		home("laboratory", application.Laboratory), see("dilute", "page/dilute"), see("proof", "page/proof"), see("volume", "page/volume"), see("shape", "page/shape"), see("loss", "page/loss"),
	}, Mine()...)
}

// Fresh are the instruments as they first start.
type Fresh struct{}

func (Fresh) Read() (application.Settings, error) { return nil, nil }
func (Fresh) Write(application.Settings) error    { return nil }

// Draw draws the screens over what is built in whose names are wanted. What had no room in one is logged.
func Draw(held application.Held, today func() dates.Date, about screens.About, pictures atlas.Pictures, log logging.Logger, wants func(name string) bool) ([]shots.Shot, error) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		return nil, err
	}
	var out []shots.Shot
	painters := look.Painters(fonts, about, pictures)
	for l, p := range map[surface.Layout]*leaf.Painter{surface.Landscape: painters.Landscape, surface.Portrait: painters.Portrait} {
		for _, s := range All(Over(held, Written{}, today, log)) {
			if !wants(s.Name) {
				continue
			}
			of := leaf.Shown(s.Desk(held, today, log), p, "")
			for _, words := range of.Cut {
				log.Printf("%s, %s: no room for %q", s.Name, l, words)
			}
			out = append(out, shots.Of("inkwhisky", s.Name, l, of.Frame))
		}
	}
	return out, nil
}

// Book is the app over what the reader has written by then.
func (s Screen) Book(held application.Held, today func() dates.Date, log logging.Logger) *application.Book {
	over := Written{}
	if s.Over != nil {
		over = *s.Over
	}
	return Over(held, over, today, log)
}

// Desk is the screen's own with its page open. It panics where a button to tap is not there: a defect of Taps.
func (s Screen) Desk(held application.Held, today func() dates.Date, log logging.Logger) *leaves.Desk {
	d := leaves.Open(s.Book(held, today, log), Fresh{}, shots.Nowhere[leaves.Page]{}, &shots.Notebooks{}, log)
	if s.At.Subject != 0 {
		d.Do(leaves.To(s.At))
	}
	for _, label := range s.Taps {
		of, _ := d.Leaf()
		i := slices.IndexFunc(of.Foot, func(b leaves.Button) bool { return b.Label == label })
		if i < 0 {
			panic(strings.Join([]string{s.Name, "has no button", label}, " "))
		}
		d.Do(of.Foot[i].Act)
	}
	return d
}
