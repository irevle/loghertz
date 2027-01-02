package app

import (
	"image/color"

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
