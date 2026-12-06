//go:build !no_glfw && !mobile && ((!gles && !arm && !arm64 && !android && !ios && !test_web_driver && !wasm) || (darwin && !ios && !wasm && !test_web_driver))

package glfw

import (
	"fmt"
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/go-gl/gl/v2.1/gl"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

// partsFrag shows its texture a texel a pixel (tex, w × h texels).
const partsFrag = `#version 110
uniform vec2 frame;
uniform vec4 bounds;
uniform sampler2D tex;
uniform float w, h;
void main() {
	vec2 p = vec2(gl_FragCoord.x - bounds.x, frame.y - gl_FragCoord.y - bounds.y);
	gl_FragColor = vec4(texture2D(tex, (floor(p) + 0.5) / vec2(w, h)).rgb, 1.0);
}
`

const partsFragES = `#version 100
precision highp float;
uniform vec2 frame;
uniform vec4 bounds;
uniform sampler2D tex;
uniform float w, h;
void main() {
	vec2 p = vec2(gl_FragCoord.x - bounds.x, frame.y - gl_FragCoord.y - bounds.y);
	gl_FragColor = vec4(texture2D(tex, (floor(p) + 0.5) / vec2(w, h)).rgb, 1.0);
}
`

func paintParts(img *image.RGBA, r image.Rectangle, seed int) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			img.SetRGBA(x, y, color.RGBA{uint8(x*37 + seed), uint8(y*53 + seed*3), uint8(x*y + seed), 255})
		}
	}
}

// grabFrame is the window's next frame as drawn, read back from the GPU
// as the frame is painted (a raster over all, painted last, reads it:
// Capture's front buffer stays black on a software GL with no compositor).
func grabFrame(t *testing.T, w *safeWindow) image.Image {
	t.Helper()
	var got *image.RGBA
	c := w.Canvas()
	runOnMain(func() {
		var probe *canvas.Raster
		probe = canvas.NewRaster(func(int, int) image.Image {
			if got == nil {
				pw, ph := c.glCanvas.PixelCoordinateForPosition(fyne.NewPos(c.glCanvas.Size().Width, c.glCanvas.Size().Height))
				buf := make([]uint8, pw*ph*4)
				gl.ReadBuffer(gl.BACK)
				gl.PixelStorei(gl.PACK_ALIGNMENT, 1)
				gl.ReadPixels(0, 0, int32(pw), int32(ph), gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(&buf[0]))
				gl.PixelStorei(gl.PACK_ALIGNMENT, 4)
				got = image.NewRGBA(image.Rect(0, 0, pw, ph))
				for y := 0; y < ph; y++ {
					copy(got.Pix[y*got.Stride:(y+1)*got.Stride], buf[(ph-1-y)*pw*4:(ph-y)*pw*4])
				}
			}
			return image.NewNRGBA(image.Rect(0, 0, 1, 1))
		})
		probe.Resize(fyne.NewSize(1, 1))
		c.glCanvas.Overlays().Add(probe)
	})
	repaintWindow(w)
	if got == nil {
		t.Fatal("no frame painted")
	}
	runOnMain(func() { c.glCanvas.Overlays().Top() })
	return got
}

// showsImage fails the test where the window doesn't show img's colors, a
// pixel a texel.
func showsImage(t *testing.T, what string, w *safeWindow, img *image.RGBA) {
	t.Helper()
	got := grabFrame(t, w)
	bad, first := 0, ""
	for y := 0; y < img.Rect.Dy(); y++ {
		for x := 0; x < img.Rect.Dx(); x++ {
			r, g, b, _ := got.At(x, y).RGBA()
			want := img.RGBAAt(x, y)
			if uint8(r>>8) != want.R || uint8(g>>8) != want.G || uint8(b>>8) != want.B {
				if bad++; bad <= 4 {
					first += fmt.Sprintf(" at %d,%d %v,%v,%v (want %v,%v,%v);", x, y, r>>8, g>>8, b>>8, want.R, want.G, want.B)
				}
			}
		}
	}
	if bad > 0 {
		t.Fatalf("%s: %d of %d pixels other than the texture's image (capture %v):%s", what, bad, img.Rect.Dx()*img.Rect.Dy(), got.Bounds(), first)
	}
}

