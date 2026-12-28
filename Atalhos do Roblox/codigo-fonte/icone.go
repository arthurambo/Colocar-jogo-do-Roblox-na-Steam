package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
)

// Reduz/amplia pela média da área e arredonda os cantos.
func redimensionar(src image.Image, n int) *image.NRGBA {
	b := src.Bounds()
	out := image.NewNRGBA(image.Rect(0, 0, n, n))
	raio := float64(n) * 0.18
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			x0, x1 := b.Min.X+x*b.Dx()/n, b.Min.X+(x+1)*b.Dx()/n
			y0, y1 := b.Min.Y+y*b.Dy()/n, b.Min.Y+(y+1)*b.Dy()/n
			if x1 <= x0 {
				x1 = x0 + 1
			}
			if y1 <= y0 {
				y1 = y0 + 1
			}
			var r, g, bl, a, c uint64
			for yy := y0; yy < y1; yy++ {
				for xx := x0; xx < x1; xx++ {
					pr, pg, pb, pa := src.At(xx, yy).RGBA()
					r, g, bl, a, c = r+uint64(pr), g+uint64(pg), bl+uint64(pb), a+uint64(pa), c+1
				}
			}
			if a == 0 {
				continue
			}
			px, py := float64(x)+.5, float64(y)+.5
			dx := math.Max(0, math.Max(raio-px, px-(float64(n)-raio)))
			dy := math.Max(0, math.Max(raio-py, py-(float64(n)-raio)))
			cob := math.Min(1, math.Max(0, raio-math.Hypot(dx, dy)+.5))
			out.SetNRGBA(x, y, color.NRGBA{uint8(r * 255 / a), uint8(g * 255 / a), uint8(bl * 255 / a), uint8(float64(a/c>>8) * cob)})
		}
	}
	return out
}

// Ícone padrão: quadrado com degradê e um "play" branco.
func iconePadrao() image.Image {
	const n = 256
	im := image.NewNRGBA(image.Rect(0, 0, n, n))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			t := float64(x+y) / (2 * n)
			c := color.NRGBA{uint8(64 + 80*t), uint8(120 - 50*t), 245, 255}
			// triângulo com borda suave
			fx, fy := float64(x), math.Abs(float64(y)-128)
			d := math.Min(fx-92, ((184-fx)*58/92-fy)*0.846)
			k := math.Min(1, math.Max(0, d+.5))
			m := func(v uint8) uint8 { return uint8(float64(v)*(1-k) + 255*k) }
			im.SetNRGBA(x, y, color.NRGBA{m(c.R), m(c.G), m(c.B), 255})
		}
	}
	return im
}

type parteIcone struct {
	n     int
	dados []byte
}

func partesIcone(src image.Image) (ps []parteIcone) {
	for _, n := range []int{256, 48, 32, 16} {
		im := redimensionar(src, n)
		var b bytes.Buffer
		if n == 256 {
			png.Encode(&b, im)
		} else {
			binary.Write(&b, binary.LittleEndian, []uint32{40, uint32(n), uint32(2 * n), 1 | 32<<16, 0, 0, 0, 0, 0, 0})
			for y := n - 1; y >= 0; y-- {
				for x := 0; x < n; x++ {
					c := im.NRGBAAt(x, y)
					b.Write([]byte{c.B, c.G, c.R, c.A})
				}
			}
			b.Write(make([]byte, (n+31)/32*4*n))
		}
		ps = append(ps, parteIcone{n, b.Bytes()})
	}
	return
}

func grupoIcone(ps []parteIcone) []byte {
	var b bytes.Buffer
	binary.Write(&b, binary.LittleEndian, []uint16{0, 1, uint16(len(ps))})
	for i, p := range ps {
		b.Write([]byte{byte(p.n), byte(p.n), 0, 0}) // 256 vira 0, como o formato pede
		binary.Write(&b, binary.LittleEndian, []uint16{1, 32})
		binary.Write(&b, binary.LittleEndian, uint32(len(p.dados)))
		binary.Write(&b, binary.LittleEndian, uint16(i+1))
	}
	return b.Bytes()
}
