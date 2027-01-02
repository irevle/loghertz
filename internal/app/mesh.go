package app

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

type mesh struct {
	corners []ebiten.Vertex
	order   []uint32
}

type point struct {
	x, y float32
}

func (m *mesh) clear() {
	m.corners = m.corners[:0]
	m.order = m.order[:0]
}

// puts a corner in x, y, then takes color from that spot the mesh is drawn with
func (m *mesh) add(x, y, pictureX, pictureY float32, clr color.NRGBA) {
	m.corners = append(m.corners, ebiten.Vertex{
		DstX: x, DstY: y,
		SrcX: pictureX, SrcY: pictureY,
		ColorR: float32(clr.R) / 255,
		ColorG: float32(clr.G) / 255,
		ColorB: float32(clr.B) / 255,
		ColorA: float32(clr.A) / 255,
	})
}

// fills area between four corners: 2 left 2 right
func (m *mesh) join(leftTop, leftBottom, rightTop, rightBottom int) {
	a, b, c, d := uint32(leftTop), uint32(leftBottom), uint32(rightTop), uint32(rightBottom)
	m.order = append(m.order, a, b, c, b, c, d)
}

func (m *mesh) draw(screen, picture *ebiten.Image) {
	screen.DrawTriangles32(m.corners, m.order, picture, nil)
}

func (m *mesh) curve(points []point, reach float32, clr color.NRGBA) {
	edge := clr
	edge.A = 0
	for i, p := range points {
		// The side of the line is at a right angle to where it's going.
		before, after := points[max(i-1, 0)], points[min(i+1, len(points)-1)]
		alongX, alongY := after.x-before.x, after.y-before.y
		length := float32(math.Hypot(float64(alongX), float64(alongY)))
		sideX, sideY := -alongY/length*reach, alongX/length*reach

		n := len(m.corners)
		m.add(p.x-sideX, p.y-sideY, 1, 1, edge)
		m.add(p.x, p.y, 1, 1, clr)
		m.add(p.x+sideX, p.y+sideY, 1, 1, edge)
		if i > 0 {
			m.join(n-3, n-2, n, n+1)
			m.join(n-2, n-1, n+1, n+2)
		}
	}
}
