package application

import (
	"slices"

	"remarkablepro-common/application/leaves"
)

// lifted is a word that stands over a glass: what a tap on it does, nothing for a word the app has no page of. Loud
// ones are filled.
type lifted struct {
	name string
	act  leaves.Act
	loud bool
}

// loudFill is what fills a loud word.
var loudFill = leaves.Fill{Hue: leaves.Yellow}

// How the words over a glass are set.
const (
	wordPx, wordLeast = 40, 34
	wordPad, wordGap  = 28, 14
	wordHigh          = 90
	wordEdge          = 5
)

func wordWide(r leaves.Room, w lifted, px int) float64 {
	return r.Width(w.name, px, leaves.Bold) + 2*wordPad
}

// boxedWords are words of a row, each in its box, about the height y from x on.
func boxedWords(r leaves.Room, of []lifted, px int, x, y float64) (out []leaves.Mark) {
	const drop = 14
	for _, t := range of {
		w, fill := wordWide(r, t, px), white
		if t.loud {
			fill = loudFill
		}
		out = append(out, leaves.Box(x, y-wordHigh/2+4, w, wordHigh-8, fill, wordEdge), leaves.Text{Words: t.name, X: x + w/2, Y: y + drop, Px: px, Looks: leaves.Bold, Anchor: leaves.Middle})
		if t.act.Does() {
			out = append(out, leaves.Tap{X: x, Y: y - wordHigh/2, W: w, H: wordHigh, Act: t.act})
		}
		x += w + wordGap
	}
	return out
}

// inRows are words in rows, the first of which is the first of them; room is how wide a row may be.
func inRows(r leaves.Room, of []lifted, px int, room func(row int) float64) [][]lifted {
	rows, taken := [][]lifted{nil}, 0.0
	for _, t := range of {
		if taken > 0 && taken+wordWide(r, t, px) > room(len(rows)) {
			rows, taken = append(rows, nil), 0
		}
		rows[len(rows)-1] = append(rows[len(rows)-1], t)
		taken += wordWide(r, t, px) + wordGap
	}
	return rows
}

// andMore stands where words are left out for want of room.
const andMore = "and more, all under Choose words"

// over has words rise from a glass, the last of them in the lowest row (FR-067). The glass is how a drawing of one
// stands in a box and tallest how high it may be. Those that do not fit at the least size are left out at the top, which is said there.
func over(glass func(x, y, w, h float64) []leaves.Mark, tallest float64, of []lifted) leaves.Drawing {
	return func(r leaves.Room) []leaves.Mark {
		const share, most, usual, slack = .4, .62, 320, .2
		low := min(r.H*share, usual)
		var out []leaves.Mark
		upward := slices.Clone(of)
		slices.Reverse(upward)
		var rows [][]lifted
		size := wordPx
		fits := int((r.H - low) / (wordHigh + wordGap))
		for ; size >= wordLeast; size -= 2 {
			rows = inRows(r, upward, size, func(row int) float64 { return r.W * (1 - slack/float64(row)) })
			if len(rows) <= fits {
				break
			}
		}
		size = max(size, wordLeast)
		over := 0.0 // the room that saying so takes at the top
		if len(rows) > fits {
			rows, over = rows[:max(fits-1, 1)], wordHigh
			out = append(out, leaves.Text{Words: andMore, X: r.W / 2, Y: wordHigh / 2, Px: wordLeast, Looks: leaves.Slanted, Anchor: leaves.Middle})
		}
		if left := r.H - over - float64(len(rows))*2*wordHigh; left > low {
			low = max(low, min(left, r.H*most, tallest))
		}
		out = append(out, glass(r.W/2-low/2, r.H-low, low, low)...)
		step := min((r.H-over-low)/float64(max(len(rows), 1)), 2*wordHigh)
		for i, row := range rows {
			slices.Reverse(row)
			long := float64(len(row)-1) * wordGap
			for _, t := range row {
				long += wordWide(r, t, size)
			}
			out = append(out, boxedWords(r, row, size, (r.W-long)/2, r.H-low-step*(float64(i)+.5))...)
		}
		return out
	}
}

// beyond has words beside a glass, for a room that is wide and low.
func beyond(glass func(x, y, w, h float64) []leaves.Mark, of []lifted) leaves.Drawing {
	return func(r leaves.Room) []leaves.Mark {
		const share, apart = .2, 30
		wide := r.W * share
		out := glass(0, 0, wide, r.H)
		within := r
		within.W = r.W - wide - apart
		fits := max(1, int(r.H/wordHigh))
		var rows [][]lifted
		size := wordPx
		for ; size >= wordLeast; size -= 2 {
			if rows = inRows(within, of, size, func(int) float64 { return within.W }); len(rows) <= fits {
				break
			}
		}
		size = max(size, wordLeast)
		high := r.H
		if len(rows) > fits {
			rows, high = rows[:max(fits-1, 1)], r.H-wordHigh
			out = append(out, leaves.Text{Words: andMore, X: wide + apart, Y: r.H - wordHigh/2, Px: wordLeast, Looks: leaves.Slanted})
		}
		step := min(high/float64(max(len(rows), 1)), wordHigh+wordGap)
		top := (high - step*float64(len(rows))) / 2
		for i, row := range rows {
			out = append(out, boxedWords(r, row, size, wide+apart, top+step*(float64(i)+.5))...)
		}
		return out
	}
}
