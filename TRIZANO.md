# Patches carried for Trizano

This branch is MyGo `v1.0.0-beta.6` plus the patches below, which
[Trizano](https://github.com/1molchuan/Trizano) builds its desktop client
with. Each is one commit, written to be offered upstream as it is.

| Commit subject | Platform | What it does |
|---|---|---|
| d3d11: give back what frames use once the window is idle | Windows, GPU | Releases instance buffers and trims the device two seconds after the last frame |
| ui: let a layer's canvas go as the layer goes | all | A fading layer's texture is freed with the layer, not a GC and 120 frames later |
| ui: let the frame drawn in memory go once the GPU draws | GPU | Frees the first frame's CPU image once the GPU has taken over |
| windows: present only what changed of a frame drawn on the CPU | Windows, CPU | Sends the damaged rectangles to the screen, not the whole window |
| ui, windows: give back the CPU renderer's frame while hidden, its canvases' scratch once idle | CPU | Frees the window-sized frame of a hidden window and the scratch canvas of an idle one |
| ui: let the GPU renderer, and with the last the device, go while a window stays hidden | GPU | Drops the renderer, then the device, ten seconds after the window hides |
| ui: let the frame drawn on the CPU go once the window is idle | CPU | Frees the window-sized frame two seconds after the last one |
| richtext: stop blinking the caret after 30 s, as ui's text inputs do | all | Lets a window with a focused rich text input go idle |
| metal: keep two drawables on a display of 60 Hz or less | macOS | One window-sized drawable less while drawing |
| metal: let the spare drawables of the old size go as the window trims | macOS | One window-sized drawable less once trimmed |
| metal: let MYGO_METAL_TRIM set how long an idle window waits to trim | macOS | For measuring |
| ui: let go of the touch, drop and drag handlers of recycled nodes | all | Views no longer stay reachable from handler tables after their nodes are reused |
| ui: make a dialog's backdrop fade once per transition | all | One style per transition, not one per dialog opened |
| richtext: tell whether an input method composes in a document's editor | all | `Document.Composing()`, as text inputs have, for a placeholder laid over a rich text editor |
| windows: take a touch screen as the primary pointer only on a tablet | Windows | A laptop with a touch screen and a mouse is no longer a coarse pointer without hover (Chromium's rule) |
| ui/editor: show in the context menu the keys the editor runs each command on | all | The editor's own context menu shows the keys of `State.Bindings`, not the defaults |

The Metal patches have only been vetted for `GOOS=darwin`, and the Windows
ones compiled and run under Linux's tests: measure before relying on them.
The pointer patch has not run on a Windows machine either.
