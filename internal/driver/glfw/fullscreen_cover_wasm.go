//go:build wasm || test_web_driver

package glfw

// A web page's full screen is the browser's (fullscreen_cover.go is the
// desktop's).
const coverFullScreen = false

func (w *window) cover(*monitor) {}

func (w *window) uncover() {}
