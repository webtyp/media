package frontend

import (
	"syscall/js"
	"testing"

	"webtyp.com/await"
	"webtyp.com/dom"
	"webtyp.com/media"
)

// On a computer with no camera, SimulateCamera makes the browser list one and answer a camera request with a live
// moving picture; a demo case of the gastroscopy room then works on any laptop.
func TestSimulateCamera_AComputerWithoutCameraGetsOne(t *testing.T) {
	md := js.Global().Get("navigator").Get("mediaDevices")
	realEnumerate, realGetUserMedia := md.Get("enumerateDevices"), md.Get("getUserMedia")
	noDevices := js.FuncOf(func(js.Value, []js.Value) any {
		return js.Global().Get("Promise").Call("resolve", js.Global().Get("Array").New())
	})
	md.Set("enumerateDevices", noDevices)
	defer func() {
		md.Set("enumerateDevices", realEnumerate)
		md.Set("getUserMedia", realGetUserMedia)
		noDevices.Release()
		simulatedCamera = false
	}()

	SimulateCamera()

	devices, err := Devices()
	if err != nil {
		t.Fatalf("Devices: %v", err)
	}
	if len(devices) != 1 || devices[0].Kind != KindCamera {
		t.Fatalf("devices = %+v, want the simulated camera alone", devices)
	}
	stream, err := Request(media.Camera())
	if err != nil {
		t.Fatalf("Request(Camera): %v", err)
	}
	defer stream.Stop()
	if !stream.Live() || !stream.HasVideo() {
		t.Fatal("the simulated camera must give a live video stream")
	}
	if w, h := stream.VideoSize(); w != simulatedWidth || h != simulatedHeight {
		t.Errorf("VideoSize = %d×%d, want the simulated %d×%d", w, h, simulatedWidth, simulatedHeight)
	}

	doc := js.Global().Get("document")
	video := doc.Call("createElement", "video")
	video.Set("id", "simulated-camera-video")
	video.Set("muted", true)
	doc.Get("body").Call("appendChild", video)
	defer doc.Get("body").Call("removeChild", video)
	el := dom.NewElement("video")
	el.SetID("simulated-camera-video")
	if err := stream.AttachTo(*el); err != nil {
		t.Fatalf("AttachTo: %v", err)
	}
	if _, err := await.Promise(video.Call("play")); err != nil {
		t.Fatalf("play: %v", err)
	}
	if _, err := stream.TakePhoto(media.SmallerPhoto); err != nil {
		t.Fatalf("TakePhoto from the simulated camera: %v", err)
	}
}
