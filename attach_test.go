//go:build wasm

package media

import (
	"testing"
	"time"
	"webtyp.com/js"

	"webtyp.com/dom"
)

// A camera's picture plays by itself once attached, with no tap: the <video> asks for autoplay, and AttachTo mutes a
// stream that has no sound, which the browser requires to autoplay. A paused picture could not give a photo.
func TestAttachTo_SilentCameraPlaysByItself(t *testing.T) {
	doc := js.Global().Get("document")
	canvas := doc.Call("createElement", "canvas")
	canvas.Call("getContext", "2d").Call("fillRect", 0, 0, 10, 10)
	s := newStream(canvas.Call("captureStream"))
	defer s.Stop()

	video := doc.Call("createElement", "video")
	video.Set("id", "attach-autoplay-video")
	video.Call("setAttribute", "autoplay", "") // as photocapture draws it: autoplay, never a play() call
	doc.Get("body").Call("appendChild", video)
	defer doc.Get("body").Call("removeChild", video)

	el := dom.NewElement("video")
	el.SetID("attach-autoplay-video")
	if err := s.AttachTo(*el); err != nil {
		t.Fatalf("AttachTo: %v", err)
	}
	for wait := 0; wait < 100 && video.Get("paused").Bool(); wait++ {
		time.Sleep(20 * time.Millisecond)
	}
	if video.Get("paused").Bool() {
		t.Fatal("the camera picture is still paused after AttachTo, want it playing by itself")
	}
}
