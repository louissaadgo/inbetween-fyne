//go:build !test_web_driver

package glfw

import "github.com/go-gl/glfw/v3.4/glfw"

// A Mac's full screen is its own (window_darwin.go): a window never covers
// its screen as on Windows (fullscreen_cover.go).
func (w *window) cover(*glfw.Monitor) {}
