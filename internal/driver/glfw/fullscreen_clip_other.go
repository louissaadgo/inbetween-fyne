//go:build !windows && !darwin && !wasm && !test_web_driver

package glfw

import (
	"image"

	"github.com/go-gl/glfw/v3.4/glfw"
)

// clipTo is Windows' only (fullscreen_clip_windows.go): a covering window
// isn't used elsewhere, other than by tests.
func clipTo(*glfw.Window, bool, image.Rectangle) {}
