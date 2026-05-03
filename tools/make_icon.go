//go:build ignore

package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

type iconImage struct {
	size int
	png  []byte
}

func main() {
	if err := os.MkdirAll("assets", 0o755); err != nil {
		panic(err)
	}

	images := make([]iconImage, 0)
	for _, size := range []int{16, 24, 32, 48, 64, 128, 256} {
		var buf bytes.Buffer
		if err := png.Encode(&buf, renderIcon(size)); err != nil {
			panic(err)
		}
		images = append(images, iconImage{size: size, png: buf.Bytes()})
	}

	if err := writeICO(filepath.Join("assets", "icon.ico"), images); err != nil {
		panic(err)
	}
}

func renderIcon(size int) image.Image {
	scale := 5
	if size <= 24 {
		scale = 8
	}
	hiSize := size * scale
	img := image.NewRGBA(image.Rect(0, 0, hiSize, hiSize))

	for y := 0; y < hiSize; y++ {
		for x := 0; x < hiSize; x++ {
			ux := (float64(x) + 0.5) / float64(hiSize) * 256
			uy := (float64(y) + 0.5) / float64(hiSize) * 256
			if !insideRoundedRect(ux, uy, 18, 18, 238, 238, 46) {
				continue
			}

			t := (uy - 18) / 220
			d := (ux - uy + 256) / 512
			c := mix(color.RGBA{30, 126, 238, 255}, color.RGBA{5, 43, 112, 255}, t)
			c = mix(c, color.RGBA{35, 166, 255, 255}, d*0.18)
			img.SetRGBA(x, y, c)
		}
	}

	strokeRoundedRect(img, 20, 20, 236, 236, 44, 4, color.RGBA{255, 255, 255, 46})
	drawArc(img, 118, 118, 75, 12, deg(205), deg(500), color.RGBA{203, 237, 255, 165})
	drawArrowHead(img, 118, 118, 75, deg(500), 22, color.RGBA{203, 237, 255, 180})

	drawPane(img, 66, 72, 111, 115, color.RGBA{245, 250, 255, 235})
	drawPane(img, 119, 68, 166, 111, color.RGBA{245, 250, 255, 235})
	drawPane(img, 66, 123, 111, 166, color.RGBA{245, 250, 255, 235})
	drawPane(img, 119, 119, 166, 162, color.RGBA{245, 250, 255, 235})

	fillCircle(img, 188, 188, 54, color.RGBA{255, 178, 45, 255})
	strokeCircle(img, 188, 188, 54, 7, color.RGBA{255, 247, 218, 240})
	fillRoundedRect(img, 171, 158, 185, 217, 6, color.RGBA{96, 57, 7, 230})
	fillRoundedRect(img, 195, 158, 209, 217, 6, color.RGBA{96, 57, 7, 230})

	return downsample(img, size, scale)
}

func writeICO(path string, images []iconImage) error {
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, uint16(0))
	binary.Write(&buf, binary.LittleEndian, uint16(1))
	binary.Write(&buf, binary.LittleEndian, uint16(len(images)))

	offset := uint32(6 + len(images)*16)
	for _, img := range images {
		width := byte(img.size)
		height := byte(img.size)
		if img.size >= 256 {
			width = 0
			height = 0
		}
		buf.WriteByte(width)
		buf.WriteByte(height)
		buf.WriteByte(0)
		buf.WriteByte(0)
		binary.Write(&buf, binary.LittleEndian, uint16(1))
		binary.Write(&buf, binary.LittleEndian, uint16(32))
		binary.Write(&buf, binary.LittleEndian, uint32(len(img.png)))
		binary.Write(&buf, binary.LittleEndian, offset)
		offset += uint32(len(img.png))
	}
	for _, img := range images {
		buf.Write(img.png)
	}

	return os.WriteFile(path, buf.Bytes(), 0o644)
}

func drawPane(img *image.RGBA, left, top, right, bottom float64, c color.RGBA) {
	fillRoundedRect(img, left, top, right, bottom, 5, c)
	strokeRoundedRect(img, left, top, right, bottom, 5, 2, color.RGBA{255, 255, 255, 70})
}

func drawArc(img *image.RGBA, cx, cy, radius, thickness, start, end float64, c color.RGBA) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			ux, uy := iconPoint(x, y, w, h)
			dx, dy := ux-cx, uy-cy
			dist := math.Hypot(dx, dy)
			if dist < radius-thickness/2 || dist > radius+thickness/2 {
				continue
			}
			angle := math.Atan2(dy, dx)
			if angle < 0 {
				angle += math.Pi * 2
			}
			if angleBetween(angle, start, end) {
				blend(img, x, y, c)
			}
		}
	}
}

func drawArrowHead(img *image.RGBA, cx, cy, radius, angle, size float64, c color.RGBA) {
	tipX := cx + math.Cos(angle)*radius
	tipY := cy + math.Sin(angle)*radius
	tangent := angle + math.Pi/2
	backX := tipX - math.Cos(tangent)*size
	backY := tipY - math.Sin(tangent)*size
	normal := angle
	p1x, p1y := tipX, tipY
	p2x := backX + math.Cos(normal)*size*0.45
	p2y := backY + math.Sin(normal)*size*0.45
	p3x := backX - math.Cos(normal)*size*0.45
	p3y := backY - math.Sin(normal)*size*0.45
	fillTriangle(img, p1x, p1y, p2x, p2y, p3x, p3y, c)
}

