package application

import (
	"strconv"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
)

// both are the blocks of a page that has the same in one column of the landscape layout as in the portrait
// one.
func both(of leaves.Leaf, blocks ...leaves.Block) leaves.Leaf {
	of.Wide, of.Tall = []leaves.Column{{Share: 1, Blocks: blocks}}, blocks
	return of
}

// beside is a page of two columns, which the portrait layout has one over the other.
func beside(of leaves.Leaf, share float64, left, right []leaves.Block) leaves.Leaf {
	of.Wide = []leaves.Column{{Share: share, Blocks: left}, {Share: 1, Blocks: right}}
	of.Tall = flat(left, right)
	return of
}

func flat(of ...[]leaves.Block) (out []leaves.Block) {
	for _, b := range of {
		out = append(out, b...)
	}
	return out
}

// pair is two columns within a page.
func pair(share float64, left, right []leaves.Block) leaves.Split {
	return leaves.Split{Parts: []leaves.Column{{Share: share, Blocks: left}, {Share: 1, Blocks: right}}}
}

// says is some words of the app's own, whole.
func says(words ...string) leaves.Say { return leaves.Say{Words: words, Whole: true} }

func bar(title, right string) leaves.Bar { return leaves.Bar{Title: title, Right: right} }

func figure(n int) string { return strconv.Itoa(n) }

func count(n int, what string) string { return figure(n) + " " + what }

// notKnown stands for whatever no source gives (FR-005).
const notKnown = "not known"

// chosen is a button that puts a dial.
func chosen(label, dial string, to int) leaves.Button {
	return leaves.Button{Label: label, Act: leaves.Put(leaves.Preset{Dial: dial, To: to})}
}

// upTo is a dial from 0 to a last one, by steps of one.
func upTo(last int) dials.Dial {
	return dials.Dial{Most: last, Per: 1, Taps: [][2]int{{max(last, 1), 1}}}
}
