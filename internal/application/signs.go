package application

import (
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"

	"inkwhisky/internal/domain/strength"
)

// The signs of the five instruments, each a small drawing of what it does.

func diluteSign(r leaves.Room) []leaves.Mark {
	const holds, half, full = 160, 50, 100
	foot, w := r.H-8, r.W*.2
	fills := []leaves.Fill{washFill, addedWater}
	out := poursInto(r.W*.28, foot, w, r.H-24, holds, []leaves.Year{{Value: full}}, fills)
	out = append(out, poursInto(r.W*.72, foot, w, r.H-24, holds, []leaves.Year{{Value: full}, {Value: half}}, fills)...)
	return append(out, compendium.Arrow([][2]float64{{r.W * .42, r.H * .55}, {r.W * .58, r.H * .55}}, 8)...)
}

func proofSign(r leaves.Room) (out []leaves.Mark) {
	const pad, half = 8, 24
	high := r.H - 2*pad
	level := pad + high*.6
	for i, marks := range []int{5, 10, 9} {
		x := r.W * (.25 + .25*float64(i))
		out = append(out, leaves.Box(x-half, pad, 2*half, high, white, 6), leaves.Box(x-half, level, 2*half, high*.4, washFill, 6))
		for k := 1; k < marks; k++ {
			y := pad + high*float64(k)/float64(marks)
			out = append(out, leaves.Line(x-half, y, x-half-18, y, 4, ""))
		}
	}
	return append(out, leaves.Line(r.W*.16, level, r.W*.84, level, 6, leaves.Red))
}

func volumeSign(r leaves.Room) []leaves.Mark {
	const larger = strength.ImperialGallon * 1.06
	out := poursInto(r.W*.3, r.H-8, r.W*.24, r.H-20, larger, []leaves.Year{{Value: strength.USGallon}}, []leaves.Fill{maltFill})
	return append(out, poursInto(r.W*.7, r.H-8, r.W*.24, r.H-20, larger, []leaves.Year{{Value: strength.ImperialGallon}}, []leaves.Fill{grainFill})...)
}

func shapeSign(r leaves.Room) (out []leaves.Mark) {
	const shape, edge = .74, 5
	tall := min(r.H*.92, r.W*.42)
	for i, part := range []float64{.5, .7, .95} {
		out = append(out, barrel(r.W*(.17+.3*float64(i)), r.H-14, tall*part*shape, tall*part, 0, woodFill, edge)...)
	}
	return out
}

func lossSign(r leaves.Room) []leaves.Mark {
	const level = .8
	return barrel(r.W/2, r.H-22, r.H*.66, r.H*.88, level, maltFill, 6)
}
