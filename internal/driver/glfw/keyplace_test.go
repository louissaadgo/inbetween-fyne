//go:build !wasm && !test_web_driver && !no_glfw && !mobile

package glfw

import (
	"testing"

	"github.com/go-gl/glfw/v3.4/glfw"

	"fyne.io/fyne/v2"
)

// A key is named by what the layout types with it when Fyne has a name for
// that, else by its place on a US keyboard: on an Arabic layout W types ص
// and came with no name at all.
func TestLayoutOrPlaceName(t *testing.T) {
	for _, tt := range []struct {
		code glfw.Key
		name string // what GLFW says the layout types
		want fyne.KeyName
	}{
		{glfw.KeyW, "w", fyne.KeyW},
		{glfw.KeyQ, "a", fyne.KeyA}, // (AZERTY: its own letters, not the place's)
		{glfw.KeyW, "ص", fyne.KeyW}, // (Arabic)
		{glfw.KeyE, "у", fyne.KeyE}, // (Russian)
		{glfw.KeyLeftBracket, "ج", fyne.KeyLeftBracket},
		{glfw.KeySemicolon, "ك", fyne.KeySemicolon},
		{glfw.KeyApostrophe, "ط", fyne.KeyApostrophe},
		{glfw.KeyGraveAccent, "ذ", fyne.KeyBackTick},
		{glfw.KeyEqual, "", fyne.KeyEqual},
		{glfw.KeyWorld1, "", fyne.KeyUnknown}, // (no place on a US keyboard)
	} {
		if got := layoutOrPlaceName(tt.code, tt.name); got != tt.want {
			t.Errorf("key %d typing %q: %q, want %q", tt.code, tt.name, got, tt.want)
		}
	}
}
