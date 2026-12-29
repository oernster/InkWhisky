package application

import (
	"math"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
)

// The app's own drawings. None is a plan to build from: no measure, no joint, no fire, no heat, no time.

var (
	white      = leaves.Fill{Hue: leaves.White}
	washFill   = leaves.Fill{Hue: leaves.Yellow, Pattern: "dots"}
	vapourFill = leaves.Fill{Hue: leaves.Cyan, Pattern: "waves"}
	copperFill = leaves.Fill{Hue: leaves.Orange}
	waterFill  = leaves.Fill{Hue: leaves.Blue, Pattern: "level"}
	spiritFill = leaves.Fill{Hue: leaves.Green}
	plateFill  = leaves.Fill{Hue: leaves.Orange, Pattern: "up"}
	rackFill   = leaves.Fill{Hue: leaves.Yellow}
)

// frame is the part of a drawing's own grid that is to fill a room: from its left and top to its right and foot.
type frame [4]float64

// The frames of the stills: all of it; the sign for one.
var (
	potWhole = frame{4, 6, 96, 94}
	potSign  = frame{4, 6, 72, 92}
	grid     = frame{0, 0, 100, 100}
	safeGrid = frame{0, 0, 100, 62}
)

// fitted is how a frame stands in a room: its scale with a way from its grid to the room.
func fitted(x, y, w, h float64, of frame) (float64, func(a, b float64) [2]float64) {
	s := min(w/(of[2]-of[0]), h/(of[3]-of[1]))
	dx, dy := x+(w-s*(of[2]-of[0]))/2-of[0]*s, y+(h-s*(of[3]-of[1]))/2-of[1]*s
	return s, func(a, b float64) [2]float64 { return [2]float64{dx + a*s, dy + b*s} }
}

func scaled(of [][2]float64, x, y, w, h float64, in frame) (out [][2]float64) {
	_, at := fitted(x, y, w, h, in)
	for _, p := range of {
		out = append(out, at(p[0], p[1]))
	}
	return out
}

// below is the part of an area under a height; above that over it.
func below(of [][2]float64, y float64) [][2]float64 { return cut(of, y, 1) }

func above(of [][2]float64, y float64) [][2]float64 { return cut(of, y, -1) }

func cut(of [][2]float64, y, side float64) (out [][2]float64) {
	in := func(p [2]float64) bool { return side*(p[1]-y) >= 0 }
	for i, p := range of {
		q := of[(i+1)%len(of)]
		if in(p) {
			out = append(out, p)
		}
		if in(p) != in(q) {
			out = append(out, [2]float64{p[0] + (q[0]-p[0])*(y-p[1])/(q[1]-p[1]), y})
		}
	}
	return out
}

// pot is the outline of a pot still with its neck and arm, on a grid of a hundred.
func pot() [][2]float64 {
	return compendium.Curve(
		[][2]float64{{16, 90}, {6, 84}, {6, 62}, {19, 52}}, [][2]float64{{19, 52}, {25, 47}, {24, 36}, {25.5, 22}}, [][2]float64{{25.5, 22}, {26, 12}, {30, 9}, {38, 10}}, [][2]float64{{70, 15}, {70, 20.5}, {40, 17}},
		[][2]float64{{40, 17}, {34.5, 16.5}, {34.2, 21}, {34.5, 26}}, [][2]float64{{34.5, 26}, {36, 38}, {36, 47}, {41, 52}}, [][2]float64{{41, 52}, {54, 62}, {54, 84}, {44, 90}})
}

// besides is the room a drawing leaves at both its sides for the names of its parts.
func besides(r leaves.Room, side float64, of frame, draw func(s float64, at func(a, b float64) [2]float64) ([]leaves.Mark, []leaves.Label)) []leaves.Mark {
	const margin, gap = 20, 16
	s, at := fitted(side, 0, r.W-2*side, r.H, of)
	marks, labels := draw(s, at)
	return append(marks, leaves.Named(r, labels, margin, r.H-margin, side-gap)...)
}

// box is a rectangle of a drawing's grid.
func box(s float64, at [2]float64, w, h float64, fill leaves.Fill, edge float64) leaves.Mark {
	return leaves.Box(at[0], at[1], w*s, h*s, fill, edge)
}

