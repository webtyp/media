package media

import (
	"webtyp.com/await"
	"webtyp.com/dom"
	"webtyp.com/fmt"
	"webtyp.com/image"
	"webtyp.com/js"
)

// Stream is a live capture. It stays live until Stop, or until the user revokes
// access from the browser UI.
type Stream struct {
	value   js.Value
	video   js.Value // the <video> AttachTo bound, read by TakePhoto; undefined until then
	stopped bool
}

func newStream(v js.Value) *Stream {
	return &Stream{value: v}
}

// AttachTo binds the stream to a media element so it renders. The element must
// be a <video> for video, or an <audio> for audio-only. A <video> of a stream with no sound (a camera alone) is
// muted, so the browser lets its autoplay start without a tap: a paused picture cannot give a photo.
func (s *Stream) AttachTo(el dom.Element) error {
	id := el.GetID()
	if id == "" {
		return ErrElementNotMedia
	}
	doc := js.Global().Get("document")
	if doc.IsUndefined() || doc.IsNull() {
		return ErrNotInBrowser
	}
	domEl := doc.Call("getElementById", id)
	if domEl.IsUndefined() || domEl.IsNull() {
		return ErrElementNotMedia
	}

	tagVal := domEl.Get(propTagName)
	if tagVal.IsUndefined() || tagVal.IsNull() {
		return ErrElementNotMedia
	}
	tag := fmt.ToUpper(tagVal.String())
	if tag != tagVideo && tag != tagAudio {
		return ErrElementNotMedia
	}

	if tag == tagVideo && !s.HasAudio() {
		domEl.Set(propMuted, true)
	}
	domEl.Set(propSrcObject, s.value)
	if tag == tagVideo {
		s.video = domEl
	}
	return nil
}

// TakePhoto returns the frame the attached <video> shows now, as a JPEG of the size asked: SmallerPhoto (no
// larger than image.DefaultMaxEdge pixels on its longest side) or FullQualityPhoto (every pixel the
// camera gives). Call AttachTo with a <video> first. A photo asked before the camera gives its first picture waits for
// it, up to firstFrameWait.
//
//	photo, err := stream.TakePhoto(SmallerPhoto) // photo[0:2] == 0xFF 0xD8
func (s *Stream) TakePhoto(size PhotoSize) ([]byte, error) {
	config := image.CompressConfig{MaxEdge: image.DefaultMaxEdge, Quality: photoQuality, Type: photoType}
	if size == FullQualityPhoto {
		config = image.CompressConfig{MaxEdge: noResize, Quality: fullPhotoQuality, Type: photoType}
	}
	for waited := 0; ; waited += frameRetry {
		photo, err := s.copyFrame(config)
		if err == nil || err == ErrStreamNotLive || err == ErrNoVideoAttached || waited >= firstFrameWait {
			return photo, err
		}
		if err := pause(frameRetry); err != nil {
			return nil, err
		}
	}
}

// copyFrame encodes the frame the video shows now. It fails for a moment while the camera opens: the browser says the
// video has a frame slightly before it lets anybody copy it.
func (s *Stream) copyFrame(config image.CompressConfig) ([]byte, error) {
	if !s.Live() {
		return nil, ErrStreamNotLive
	}
	if s.video.IsUndefined() || s.video.IsNull() {
		return nil, ErrNoVideoAttached
	}
	if s.video.Get(propReadyState).Int() < haveCurrentData {
		return nil, ErrNoFrameYet
	}
	res, err := image.Compress(s.video, config)
	if err != nil {
		return nil, err
	}
	return res.Data, nil
}

// pause waits ms milliseconds without holding the page.
func pause(ms int) error {
	timer := js.FuncOf(func(_ js.Value, args []js.Value) any {
		js.Global().Call("setTimeout", args[0], ms)
		return nil
	})
	defer timer.Release()
	_, err := await.Promise(js.Global().Get("Promise").New(timer))
	return err
}

// Stop ends every track and releases the hardware. Safe to call twice.
func (s *Stream) Stop() {
	if s == nil || s.stopped || s.value.IsUndefined() || s.value.IsNull() {
		if s != nil {
			s.stopped = true
		}
		return
	}
	tracks := s.value.Call("getTracks")
	length := tracks.Get("length").Int()
	for i := 0; i < length; i++ {
		track := tracks.Index(i)
		track.Call("stop")
	}
	s.stopped = true
}

// Live reports whether any track is still running.
func (s *Stream) Live() bool {
	if s == nil || s.stopped || s.value.IsUndefined() || s.value.IsNull() {
		return false
	}
	tracks := s.value.Call("getTracks")
	length := tracks.Get("length").Int()
	for i := 0; i < length; i++ {
		track := tracks.Index(i)
		readyState := track.Get("readyState").String()
		if readyState == "live" {
			return true
		}
	}
	return false
}

// HasVideo reports whether video is active/granted.
func (s *Stream) HasVideo() bool {
	if s == nil || s.value.IsUndefined() || s.value.IsNull() {
		return false
	}
	videoTracks := s.value.Call("getVideoTracks")
	return videoTracks.Get("length").Int() > 0
}

// VideoSize is the size of the picture the camera gives now (the browser's settings of the video track), 0, 0 when
// the stream has no video.
//
//	w, h := stream.VideoSize() // 1920, 1080 from a full HD capture card
func (s *Stream) VideoSize() (width, height int) {
	if !s.HasVideo() {
		return 0, 0
	}
	settings := s.value.Call("getVideoTracks").Index(0).Call("getSettings")
	if w := settings.Get(propWidth); w.Truthy() {
		width = w.Int()
	}
	if h := settings.Get(propHeight); h.Truthy() {
		height = h.Int()
	}
	return width, height
}

// HasAudio reports whether audio is active/granted.
func (s *Stream) HasAudio() bool {
	if s == nil || s.value.IsUndefined() || s.value.IsNull() {
		return false
	}
	audioTracks := s.value.Call("getAudioTracks")
	return audioTracks.Get("length").Int() > 0
}