// A shader's texture changed in place, its parts told
// (Shader.TextureChanged), shows on the GPU as its image: the parts handed
// over alone make the texture the image to the byte, as all of it handed
// over again does.
func TestShaderTextureChangedPartsShowOnTheGPU(t *testing.T) {
	w := createWindow("Texture parts")
	w.SetPadded(false)
	const tw, th = 96, 64
	img := image.NewRGBA(image.Rect(0, 0, tw, th))
	paintParts(img, img.Rect, 1)
	sh := canvas.NewShader("fyne.test.parts", []byte(partsFrag), []byte(partsFragES))
	sh.Textures = map[string]image.Image{"tex": img}
	sh.Uniforms = map[string]float32{"w": tw, "h": th}
	bg := canvas.NewRectangle(color.Black)
	bg.SetMinSize(fyne.NewSize(tw, th))
	w.SetContent(container.NewStack(bg, sh))
	w.Resize(fyne.NewSize(tw, th))
	runOnMain(w.window.Show)
	defer w.Close()
	ensureCanvasSize(t, w, fyne.NewSize(tw, th))
	if w.Canvas().Scale() != 1 {
		t.Skipf("the canvas's scale is %v (FYNE_SCALE=1)", w.Canvas().Scale())
	}
	showsImage(t, "drawn first", w, img)

	parts := []image.Rectangle{image.Rect(5, 3, 41, 29), image.Rect(0, th-2, tw, th), image.Rect(tw-7, 0, tw, 9)}
	for i, r := range parts {
		paintParts(img, r, 40+i*17)
	}
	runOnMain(func() {
		sh.TextureChanged("tex", parts...)
		sh.Refresh()
	})
	showsImage(t, "three parts changed, told", w, img)

	whole := image.NewRGBA(img.Rect) // (the same pixels, a new image: all of it handed over)
	copy(whole.Pix, img.Pix)
	runOnMain(func() {
		sh.Textures["tex"] = whole
		sh.Refresh()
	})
	showsImage(t, "the same pixels handed over whole", w, whole)
}

// BenchmarkShaderTextureParts is what a paint costs on the GPU (painted
// and finished, the swap left out) with shaders' textures changed in part:
// handed over whole (another image, as before TextureChanged: the texture
// made again) or the parts alone. A brush's dab: a 64 texel square of one
// of 12 tiles of 518²; a frame flipped: a third of every tile.
func BenchmarkShaderTextureParts(b *testing.B) {
	const n, tw = 12, 518
	w := createWindow("Texture parts bench")
	w.SetPadded(false)
	imgs := make([]*image.RGBA, n)
	shs := make([]*canvas.Shader, n)
	var objs []fyne.CanvasObject
	for i := range shs {
		imgs[i] = image.NewRGBA(image.Rect(0, 0, tw, tw))
		paintParts(imgs[i], imgs[i].Rect, i)
		shs[i] = canvas.NewShader(fmt.Sprintf("fyne.bench.parts.%d", i), []byte(partsFrag), []byte(partsFragES))
		shs[i].Textures = map[string]image.Image{"tex": imgs[i]}
		shs[i].Uniforms = map[string]float32{"w": tw, "h": tw}
		shs[i].Resize(fyne.NewSize(200, 200))
		shs[i].Move(fyne.NewPos(float32(i%4)*200, float32(i/4)*200))
		objs = append(objs, shs[i])
	}
	w.SetContent(container.NewWithoutLayout(objs...))
	w.Resize(fyne.NewSize(800, 600))
	runOnMain(w.window.Show)
	defer w.Close()
	paint := func() (el time.Duration) {
		runOnMain(func() {
			w.RunWithContext(func() {
				c := w.window.canvas
				updateGLContext(w.window)
				t0 := time.Now()
				c.paint(c.Size())
				gl.Finish()
				el = time.Since(t0)
				w.window.viewport.SwapBuffers()
			})
		})
		return el
	}
	for _, sc := range []struct {
		name  string
		tiles int
		part  image.Rectangle
	}{{"dab", 1, image.Rect(200, 200, 264, 264)}, {"frame", n, image.Rect(0, 170, tw, 343)}} {
		for _, whole := range []bool{true, false} {
			name := sc.name + "/parts"
			if whole {
				name = sc.name + "/whole"
			}
			b.Run(name, func(b *testing.B) {
				for i := range shs {
					shs[i].Textures["tex"] = imgs[i]
				}
				paint()
				var el time.Duration
				for k := 0; k < b.N; k++ {
					for i := 0; i < sc.tiles; i++ {
						img := imgs[i]
						paintParts(img, sc.part, k)
						if whole {
							cp := *img // (the same pixels in another image: all of it handed over)
							shs[i].Textures["tex"] = &cp
						} else {
							shs[i].TextureChanged("tex", sc.part)
						}
					}
					el += paint()
				}
				b.ReportMetric(float64(el.Microseconds())/1000/float64(b.N), "ms/paint")
			})
		}
	}
}
