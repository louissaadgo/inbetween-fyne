package canvas

import (
	"image"

	"fyne.io/fyne/v2"
)

// Declare conformity with CanvasObject interface
var _ fyne.CanvasObject = (*Shader)(nil)

// Shader describes a canvas object that is drawn using a custom GLSL fragment
// shader. The shader is rendered inside the object's bounds, respecting the
// position and size set on it just like any other canvas primitive.
//
// The supplied fragment shader must follow the same conventions as Fyne's
// internal vector shaders. It is provided with the following uniforms:
//
//	uniform vec2 frame;   // the size of the output frame, in pixels
//	uniform vec4 bounds;  // this object's bounds (x1, y1, x2, y2), in pixels
//	uniform float time;   // elapsed animation time in seconds (see NewShaderAnimation)
//
// and should compute its color from gl_FragCoord, as the built-in shapes do.
// Any images set in Textures are additionally exposed as "uniform sampler2D"
// values, and any values in Uniforms as "uniform float", named by their map key.
//
// Two source variants are held so that the object renders on both desktop
// OpenGL (core profile) and OpenGL ES / mobile / web targets.
//
// Since: 2.8
type Shader struct {
	baseObject

	// Name identifies this shader. Shaders that share a Name may share a
	// compiled program, so it should be unique per distinct shader source.
	Name string

	// Source is the GLSL fragment shader used on desktop OpenGL (core profile).
	Source []byte

	// SourceES is the GLSL fragment shader used on OpenGL ES, mobile and web.
	SourceES []byte

	// Textures supplies named images to the shader. Each entry is uploaded to
	// the GPU and exposed to the fragment shader as a "uniform sampler2D <name>".
	// Images are uploaded once and reused; replacing an entry with a different
	// image updates the GPU copy on the next paint, so static textures cost
	// nothing per frame.
	Textures map[string]image.Image

	// Uniforms supplies named scalar values to the shader, each exposed to the
	// fragment shader as a "uniform float <name>". They are applied every paint,
	// so an application can drive a shader's parameters - for example animating a
	// transition - by updating an entry and calling Refresh. The "time" entry is
	// supplied by NewShaderAnimation while a shader is animating; setting it
	// directly lets a static shader pick an arbitrary frame.
	Uniforms map[string]float32

	changed map[string][]image.Rectangle // (TextureChanged: parts not yet handed over)
}

// maxChangedParts is how many parts of a texture TextureChanged keeps
// apart; more, and their bounds are handed over, once.
const maxChangedParts = 64

// TextureChanged says that parts of the image in Textures[name] changed in
// place, the image itself the same: the next paint hands the GPU only those
// parts (the rest of its copy is as it was), not all of it. Fyne makes a
// texture again only from an image it hasn't had, so an image written again
// where it was (a picture drawn as tiles, a few of its pixels at a time)
// needed a new image each time, and all of it went to the GPU again. Parts
// are in the image's coordinates; the parts of a shader not painted wait
// for its next paint. An image put in Textures in place of another is
// handed over whole, as ever. Call it, and paint, on the goroutine that
// paints.
//
// Since: 2.8 (Inbetween)
func (s *Shader) TextureChanged(name string, parts ...image.Rectangle) {
	if len(parts) == 0 {
		return
	}
	if s.changed == nil {
		s.changed = make(map[string][]image.Rectangle)
	}
	ps := append(s.changed[name], parts...)
	if len(ps) > maxChangedParts {
		u := ps[0]
		for _, r := range ps[1:] {
			u = u.Union(r)
		}
		ps = append(ps[:0], u)
	}
	s.changed[name] = ps
}

// TakeChanged returns the parts of texture name changed since it was last
// asked (TextureChanged), and forgets them: a painter's, as it hands the
// texture to the GPU.
//
// Since: 2.8 (Inbetween)
func (s *Shader) TakeChanged(name string) []image.Rectangle {
	ps, ok := s.changed[name]
	if ok {
		delete(s.changed, name)
	}
	return ps
}

// NewShader returns a new Shader instance using the specified fragment shader
// sources. The name should uniquely identify the shader, source is used on
// desktop (OpenGL core profile) and sourceES is used on mobile and web targets.
//
// Since: 2.8
func NewShader(name string, source, sourceES []byte) *Shader {
	return &Shader{Name: name, Source: source, SourceES: sourceES}
}

// Hide will set this shader to not be visible.
func (s *Shader) Hide() {
	s.baseObject.Hide()

	repaint(s)
}

// Move the shader object to a new position, relative to its parent / canvas.
func (s *Shader) Move(pos fyne.Position) {
	if s.Position() == pos {
		return
	}

	s.baseObject.Move(pos)

	repaint(s)
}

// Refresh causes this shader to be redrawn with its current state.
func (s *Shader) Refresh() {
	Refresh(s)
}

// Resize on a shader updates the new size of this object.
func (s *Shader) Resize(size fyne.Size) {
	if size == s.Size() {
		return
	}

	s.baseObject.Resize(size)

	Refresh(s)
}
