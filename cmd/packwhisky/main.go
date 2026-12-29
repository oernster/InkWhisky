// Command packwhisky holds the data built into the app to its published sources (REQUIREMENTS.md 6) and makes the
// photographs. The lists it reads are the ones built in, in internal/infrastructure/packed/data: it changes
// none of them and says what is wrong. Every answer is kept in build/sources, so a second run asks for nothing:
//
//	go run ./cmd/packwhisky
//	go run ./cmd/packwhisky -only photographs
//	go run ./cmd/packwhisky -kept
//
// Before a release it says whether the one protected name under appeal was read lately enough:
//
//	go run ./cmd/packwhisky release
package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"remarkablepro-common/infrastructure/compendium"
	"remarkablepro-common/infrastructure/sources"
	"remarkablepro-common/ui/canvas"

	"inkwhisky/internal/application"
	"inkwhisky/internal/infrastructure/packed"
)

// agent is how the command names itself to the sites it asks.
const agent = "InkWhisky-research/0.1 (https://paperdev.ink/)"

var heads = sources.Heads{
	Photographs: "# Sources of what is built in\n\n`cmd/packwhisky` writes this file from the data built into InkWhisky, so the two always agree.\n[NOTICE.md](NOTICE.md) says what each licence covers.\n\n## Photographs and pictures\n\nEach is made to fit the page and is otherwise unchanged.\n\n| What | Picture | Maker | Licence |\n|---|---|---|---|\n",
	Articles:    "\n## Articles of Wikipedia\n\nQuoted sentences, each held to the revision named.\n\n",
	Pages:       "\n## Laws, papers, tables and other pages\n\n| Source | Terms |\n|---|---|\n",
	Foot:        "\nThe harvests are those of FAO, FAOSTAT, Production: Crops and livestock products, CC BY 4.0. The bottlings are those of Iowa Liquor Products, State of Iowa, CC BY 4.0. Where a distillery stands is told by Wikipedia and Wikidata. The outlines of the countries are those of Natural Earth, public domain.\n",
}

// elsewhere is, for the address by which a law is named, the one its publisher hands its whole text out at.
var elsewhere = map[string]string{
	"https://www.legislation.gov.uk/uksi/2009/2890":                         "https://www.legislation.gov.uk/uksi/2009/2890/data.xht",
	"https://www.legislation.gov.uk/eur/2008/110":                           "https://www.legislation.gov.uk/eur/2008/110/data.xht",
	"https://eur-lex.europa.eu/eli/reg/2019/787/oj":                         "https://publications.europa.eu/resource/cellar/8d641c74-786c-11e9-9f05-01aa75ed71a1.0006.03/DOC_1",
	"https://www.legislation.gov.au/C1901A00009/2026-08-27/2026-08-27/text": "https://www.legislation.gov.au/C1901A00009/2026-08-27/2026-08-27/text/original/epub/OEBPS/document_1/document_1.html",
}

// paper is the address of a paper at Europe PMC and handed that at which it hands out the text.
const (
	paper  = "https://pmc.ncbi.nlm.nih.gov/articles/"
	handed = "https://www.ebi.ac.uk/europepmc/webservices/rest/"
)

func at(address string) (string, error) {
	if to, has := elsewhere[address]; has {
		return to, nil
	}
	if id, is := strings.CutPrefix(address, paper); is {
		return handed + strings.TrimSuffix(id, "/") + "/fullTextXML", nil
	}
	return address, nil
}

// quoted is what of the app is in the words of others.
func quoted(h application.Held) compendium.Quoted {
	return compendium.Quoted{Of: h.Almanac, Also: packed.Figures(h), Heads: heads, Within: compendium.Photographs}
}

func parts(h application.Held, by sources.Holding) []sources.Part {
	return quoted(h).Parts(by, sources.Reading{At: at}, canvas.Whole)
}

func main() {
	if slices.Contains(os.Args[1:], "release") {
		h, err := packed.Load()
		if err == nil {
			err = packed.Releasable(h, time.Now())
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	sources.Command(agent, func(by sources.Holding) ([]sources.Part, error) {
		h, err := packed.Load()
		if err != nil {
			return nil, err
		}
		return parts(h, by), nil
	})
}
