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

func (m *mesh) line(x1, y1, x2, y2 float32, clr color.NRGBA) {
	const reach = 1

	length := float32(math.Hypot(float64(x2-x1), float64(y2-y1)))
	sideX, sideY := -(y2-y1)/length*reach, (x2-x1)/length*reach
	edge := clr
	edge.A = 0

	n := len(m.corners)
	m.add(x1-sideX, y1-sideY, 1, 1, edge)
	m.add(x1, y1, 1, 1, clr)
	m.add(x1+sideX, y1+sideY, 1, 1, edge)
	m.add(x2-sideX, y2-sideY, 1, 1, edge)
	m.add(x2, y2, 1, 1, clr)
	m.add(x2+sideX, y2+sideY, 1, 1, edge)
	m.join(n, n+1, n+3, n+4)
	m.join(n+1, n+2, n+4, n+5)
}
