// Command embedprobe shows a swap chain cleared red through ui.NativeView
// (EmbedView), for a screenshot on a Windows runner. Scratch, not for main.
package main

import (
	"log"
	"syscall"
	"time"
	"unsafe"

	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/native"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type guid struct {
	a    uint32
	b, c uint16
	d    [8]byte
}

var (
	iidFactory2  = guid{0x50c83a1c, 0xe072, 0x4c48, [8]byte{0x87, 0xb0, 0x36, 0x30, 0xfa, 0x36, 0xa6, 0xd0}}
	iidTexture2D = guid{0x6f15aaf2, 0xd208, 0x4e89, [8]byte{0x9a, 0xb4, 0x48, 0x95, 0x35, 0xd3, 0x4f, 0x9c}}
)

func call(obj uintptr, slot int, args ...uintptr) uintptr {
	vt := *(*uintptr)(unsafe.Pointer(obj))
	fn := *(*uintptr)(unsafe.Pointer(vt + uintptr(slot)*unsafe.Sizeof(uintptr(0))))
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{obj}, args...)...)
	return r
}

type view uintptr

func (v view) NativeView() uintptr { return uintptr(v) }

func swapChain() uintptr {
	d3d := syscall.NewLazyDLL("d3d11.dll").NewProc("D3D11CreateDevice")
	dxgi := syscall.NewLazyDLL("dxgi.dll").NewProc("CreateDXGIFactory2")
	var dev, ctx uintptr
	if hr, _, _ := d3d.Call(0, 1, 0, 0x20, 0, 0, 7, uintptr(unsafe.Pointer(&dev)), 0, uintptr(unsafe.Pointer(&ctx))); int32(hr) < 0 {
		if hr, _, _ := d3d.Call(0, 5, 0, 0x20, 0, 0, 7, uintptr(unsafe.Pointer(&dev)), 0, uintptr(unsafe.Pointer(&ctx))); int32(hr) < 0 {
			log.Fatalf("D3D11CreateDevice %#x", uint32(hr))
		}
	}
	var factory uintptr
	if hr, _, _ := dxgi.Call(0, uintptr(unsafe.Pointer(&iidFactory2)), uintptr(unsafe.Pointer(&factory))); int32(hr) < 0 {
		log.Fatalf("CreateDXGIFactory2 %#x", uint32(hr))
	}
	desc := [12]uint32{100, 50, 87 /* B8G8R8A8 */, 0, 1, 0, 0x20, 2, 0, 3, 1, 0}
	var sc uintptr
	if hr := call(factory, 24, dev, uintptr(unsafe.Pointer(&desc)), 0, uintptr(unsafe.Pointer(&sc))); int32(hr) < 0 {
		log.Fatalf("CreateSwapChainForComposition %#x", uint32(hr))
	}
	var tex, rtv uintptr
	call(sc, 9, 0, uintptr(unsafe.Pointer(&iidTexture2D)), uintptr(unsafe.Pointer(&tex)))
	if hr := call(dev, 9, tex, 0, uintptr(unsafe.Pointer(&rtv))); int32(hr) < 0 {
		log.Fatalf("CreateRenderTargetView %#x", uint32(hr))
	}
	red := [4]float32{1, 0, 0, 1}
	call(ctx, 50, rtv, uintptr(unsafe.Pointer(&red)))
	if hr := call(sc, 8, 0, 0); int32(hr) < 0 {
		log.Fatalf("Present %#x", uint32(hr))
	}
	log.Printf("swap chain %#x presented red", sc)
	return sc
}

func main() {
	mygo.App.WhenReady(func() {
		v := view(swapChain())
		mygo.NewWindow(mygo.WindowOptions{Title: "embedprobe", Width: 400, Height: 300, Content: ui.View(func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(255, 255, 255)), s.Padding(40), s.Gap(10)).Children(func() {
				ui.Text("above the swap chain")
				ui.NativeView(v).Style(s.Width(200), s.Height(100), s.Radius(24)).Children(func() {
					ui.Text("over it")
				})
				ui.Text("below it")
			})
		})})
		time.AfterFunc(12*time.Second, func() { mygo.App.Quit() })
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