// potStill is one cut open: copper, wash, vapour, cold water (FR-048).
func potStill(r leaves.Room) []leaves.Mark {
	return besides(r, 235, potWhole, func(s float64, at func(a, b float64) [2]float64) ([]leaves.Mark, []leaves.Label) {
		pts := scaled(pot(), 235, 0, r.W-2*235, r.H, potWhole)
		ring := append(append([][2]float64(nil), pts...), pts[0])
		wall := max(10, 1.8*s)
		out := []leaves.Mark{leaves.Poly{At: ring, Edge: wall + 6}, leaves.Poly{At: ring, Edge: wall, Ink: leaves.Orange}, compendium.Area(pts, vapourFill, 0), compendium.Area(below(pts, at(0, 68)[1]), washFill, 4)}
		out = append(out, box(s, at(70, 12), 14, 9, leaves.Fill{Hue: leaves.Cyan}, 5), box(s, at(70, 21), 14, 46, waterFill, 5))
		for i := range 4 {
			out = append(out, box(s, at(72+3*float64(i), 21), 1.6, 46, leaves.Fill{Hue: leaves.Cyan}, 3))
		}
		out = append(out, box(s, at(70, 67), 14, 6, spiritFill, 5))
		out = append(out, compendium.Pipe([][2]float64{at(77, 73), at(77, 84), at(92, 84)}, leaves.Green, max(6, 1.8*s))...)
		return out, []leaves.Label{
			{Words: "neck", To: at(30, 34)}, {Words: "vapour", To: at(30, 60)}, {Words: "copper", To: at(8.7, 72)}, {Words: "wash, warmed", To: at(20, 82)},
			{Words: "lyne arm", Right: true, To: at(56, 15.5)}, {Words: "condenser", Right: true, To: at(77, 44)}, {Words: "what runs off", Right: true, To: at(88, 84)},
		}
	})
}

// columnStill is one with its two columns: what rises, what falls; shelves are drawn and not counted (FR-048).
func columnStill(r leaves.Room) []leaves.Mark {
	return besides(r, 215, grid, func(s float64, at func(a, b float64) [2]float64) ([]leaves.Mark, []leaves.Label) {
		const shelves, apart = 9, 8.2
		var out []leaves.Mark
		wide := max(6, 1.2*s)
		wash := [][2]float64{at(73, 2)}
		for i := range shelves {
			x := 82.0
			if i%2 == 1 {
				x = 64
			}
			wash = append(wash, at(x, 13+float64(i)*apart))
		}
		wash = append(wash, at(73, 86), at(73, 96), at(49, 96), at(49, 4), at(27, 4), at(27, 11))
		for _, left := range []float64{14, 60} {
			out = append(out, box(s, at(left, 8), 26, 82, vapourFill, 7))
			for i := range shelves {
				off := 5.0
				if i%2 == 1 {
					off = 0
				}
				out = append(out, box(s, at(left+off, 16+float64(i)*apart), 21, 1.5, plateFill, 3))
			}
		}
		out = append(out, compendium.Pipe(wash, leaves.Yellow, wide)...)
		out = append(out, compendium.Pipe([][2]float64{at(27, 90), at(27, 96), at(8, 96)}, leaves.White, wide)...)
		out = append(out, compendium.Pipe([][2]float64{at(40, 12), at(45, 12), at(45, 86), at(60, 86)}, leaves.Cyan, wide)...)
		out = append(out, compendium.Pipe([][2]float64{at(86, 17), at(97, 17), at(97, 40)}, leaves.Green, wide)...)
		out = append(out, compendium.Arrow([][2]float64{at(3, 84), at(14, 84)}, 9)...)
		return out, []leaves.Label{
			{Words: "analyser", To: at(27, 30)}, {Words: "steam goes in", To: at(6, 84)}, {Words: "what is left", To: at(14, 96)},
			{Words: "spirit", Right: true, To: at(97, 24)}, {Words: "rectifier", Right: true, To: at(81, 47)}, {Words: "vapour", Right: true, To: at(45, 60)}, {Words: "wash", Right: true, To: at(49, 74)},
		}
	})
}

// spiritSafe is a glass box with a lock (FR-049).
func spiritSafe(r leaves.Room) []leaves.Mark {
	return besides(r, 205, safeGrid, func(s float64, at func(a, b float64) [2]float64) ([]leaves.Mark, []leaves.Label) {
		out := []leaves.Mark{box(s, at(4, 54), 92, 6, leaves.Fill{Hue: leaves.Yellow, Pattern: "up"}, 5), box(s, at(8, 12), 84, 42, rackFill, 6)}
		for i := range 3 {
			left := 12 + float64(i)*26.5
			mid := left + 11.5
			out = append(out, box(s, at(left, 18), 23, 31, white, 5), box(s, at(mid-1.2, 2), 2.4, 22, copperFill, 4), leaves.Poly{At: [][2]float64{at(mid, 24), at(mid, 38)}, Edge: max(5, s), Ink: leaves.Cyan})
			bowl := scaledBy(at, compendium.Curve([][2]float64{{mid - 7, 36}, {mid - 6, 46}, {mid + 6, 46}, {mid + 7, 36}}))
			out = append(out, compendium.Area(bowl, leaves.Fill{Hue: leaves.Cyan}, 5))
		}
		lock := at(50, 49)
		out = append(out, leaves.Poly{At: compendium.Oval(lock[0], lock[1], 2.4*s, 3.4*s, 180, 360), Edge: max(5, s)}, box(s, at(46.4, 49), 7.2, 6, leaves.Fill{Hue: leaves.Red}, 5), leaves.Disc{X: lock[0], Y: lock[1] + 2.7*s, R: .9 * s, Fill: leaves.Fill{Hue: leaves.Black}})
		return out, []leaves.Label{{Words: "from the still", To: at(23.5, 8)}, {Words: "glass", To: at(16, 30)}, {Words: "spirit", Right: true, To: at(76.5, 41)}, {Words: "lock", Right: true, To: at(53, 53)}}
	})
}

