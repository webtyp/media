package frontend

import "syscall/js"

// The simulated camera: a 1280×720 picture at 30 frames a second, listed under this label.
const (
	simulatedWidth  = 1280
	simulatedHeight = 720
	simulatedFPS    = 30
	simulatedLabel  = "Simulated camera"
	simulatedID     = "simulated-camera"
)

// simulatedCamera is set once SimulateCamera has replaced the browser's camera functions.
var simulatedCamera bool

// SimulateCamera gives the browser a camera when the computer has none: navigator.mediaDevices lists a «Simulated
// camera» and a camera request gets a live moving picture (a canvas). A real camera, when there is one, is used as
// always. A demo calls it once, before the first Request; a second call does nothing.
//
//	frontend.SimulateCamera() // the gastroscopy case of a demo works on a laptop without a camera
func SimulateCamera() {
	md := js.Global().Get("navigator").Get(propMediaDevices)
	if simulatedCamera || !md.Truthy() {
		return
	}
	simulatedCamera = true
	realEnumerate := md.Get(propEnumerateDevs).Call("bind", md)
	realGetUserMedia := md.Get(propGetUserMedia).Call("bind", md)
	picture := movingPicture()

	// withCamera answers a list of devices: as it is when it has a camera, with the simulated one added otherwise.
	withCamera := js.FuncOf(func(_ js.Value, args []js.Value) any {
		list := args[0]
		if hasCamera(list) {
			return list
		}
		fake := js.Global().Get("Object").New()
		fake.Set(propKind, kindVideoInput)
		fake.Set(propLabel, simulatedLabel)
		fake.Set(propDeviceID, simulatedID)
		return js.Global().Get("Array").Call("from", list).Call("concat", js.Global().Get("Array").New(fake))
	})
	md.Set(propEnumerateDevs, js.FuncOf(func(js.Value, []js.Value) any {
		return realEnumerate.Invoke().Call("then", withCamera)
	}))
	md.Set(propGetUserMedia, js.FuncOf(func(_ js.Value, args []js.Value) any {
		constraints := args[0]
		answer := js.FuncOf(func(_ js.Value, list []js.Value) any {
			if hasCamera(list[0]) || !constraints.Get(propVideoRequest).Truthy() {
				return realGetUserMedia.Invoke(constraints)
			}
			return picture.Call("captureStream", simulatedFPS)
		})
		return realEnumerate.Invoke().Call("then", answer)
	}))
}

// hasCamera says whether a list of devices from enumerateDevices holds a camera.
func hasCamera(list js.Value) bool {
	for i := 0; i < list.Length(); i++ {
		if list.Index(i).Get(propKind).String() == kindVideoInput {
			return true
		}
	}
	return false
}

// movingPicture is a canvas that draws a red field with a light sweeping across it, frame after frame: a still picture
// would not show that the stream is live.
func movingPicture() js.Value {
	canvas := js.Global().Get("document").Call("createElement", "canvas")
	canvas.Set("width", simulatedWidth)
	canvas.Set("height", simulatedHeight)
	ctx := canvas.Call("getContext", "2d")
	var draw js.Func
	draw = js.FuncOf(func(_ js.Value, args []js.Value) any {
		ms := 0.0
		if len(args) > 0 {
			ms = args[0].Float()
		}
		x := float64(simulatedWidth) * (0.5 + 0.4*js.Global().Get("Math").Call("sin", ms/1500).Float())
		ctx.Set("fillStyle", "#7a1d26")
		ctx.Call("fillRect", 0, 0, simulatedWidth, simulatedHeight)
		light := ctx.Call("createRadialGradient", x, simulatedHeight/2, 10, x, simulatedHeight/2, simulatedHeight/2)
		light.Call("addColorStop", 0, "#f2b0a8")
		light.Call("addColorStop", 1, "rgba(122,29,38,0)")
		ctx.Set("fillStyle", light)
		ctx.Call("fillRect", 0, 0, simulatedWidth, simulatedHeight)
		js.Global().Call("requestAnimationFrame", draw)
		return nil
	})
	draw.Invoke(0) // the first frame now: a stream asked for at once has a picture
	return canvas
}
