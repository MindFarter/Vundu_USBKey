// Package mandel draws a Mandelbrot picture from a name. The same name always gives the
// same picture, and a look-alike name (g00gle.com) gives a completely different one.
package mandel

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
)

// Interesting places on the edge of the set, so every picture has detail.
var spots = [][2]float64{
	{-0.743643887037151, 0.131825904205330},
	{0.2549870375144766, 0.0005679790528465},
	{-1.25066, 0.02012},
	{-0.1011, 0.9563},
	{0.001643721971153, 0.822467633298876},
	{-0.77568377, 0.13646737},
	{-1.7685, 0.0017},
	{-0.16, 1.0405},
}

// PNG returns a size x size PNG picture for name.
func PNG(name string, size int) []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, Image(name, size)); err != nil {
		panic(err) // encoding into memory cannot fail
	}
	return buf.Bytes()
}

// Image draws the picture for name.
func Image(name string, size int) image.Image {
	h := sha256.Sum256([]byte(name))
	spot := spots[int(h[0])%len(spots)]
	// Zoom between 1x and ~4000x; wander a little off the exact spot.
	zoom := math.Pow(2, 5+float64(h[1])/255*9)
	span := 3.0 / zoom
	jx := (float64(binary.BigEndian.Uint16(h[2:4]))/65535 - 0.5) * span * 0.3
	jy := (float64(binary.BigEndian.Uint16(h[4:6]))/65535 - 0.5) * span * 0.3
	cx, cy := spot[0]+jx, spot[1]+jy
	hue := float64(h[6]) / 255
	hue2 := math.Mod(hue+0.35+float64(h[7])/255*0.3, 1)

	img := image.NewRGBA(image.Rect(0, 0, size, size))
	const maxIter = 400
	for py := 0; py < size; py++ {
		for px := 0; px < size; px++ {
			x0 := cx + (float64(px)/float64(size)-0.5)*span
			y0 := cy + (float64(py)/float64(size)-0.5)*span
			var x, y, x2, y2 float64
			i := 0
			for ; i < maxIter && x2+y2 <= 256; i++ {
				y = 2*x*y + y0
				x = x2 - y2 + x0
				x2, y2 = x*x, y*y
			}
			if i == maxIter {
				img.Set(px, py, color.RGBA{10, 10, 20, 255})
				continue
			}
			// Smooth colouring.
			t := (float64(i) + 1 - math.Log2(math.Log(x2+y2)/2)) / 14
			img.Set(px, py, palette(t, hue, hue2))
		}
	}
	return img
}

func palette(t, h1, h2 float64) color.RGBA {
	f := 0.5 + 0.5*math.Sin(t*2*math.Pi)
	h := h1 + (h2-h1)*f
	return hsv(math.Mod(h+t*0.05, 1), 0.75, 0.35+0.65*f)
}

func hsv(h, s, v float64) color.RGBA {
	i := int(h * 6)
	f := h*6 - float64(i)
	p, q, t := v*(1-s), v*(1-f*s), v*(1-(1-f)*s)
	var r, g, b float64
	switch i % 6 {
	case 0:
		r, g, b = v, t, p
	case 1:
		r, g, b = q, v, p
	case 2:
		r, g, b = p, v, t
	case 3:
		r, g, b = p, q, v
	case 4:
		r, g, b = t, p, v
	default:
		r, g, b = v, p, q
	}
	return color.RGBA{uint8(r * 255), uint8(g * 255), uint8(b * 255), 255}
}
