//go:build (!gles && !arm && !arm64 && !android && !ios && !mobile && !test_web_driver && !wasm) || (darwin && !mobile && !ios && !wasm && !test_web_driver)

package gl

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"testing"
)

// fill paints r of img with colors made from seed (each pixel its own).
func fill(img draw.Image, r image.Rectangle, seed int) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			img.Set(x, y, color.NRGBA{uint8(x*37 + seed), uint8(y*53 + seed*3), uint8(x*y + seed), uint8(128 + (x+y+seed)%128)})
		}
	}
}

// texOf is the pixels the GPU holds of shader s's texture name.
func (f *fakeGL) texOf(p *painter, name string, shaderName string) []uint8 {
	return f.texPix[p.shaderPrograms[shaderName].textures[name].tex]
}

// A texture whose image changed in place, the parts told
// (Shader.TextureChanged), goes to the GPU as those parts alone: the GPU's
// copy is then the image to the byte, as all of it handed over again
// makes it. Parts told while the shader isn't painted wait for its paint;
// many come as their bounds; an image put in place of another goes whole,
// the parts told of it with it.
func TestTextureChangedHandsOverItsParts(t *testing.T) {
	p, f := sharePainter(t, false)
	img := image.NewRGBA(image.Rect(0, 0, 40, 30))
	fill(img, img.Rect, 1)
	s := testShader("tile", "void main(){}", nil)
	s.Textures = map[string]image.Image{"tex": img}
	p.drawTest(s)
	if f.texImages != 1 || f.texSubs != 0 || !bytes.Equal(f.texOf(p, "tex", "tile"), img.Pix) {
		t.Fatalf("drawn first: %d whole, %d parts; the GPU's copy the image: %v", f.texImages, f.texSubs, bytes.Equal(f.texOf(p, "tex", "tile"), img.Pix))
	}

	a, b := image.Rect(3, 2, 17, 11), image.Rect(0, 29, 40, 30) // (a part, a whole row)
	fill(img, a, 7)
	fill(img, b, 9)
	s.TextureChanged("tex", a, b)
	p.drawTest(s)
	if f.texImages != 1 || f.texSubs != 2 || f.subBytes != (a.Dx()*a.Dy()+b.Dx()*b.Dy())*4 {
		t.Fatalf("two parts changed: %d whole, %d parts of %d bytes; want 1, 2, %d", f.texImages, f.texSubs, f.subBytes, (a.Dx()*a.Dy()+b.Dx()*b.Dy())*4)
	}
	if !bytes.Equal(f.texOf(p, "tex", "tile"), img.Pix) {
		t.Fatal("two parts changed: the GPU's copy isn't the image")
	}

	p.drawTest(s) // (nothing told: nothing handed over)
	if f.texImages != 1 || f.texSubs != 2 {
		t.Fatalf("nothing changed: %d whole, %d parts", f.texImages, f.texSubs)
	}

	c, d := image.Rect(30, 0, 40, 5), image.Rect(5, 20, 6, 21) // (told while not painted: both at its paint)
	fill(img, c, 11)
	s.TextureChanged("tex", c)
	fill(img, d, 13)
	s.TextureChanged("tex", d)
	p.drawTest(s)
	if f.texSubs != 4 || !bytes.Equal(f.texOf(p, "tex", "tile"), img.Pix) {
		t.Fatalf("two parts told before a paint: %d parts in all, the copy the image: %v", f.texSubs, bytes.Equal(f.texOf(p, "tex", "tile"), img.Pix))
	}

	var many []image.Rectangle // (more than it keeps apart: their bounds, once)
	for i := 0; i < 70; i++ {
		r := image.Rect(i%40, i%30, i%40+1, i%30+1)
		fill(img, r, 17+i)
		many = append(many, r)
	}
	s.TextureChanged("tex", many...)
	p.drawTest(s)
	if f.texSubs != 5 || !bytes.Equal(f.texOf(p, "tex", "tile"), img.Pix) {
		t.Fatalf("70 parts: %d parts in all (want one more), the copy the image: %v", f.texSubs, bytes.Equal(f.texOf(p, "tex", "tile"), img.Pix))
	}

	other := image.NewRGBA(image.Rect(0, 0, 40, 30)) // (another image: whole)
	fill(other, other.Rect, 23)
	s.Textures["tex"] = other
	s.TextureChanged("tex", image.Rect(0, 0, 4, 4))
	p.drawTest(s)
	if f.texImages != 2 || f.texSubs != 5 || !bytes.Equal(f.texOf(p, "tex", "tile"), other.Pix) {
		t.Fatalf("another image: %d whole, %d parts (want 2, 5), the copy it: %v", f.texImages, f.texSubs, bytes.Equal(f.texOf(p, "tex", "tile"), other.Pix))
	}
}

// An image of another kind than RGBA goes to the GPU, a part as all of it,
// drawn into RGBA as imgToTexture draws it.
func TestTextureChangedPartsOfAnotherKind(t *testing.T) {
	p, f := sharePainter(t, false)
	img := image.NewNRGBA(image.Rect(0, 0, 20, 16))
	fill(img, img.Rect, 2)
	s := testShader("tile", "void main(){}", nil)
	s.Textures = map[string]image.Image{"tex": img}
	p.drawTest(s)
	r := image.Rect(4, 3, 15, 12)
	fill(img, r, 5)
	s.TextureChanged("tex", r)
	p.drawTest(s)
	want := image.NewRGBA(img.Rect)
	draw.Draw(want, want.Rect, img, image.Point{}, draw.Over)
	if f.texImages != 1 || f.texSubs != 1 || !bytes.Equal(f.texOf(p, "tex", "tile"), want.Pix) {
		t.Fatalf("an NRGBA's part: %d whole, %d parts, the copy the image drawn into RGBA: %v", f.texImages, f.texSubs, bytes.Equal(f.texOf(p, "tex", "tile"), want.Pix))
	}
}
