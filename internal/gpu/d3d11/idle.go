//go:build windows

package d3d11

import (
	"time"
	"unsafe"
)

// A window that has drawn nothing for trimAfter gives back what its frames
// hold but the swap chain, as Metal's and Vulkan's renderers do: the textures
// of images, canvases and the glyph atlases, which the next frame makes and
// uploads again, those of effects' passes, the gradient stops and the
// instance buffer, and then what the driver allocated for the device on the
// app's behalf (IDXGIDevice3::Trim). Without it, a window left idle, or
// hidden in the tray, keeps every texture of its last frames, and those of
// layers gone that no sweep frees, as sweeps follow presented frames.
const trimAfter = 2 * time.Second

// idleTrim is the timer trimming the renderer once idle, and when it last
// drew a frame.
type idleTrim struct {
	timer *time.Timer
	drawn time.Time
}

// rendered notes that a frame was drawn, and arms the trim.
func (r *Renderer) rendered() {
	r.idle.drawn = time.Now()
	if r.post == nil {
		return
	}
	if r.idle.timer == nil {
		post := r.post
		r.idle.timer = time.AfterFunc(trimAfter, func() { post(r.trimIfIdle) })
		return
	}
	r.idle.timer.Reset(trimAfter)
}

// trimIfIdle trims once the window has drawn nothing for trimAfter, and
// waits for the rest of it otherwise. It runs on the main thread.
func (r *Renderer) trimIfIdle() {
	if r.swapChain == 0 {
		return // released
	}
	if since := time.Since(r.idle.drawn); since < trimAfter || r.pending || r.aside != "" {
		r.idle.timer.Reset(max(trimAfter-since, 100*time.Millisecond))
		return
	}
	r.releaseFrames()
}

// iidIDXGIDevice3 is IDXGIDevice3's, whose Trim (method 17) has the driver
// free what it allocated on the device's behalf, once its context's state is
// cleared and flushed.
var iidIDXGIDevice3 = [16]byte{0x6c, 0x89, 0x07, 0x60, 0x44, 0x32, 0xfd, 0x4a, 0xbf, 0x18, 0xa6, 0xd3, 0xbe, 0xda, 0x50, 0x23}

const dxgiDevice3Trim = 17

// releaseFrames frees what the frames use but the swap chain: the next frame
// builds and draws whole, making the textures again.
func (r *Renderer) releaseFrames() {
	ctxCall(r.ctx, ctxClearState)
	for id, t := range r.images {
		freeTexture(t)
		delete(r.images, id)
	}
	for id, t := range r.canvases {
		freeCanvas(t)
		delete(r.canvases, id)
	}
	for _, t := range []*texture{&r.mask, &r.color, &r.grab, &r.backdrop[0], &r.backdrop[1], &r.blurTmp[0], &r.blurTmp[1], &r.stops} {
		free(&t.rtv)
		free(&t.srv)
		free(&t.tex)
		*t = texture{}
	}
	for i := range r.blurred {
		t := &r.blurred[i]
		free(&t.rtv)
		free(&t.srv)
		free(&t.tex)
	}
	r.blurred, r.used = nil, 0
	free(&r.instBuf)
	r.instCap = 0
	// What the builder replays reads the textures freed: it builds anew,
	// and the next frame draws whole.
	classes, noClasses := r.b.Classes, r.b.NoClasses
	r.b.Release()
	r.b.Classes, r.b.NoClasses = classes, noClasses
	r.diff.Release()
	r.held = false
	ctxCall(r.ctx, ctxFlush)
	var dev3 uintptr
	if !failed(call(r.device, 0, uintptr(unsafe.Pointer(&iidIDXGIDevice3)), uintptr(unsafe.Pointer(&dev3)))) {
		call(dev3, dxgiDevice3Trim)
		free(&dev3)
	}
}
