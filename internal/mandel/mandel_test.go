package mandel

import (
	"bytes"
	"image/png"
	"testing"
)

func TestSameNameSamePicture(t *testing.T) {
	if !bytes.Equal(PNG("github.com", 64), PNG("github.com", 64)) {
		t.Fatal("picture changed between runs")
	}
}

func TestLookAlikeNameDiffers(t *testing.T) {
	if bytes.Equal(PNG("google.com", 64), PNG("g00gle.com", 64)) {
		t.Fatal("look-alike site got the same picture")
	}
}

func TestPictureHasDetail(t *testing.T) {
	for _, name := range []string{"a", "github.com", "localhost", "docker", "bank.example", "x1", "x2", "x3", "x4", "x5", "x6", "x7"} {
		img, err := png.Decode(bytes.NewReader(PNG(name, 64)))
		if err != nil {
			t.Fatal(err)
		}
		seen := map[[3]uint32]bool{}
		for y := 0; y < 64; y++ {
			for x := 0; x < 64; x++ {
				r, g, b, _ := img.At(x, y).RGBA()
				seen[[3]uint32{r, g, b}] = true
			}
		}
		if len(seen) < 20 {
			t.Errorf("%q picture is too plain (%d colours)", name, len(seen))
		}
	}
}