func scaledBy(at func(a, b float64) [2]float64, of [][2]float64) (out [][2]float64) {
	for _, p := range of {
		out = append(out, at(p[0], p[1]))
	}
	return out
}

// stillSign is a pot still of copper with its condenser, the sign for copper.
func stillSign(r leaves.Room) []leaves.Mark {
	in := frame{6, 7, 78, 92}
	s, at := fitted(0, 0, r.W, r.H, in)
	return []leaves.Mark{compendium.Area(scaled(pot(), 0, 0, r.W, r.H, in), copperFill, 7), box(s, at(69, 14), 9, 60, white, 6), leaves.Poly{At: [][2]float64{at(73.5, 74), at(73.5, 90)}, Edge: 6}}
}

// stillCrowd are rows of small stills, the sign for who has most.
func stillCrowd(r leaves.Room) (out []leaves.Mark) {
	const across, gap = 8, 4
	rows := []int{8, 5, 3}
	each, h := r.W/across, r.H/float64(len(rows))
	for y, n := range rows {
		for i := range n {
			fill := leaves.Fill{Hue: leaves.Green}
			if i < n/2 {
				fill.Hue = leaves.Yellow
			}
			out = append(out, compendium.Area(scaled(pot(), each*float64(i), h*float64(y)+gap, each-gap, h-2*gap, potSign), fill, 3))
		}
	}
	return out
}

// barrel is a cask on its end with its foot at a height; level is the part of it that is full, 0 to show none.
func barrel(cx, foot, w, h, level float64, fill leaves.Fill, edge float64) (out []leaves.Mark) {
	const head, pieces, staves = .78, 24, 9
	lip := h * .045
	half := func(t float64) float64 { return w / 2 * (head + (1-head)*(1-(2*t-1)*(2*t-1))) }
	var shape [][2]float64
	for i := range pieces + 1 {
		t := float64(i) / pieces
		shape = append(shape, [2]float64{cx - half(t), foot - h*t})
	}
	for i := range pieces + 1 {
		t := 1 - float64(i)/pieces
		shape = append(shape, [2]float64{cx + half(t), foot - h*t})
	}
	shape = append(shape, compendium.Oval(cx, foot, half(0), lip, 0, 180)...)
	if level > 0 {
		out = append(out, compendium.Area(shape, white, 0), compendium.Area(below(shape, foot-h*level), fill, edge))
	} else {
		out = append(out, compendium.Area(shape, fill, 0))
	}
	for i := 1; i < staves; i++ {
		f := -math.Cos(math.Pi * float64(i) / staves)
		var line [][2]float64
		for k := range pieces + 1 {
			t := float64(k) / pieces
			line = append(line, [2]float64{cx + f*half(t), foot - h*t + lip*math.Sqrt(1-f*f)})
		}
		out = append(out, leaves.Poly{At: line, Edge: max(1.5, edge*.45)})
	}
	for _, t := range []float64{.07, .3, .7, .93} {
		out = append(out, leaves.Poly{At: compendium.Oval(cx, foot-h*t, half(t), lip, 0, 180), Edge: max(5, h*.035)})
	}
	return append(out, leaves.Poly{At: append(shape, shape[0]), Edge: edge}, compendium.Area(compendium.Oval(cx, foot-h, half(1), lip, 0, 360), white, edge))
}

// lying is a cask seen from its end.
func lying(x, y, r float64, fill leaves.Fill) []leaves.Mark {
	const inner, edge, lines = .88, 4, 2
	out := []leaves.Mark{leaves.Disc{X: x, Y: y, R: r, Fill: leaves.Fill{Hue: leaves.Black}}, leaves.Disc{X: x, Y: y, R: r * inner, Fill: fill, Edge: edge}}
	for i := -lines; i <= lines; i++ {
		a := r * inner * float64(i) / (lines + .7)
		b := math.Sqrt(r*r*inner*inner - a*a)
		out = append(out, leaves.Line(x+a, y-b, x+a, y+b, edge/2, ""))
	}
	return out
}

// chevron says at the end of a row that a tap leads on.
func chevron(right, middle float64) leaves.Poly {
	const wide, half, edge = 11, 12, 5
	return leaves.Poly{At: [][2]float64{{right - wide - edge, middle - half}, {right - edge, middle}, {right - wide - edge, middle + half}}, Edge: edge}
}
