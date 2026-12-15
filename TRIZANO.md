# Patches carried for Trizano

This branch is MyGo `v1.0.0-beta.10` plus the patches below, which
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
| ui/editor: draw an inlay in a color of its own | all | `Inlay.Color` draws an inlay in its own color, `LineNumber` when zero |
| ui: a List keeps its offset as its items run again (#3461) (#3471) | all | Upstream's `b740b2f0`, in `v1.0.0-beta.12`, picked as it is: a list no longer forgets its rows' heights as its items change, which threw a view scrolled by the wheel inside a tall row to the end whenever a row came |

The Metal patches have only been vetted for `GOOS=darwin`, and the Windows
ones compiled and run under Linux's tests: measure before relying on them.
The pointer patch has not run on a Windows machine either.

## Moving to a new upstream release

The patches moved from `v1.0.0-beta.6` (tag `v1.0.0-beta.6-trizano.3`) to
`v1.0.0-beta.10` one by one, each still one commit. None of them is
covered by `v1.0.0-beta.7` to `v1.0.0-beta.10`, so all are carried. Two
changed on the way:

- "let a layer's canvas go as the layer goes" met a conflict beside the
  layer copies a drag draws (#3207), and keeps both.
- "present only what changed of a frame drawn on the CPU" draws a hidden
  window's frame, and the next, whole: PresentPixels now keeps a frame
  drawn in memory while the window is hidden to paint as it shows (#3234),
  which rectangles drawn into the hidden window would leave stale.

The image blur textures D3D11 now reuses (#3215) are freed with the rest
by its idle trim. The frame #3234 keeps is a copy a window not shown yet
holds; one hidden after showing holds its frames and draws none.

### Covered upstream, no longer carried

None so far. "a List keeps its offset as its items run again" is upstream's
own commit, picked ahead of its release: a branch from `v1.0.0-beta.12` or
later has it already.