func fillRoundedRect(img *image.RGBA, left, top, right, bottom, radius float64, c color.RGBA) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			ux, uy := iconPoint(x, y, w, h)
			if insideRoundedRect(ux, uy, left, top, right, bottom, radius) {
				blend(img, x, y, c)
			}
		}
	}
}

func strokeRoundedRect(img *image.RGBA, left, top, right, bottom, radius, thickness float64, c color.RGBA) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			ux, uy := iconPoint(x, y, w, h)
			outer := insideRoundedRect(ux, uy, left, top, right, bottom, radius)
			inner := insideRoundedRect(ux, uy, left+thickness, top+thickness, right-thickness, bottom-thickness, radius-thickness)
			if outer && !inner {
				blend(img, x, y, c)
			}
		}
	}
}

func fillCircle(img *image.RGBA, cx, cy, r float64, c color.RGBA) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			ux, uy := iconPoint(x, y, w, h)
			if math.Hypot(ux-cx, uy-cy) <= r {
				blend(img, x, y, c)
			}
		}
	}
}

func strokeCircle(img *image.RGBA, cx, cy, r, thickness float64, c color.RGBA) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			ux, uy := iconPoint(x, y, w, h)
			d := math.Hypot(ux-cx, uy-cy)
			if d >= r-thickness && d <= r {
				blend(img, x, y, c)
			}
		}
	}
}

func fillTriangle(img *image.RGBA, x1, y1, x2, y2, x3, y3 float64, c color.RGBA) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			ux, uy := iconPoint(x, y, w, h)
			if insideTriangle(ux, uy, x1, y1, x2, y2, x3, y3) {
				blend(img, x, y, c)
			}
		}
	}
}

func downsample(src *image.RGBA, size, scale int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	area := scale * scale
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			var r, g, b, a int
			for yy := 0; yy < scale; yy++ {
				for xx := 0; xx < scale; xx++ {
					c := src.RGBAAt(x*scale+xx, y*scale+yy)
					a += int(c.A)
					r += int(c.R) * int(c.A)
					g += int(c.G) * int(c.A)
					b += int(c.B) * int(c.A)
				}
			}
			if a == 0 {
				continue
			}
			dst.SetRGBA(x, y, color.RGBA{uint8(r / a), uint8(g / a), uint8(b / a), uint8(a / area)})
		}
	}
	return dst
}

func insideRoundedRect(x, y, left, top, right, bottom, radius float64) bool {
	if x < left || x > right || y < top || y > bottom {
		return false
	}
	innerLeft := left + radius
	innerRight := right - radius
	innerTop := top + radius
	innerBottom := bottom - radius
	if (x >= innerLeft && x <= innerRight) || (y >= innerTop && y <= innerBottom) {
		return true
	}
	cx := innerLeft
	if x > innerRight {
		cx = innerRight
	}
	cy := innerTop
	if y > innerBottom {
		cy = innerBottom
	}
	return math.Hypot(x-cx, y-cy) <= radius
}

func insideTriangle(px, py, x1, y1, x2, y2, x3, y3 float64) bool {
	d1 := sign(px, py, x1, y1, x2, y2)
	d2 := sign(px, py, x2, y2, x3, y3)
	d3 := sign(px, py, x3, y3, x1, y1)
	hasNeg := d1 < 0 || d2 < 0 || d3 < 0
	hasPos := d1 > 0 || d2 > 0 || d3 > 0
	return !(hasNeg && hasPos)
}

func sign(px, py, x1, y1, x2, y2 float64) float64 {
	return (px-x2)*(y1-y2) - (x1-x2)*(py-y2)
}

func iconPoint(x, y, w, h int) (float64, float64) {
	return (float64(x) + 0.5) / float64(w) * 256, (float64(y) + 0.5) / float64(h) * 256
}

func blend(img *image.RGBA, x, y int, src color.RGBA) {
	dst := img.RGBAAt(x, y)
	sa := float64(src.A) / 255
	da := float64(dst.A) / 255
	outA := sa + da*(1-sa)
	if outA == 0 {
		return
	}
	r := (float64(src.R)*sa + float64(dst.R)*da*(1-sa)) / outA
	g := (float64(src.G)*sa + float64(dst.G)*da*(1-sa)) / outA
	b := (float64(src.B)*sa + float64(dst.B)*da*(1-sa)) / outA
	img.SetRGBA(x, y, color.RGBA{uint8(r + 0.5), uint8(g + 0.5), uint8(b + 0.5), uint8(outA*255 + 0.5)})
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	return color.RGBA{
		uint8(float64(a.R)*(1-t) + float64(b.R)*t + 0.5),
		uint8(float64(a.G)*(1-t) + float64(b.G)*t + 0.5),
		uint8(float64(a.B)*(1-t) + float64(b.B)*t + 0.5),
		uint8(float64(a.A)*(1-t) + float64(b.A)*t + 0.5),
	}
}

func angleBetween(angle, start, end float64) bool {
	for start < 0 {
		start += math.Pi * 2
	}
	for end < 0 {
		end += math.Pi * 2
	}
	start = math.Mod(start, math.Pi*2)
	end = math.Mod(end, math.Pi*2)
	if start <= end {
		return angle >= start && angle <= end
	}
	return angle >= start || angle <= end
}

func deg(v float64) float64 {
	return v * math.Pi / 180
}
