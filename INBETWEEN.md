# Fyne for Inbetween

This is [Fyne](https://github.com/fyne-io/fyne) with the changes Inbetween's
iPad app needs. The branch `inbetween` is Fyne's release tag (`v2.8.2` now)
with one commit per change on top. Every Inbetween build uses this fork
(its go.mod replaces Fyne with a tag of it).

## The changes

| Commit | What and why |
|---|---|
| Touch IDs | An ended touch frees its own ID only. Fyne freed every touch's ID whenever any touch ended, so the fingers still down came back under new IDs: a pinch lost its second finger as the first lifted, and a Pencil drawing under a lifting palm became a new touch. |
| UIScene | iOS 27 starts no app built with its SDK without the scene life cycle. A scene delegate (`GoAppSceneDelegate`, named in the app's Info.plist) makes the window and gives the life cycle and the files opened; the orientation comes from the window scene, as the status bar says nothing under scenes. |
| Rotation | A turn has no UIKit crossfade (snapshots, black for an OpenGL view), and the app is told its new size as the view takes it, its frame at that size drawn there and then. Told before, the new layout showed a moment in the old shape; told after, the old layout turned, stretched. |
| Painter | A window not yet painted frees no textures: its painter has no GL context yet, and the app crashed as a second window opened. |
| Shaders | `canvas.Shader` programs get their own vertex shader (`shaders/user.vert`, `user_es.vert`) that tells each fragment its pixel at full precision (`varying vec2 inbPix`, gl_FragCoord's x and y). GLSL ES has gl_FragCoord medium, which an iPad's GPU keeps to 16 bits: past 2048 pixels every other pixel was read twice. Inbetween's iOS shaders read `inbPix`; its tests link them with `user_es.vert` and check both vertex shaders write it. |
| Child window | A child window gets no Fyne head (a title and a close button): the app paints its own bar. |
| 120 Hz | Frames are asked for 120 times a second (ProMotion screens), not 60. |
| Shared programs | On a phone or a tablet, `canvas.Shader` objects of one fragment source share one compiled program (`internal/painter/gl/shader_share.go`). A program was built for each `Shader.Name`, the first time it was drawn, on the thread that draws. Inbetween draws its canvas as tiles, each a Shader of its own with the same source (the picture's, a live effect's, a moved layer's, a played frame's): dozens of compiles, tens of milliseconds each on an iPad, the first time anything was done, with the screen still for all of it. Each shader keeps its own textures and its own uniforms: before one is drawn, every uniform a shader of the program has set is set to this shader's value (0 when it never gave one), as in a program of its own. Computers keep a program a name, as Fyne has it (`-tags inbshare` tries the sharing there). |
| Pace | The desktop loop ticks at the fastest screen's refresh (60 at least; twice it on Wayland, where the compositor says when a frame may be drawn: one is caught within half a refresh), not at a fixed 60: a 120 or 144 Hz screen gets its frames, and a 59.88 Hz one doesn't beat against a 60 Hz tick. It keeps when the frames went to the screen and how far apart (the refresh as it is, within a tenth of the mode's: a TV's 24 or 25 too, 60 where the mode says none), and an app is told before each frame it may draw when that frame should show (`SetFrameHook`, asserted on the driver): Inbetween Finish plays a film's frame for that moment, so 24 a second on 60 Hz keep three refreshes then two. `internal/pace` (its tests need no display). |
| Language | `lang.SetLanguage("en")`: an app chooses the language of Fyne's own words (a dialog's buttons, a text field's Cut/Copy/Paste menu, the file dialogs), whatever the computer's language is, and it stays chosen as translations are added (`""`: the system's again). Inbetween's words are all English: on a French computer Fyne's came out French in the middle of them (a stock dialog's Oui and Non). `SystemLocale` and a device's `Locale` stay the system's. |
| Release off the window | A drag released where nothing takes a click (off the window: on a Mac the release comes there, the pointer over the Dock or the desktop) still reaches the object dragged as its `MouseUp`, as a release over another object does. Fyne ended the drag and dropped the release: Inbetween's canvas kept the stroke open (saved later, at whatever frame was showing by then, so undo took it from the wrong frame without going there) and its timeline went on dragging a drawing with the button up. |
| Held modifier repeats | A modifier key held down repeats (Windows repeats Shift, Ctrl and Alt), and each repeat keeps it held in the driver's `CurrentKeyModifiers`. Fyne took a repeat for the key let go: half a second after Shift went down the driver said it was up while it was still held, and Inbetween, which checks its own count of the keys against the driver's, let go of Shift in the middle of a row of Shift strokes with the pen. |
| Key watch | `desktop.KeyWatcher`: a window's canvas tells of every key pressed and let go in it, whatever has the keys. The canvas's `OnKeyUp` hears a key only while nothing is focused: Shift pressed on Inbetween's canvas and let go in a value box went up unheard, and the app held it (every click a straight line) until it was pressed again; Space, held for the hand, stuck the same way. |
| Keys by place | A letter or punctuation key the layout types no Latin character with (Arabic's W types ص) is named by its place on a US keyboard, as GLFW's key codes are. It came unnamed, and an app's one-key shortcuts did nothing until the layout was switched back (Ctrl shortcuts were found by place already). Latin layouts keep their own letters (AZERTY's A is A). |
| Tab with nothing focused | `desktop.TabStarter`: `SetTabStartsFocus(false)` makes Tab pressed with nothing focused a typed key of the canvas's like any other, its repeats too, not a jump to the first field. In Inbetween's main window a Tab typed on the drawing put the caret in a panel's text box, which then took the keys meant for the shortcuts. With a field focused Tab moves the focus on as ever. |
| Focus at a press | A press takes the keys from what has them only when none of its handlers gave them (`FocusAsks` counts the calls of `Focus`), and a release takes nothing. A press that opened a field and gave it the keys had them taken back at once (Inbetween gave them again after the event), and a selection dragged out of a text field and let go beside it ended the editing. The tablets' touches the same. |
| Pop-up gone | An overlay taken away tells what had the keys in it that it lost them (the stack already as it now is), and `widget.PopUp.OnHidden` says when a pop-up goes, a tap beside it included. A field in a closed pop-up went on thinking it had the keys (an inline rename ended only at the next press), and Inbetween looked at a pop-up's visibility every 80 ms to know it was gone. |
| Layout at the window's size | A window the system doesn't give the size Fyne asks for (a window manager keeping it maximized or tiled, Windows cutting it to its screen, as it is made too; content bigger swapped in, a resize, a new scale, the window shown) is laid out at the size it has, and a new scale the system tells of (Windows) is taken at once. Fyne laid it out at the size it asked for, drawn from the window's bottom left with the pointer read by it: clicks landed on what was drawn above or below (Inbetween checked each window's layout against its size five times a second). |
| Texture parts | `Shader.TextureChanged(name, parts...)`: an image written again in place hands the GPU only the parts told (`glTexSubImage2D`, the rest of the texture as it was), at the shader's next paint (the parts of one not drawn wait for it). Fyne makes a shader's texture again only from an image it hasn't had, all of it: Inbetween handed each of its canvas tiles over as a new image whenever a few of its pixels changed, a tile's megabyte for a brush's dab, every tile in view for a frame flipped. An image put in place of another goes whole, as ever. On every GL: desktop, ES, gomobile (`glfnTexSubImage2D`), WebGL. |

The touch IDs, UIScene and painter fixes are bugs any Fyne app on iOS hits,
and keys by place, focus at a press, pop-up gone, layout at the window's
size and texture parts any Fyne app anywhere: worth offering to Fyne as
pull requests, after which they drop out of here.

## Moving to a new Fyne

    git fetch upstream --tags          # upstream: github.com/fyne-io/fyne
    git rebase --onto vX.Y.Z v2.8.2 inbetween
    git tag vX.Y.Z-inbetween.1
    git push origin inbetween vX.Y.Z-inbetween.1

then point Inbetween's go.mod replace at the new tag (`go mod tidy`) and
build its apps.
