---
PLAN: "feat: Stream.TakePhoto — the frame the video shows now, as a JPEG"
TAG: v0.1.0
EXECUTOR: jules
REVIEWER: none
---

> Read AGENTS.md at the repo root before any change.
> **Finish by yourself:** when the delivery check passes, commit, push and open the pull request. Never ask whether to
> proceed or finalize — nobody answers, and a session that waits ends without your work. Commit after every stage.
> Never run `git reset`, `git restore`, `git checkout -- <file>` or `git stash` on your own work.
> Never write `go.sum`/`go.mod` lines by hand: only `go get` and `go mod tidy` write them. If a module cannot be
> fetched, stop and say so in the PR.

# Plan: `media.Stream.TakePhoto`

Origin: `mjosefa-cms` FICHA_CLINICA_DOCUMENTOS master, D6 (F1): the doctor takes photos from the endoscope's video
(capture card = a camera to the browser), by a button on screen or by the endoscope's own button.

## Tools
```bash
go install webtyp.com/devflow/cmd/gotest@latest
export PATH="$PATH:$(go env GOPATH)/bin"
go install webtyp.com/lang/cmd/langc@latest
export GOPRIVATE='webtyp.com/*' GOFLAGS=-mod=mod
go get webtyp.com/image@v0.1.26
```

## Ecosystem search
`grep -rli 'TakePhoto\|grabFrame\|drawImage\|captureStream' ~/Dev/Project/webtyp --include=*.go` → only
`webtyp/image/browser/compress.go`: `Compress(source js.Value, Config)` draws any image source on an `OffscreenCanvas`
and encodes it. `createImageBitmap` accepts a `<video>` as source ([MDN](https://developer.mozilla.org/en-US/docs/Web/API/Window/createImageBitmap#image)),
so **reuse**: `TakePhoto` passes the attached `<video>` to `Compress`; no second encoder.

## Design gate
1. **Prior art.** The web takes a photo of a live stream by drawing the `<video>` on a canvas and encoding it
   ([MDN: taking still photos with getUserMedia](https://developer.mozilla.org/en-US/docs/Web/API/Media_Capture_and_Streams_API/Taking_still_photos)).
   `ImageCapture.takePhoto()` exists only in Chromium ([MDN ImageCapture](https://developer.mozilla.org/en-US/docs/Web/API/ImageCapture),
   not in Firefox or Safari), so it is not used. Capacitor's Camera returns the photo as bytes/data URL
   (unverified). We return bytes, like `Compress`.
2. **Names.** `stream.TakePhoto()` — what the doctor does. Errors: `ErrStreamNotLive`, `ErrNoVideoAttached`, `ErrNoFrameYet`.
3. **Ledger.** Concepts +1 method; ways to take a photo: +1 from zero.
4. **Where.** `media` owns the stream and already finds its `<video>` in `AttachTo`; encoding stays in `image/browser`.
5. **Deletes.** Nothing (new capability). The stale `README.md` ("Under construction… nothing is implemented yet",
   link to a `docs/PLAN.md` that is not permanent) is rewritten in Stage 2.

## APIs used
| symbol | signature | tag | file |
|---|---|---|---|
| `browser.Compress` | `func Compress(file js.Value, c Config) (Result, error)`; `ErrUnsupported` without `OffscreenCanvas` | `webtyp.com/image` v0.1.26 | `browser/compress.go:44` |
| `browser.Config` | `struct{ MaxEdge int; Quality float64; Type string }` | v0.1.26 | `browser/compress.go:19` |
| `browser.Result` | `struct{ Data []byte; Type string; Width, Height int }` | v0.1.26 | `browser/compress.go:32` |
| `browser.DefaultMaxEdge` | `const = 1920` | v0.1.26 | `browser/compress.go:15` |
| `await.Promise` | `func Promise(p js.Value) (js.Value, error)` (test only) | already in `go.mod` | — |

If a signature in the published tag differs from this table, stop and name the symbol in the PR; never adapt it by guessing.

## Stage 1 — `TakePhoto`, its errors and its tests
Apply this patch from the repo root (`git apply docs/takephoto.diff` after saving it there, then delete the file;
or edit by hand to the same result). It was compiled and its native tests run against `media` v0.0.39:
```diff
--- a/stream_wasm.go
+++ b/stream_wasm.go
@@ -7,12 +7,14 @@
 
 	"webtyp.com/dom"
 	"webtyp.com/fmt"
+	"webtyp.com/image/browser"
 )
 
 // Stream is a live capture. It stays live until Stop, or until the user revokes
 // access from the browser UI.
 type Stream struct {
 	value   js.Value
+	video   js.Value // the <video> AttachTo bound, read by TakePhoto; undefined until then
 	stopped bool
 }
 
@@ -46,9 +48,37 @@
 	}
 
 	domEl.Set(propSrcObject, s.value)
+	if tag == tagVideo {
+		s.video = domEl
+	}
 	return nil
 }
 
+// TakePhoto returns the frame the attached <video> shows now, as a JPEG no larger than
+// browser.DefaultMaxEdge pixels on its longest side. Call AttachTo with a <video> first.
+//
+//	photo, err := stream.TakePhoto() // photo[0:2] == 0xFF 0xD8
+func (s *Stream) TakePhoto() ([]byte, error) {
+	if !s.Live() {
+		return nil, ErrStreamNotLive
+	}
+	if s.video.IsUndefined() || s.video.IsNull() {
+		return nil, ErrNoVideoAttached
+	}
+	if s.video.Get(propReadyState).Int() < haveCurrentData {
+		return nil, ErrNoFrameYet
+	}
+	res, err := browser.Compress(s.video, browser.Config{
+		MaxEdge: browser.DefaultMaxEdge,
+		Quality: photoQuality,
+		Type:    photoType,
+	})
+	if err != nil {
+		return nil, err
+	}
+	return res.Data, nil
+}
+
 // Stop ends every track and releases the hardware. Safe to call twice.
 func (s *Stream) Stop() {
 	if s == nil || s.stopped || s.value.IsUndefined() || s.value.IsNull() {
--- a/errors.go
+++ b/errors.go
@@ -14,6 +14,9 @@
 	ErrNoMediaRequested          = fmt.Err("media: no media requested")
 	ErrNotInBrowser              = fmt.Err("media: not in browser environment")
 	ErrElementNotMedia           = fmt.Err("media: element is not a media element (<video> or <audio>)")
+	ErrStreamNotLive             = fmt.Err("media: the stream is not live")
+	ErrNoVideoAttached           = fmt.Err("media: attach the stream to a <video> before taking a photo")
+	ErrNoFrameYet                = fmt.Err("media: the video has no frame yet")
 )
 
 const (
--- a/media_nowasm.go
+++ b/media_nowasm.go
@@ -14,6 +14,11 @@
 	return ErrNotInBrowser
 }
 
+// TakePhoto returns ErrNotInBrowser under non-WASM builds.
+func (s *Stream) TakePhoto() ([]byte, error) {
+	return nil, ErrNotInBrowser
+}
+
 // Stop is a no-op stub.
 func (s *Stream) Stop() {}
 
--- a/constants.go
+++ b/constants.go
@@ -24,4 +24,14 @@
 	kindAudioInput      = "audioinput"
 	tagVideo            = "VIDEO"
 	tagAudio            = "AUDIO"
+	propReadyState      = "readyState"
 )
+
+// A photo is a JPEG at this quality: the format every viewer and PDF reads.
+const (
+	photoType    = "image/jpeg"
+	photoQuality = 0.9
+)
+
+// haveCurrentData is HTMLMediaElement.HAVE_CURRENT_DATA: the video has a frame to copy.
+const haveCurrentData = 2
--- a/media_test.go
+++ b/media_test.go
@@ -78,5 +78,8 @@
 	if s.HasAudio() {
 		t.Errorf("Stream.HasAudio() under !wasm = true, want false")
 	}
+	if _, err := s.TakePhoto(); err != ErrNotInBrowser {
+		t.Errorf("Stream.TakePhoto() under !wasm err = %v, want %v", err, ErrNotInBrowser)
+	}
 	s.Stop()
 }
--- a/media_wasm_test.go
+++ b/media_wasm_test.go
@@ -6,6 +6,7 @@
 	"syscall/js"
 	"testing"
 
+	"webtyp.com/await"
 	"webtyp.com/dom"
 	"webtyp.com/fmt"
 	"webtyp.com/jsvalue"
@@ -17,6 +18,7 @@
 	runTests(t)
 	testConstraintsJS(t)
 	testWASMSuite(t)
+	testTakePhoto(t)
 }
 
 // testConstraintsJS covers plan tests 1-4: the JavaScript MediaStreamConstraints
@@ -290,3 +292,56 @@
 		}
 	})
 }
+
+// testTakePhoto uses a canvas as the camera (canvas.captureStream), so no device is needed.
+func testTakePhoto(t *testing.T) {
+	win := js.Global()
+	doc := win.Get("document")
+	body := doc.Get("body")
+
+	canvas := doc.Call("createElement", "canvas")
+	canvas.Set("width", 64)
+	canvas.Set("height", 48)
+	ctx := canvas.Call("getContext", "2d")
+	ctx.Set("fillStyle", "#cc3333")
+	ctx.Call("fillRect", 0, 0, 64, 48)
+	s := newStream(canvas.Call("captureStream"))
+	defer s.Stop()
+
+	t.Run("TakePhotoBeforeAttach", func(t *testing.T) {
+		if _, err := s.TakePhoto(); err != ErrNoVideoAttached {
+			t.Fatalf("TakePhoto() before AttachTo err = %v, want ErrNoVideoAttached", err)
+		}
+	})
+
+	t.Run("TakePhotoIsJPEG", func(t *testing.T) {
+		videoEl := doc.Call("createElement", "video")
+		videoEl.Set("id", "test-photo-video")
+		videoEl.Set("muted", true)
+		body.Call("appendChild", videoEl)
+		defer body.Call("removeChild", videoEl)
+
+		el := dom.NewElement("video")
+		el.SetID("test-photo-video")
+		if err := s.AttachTo(*el); err != nil {
+			t.Fatalf("AttachTo(video) err = %v", err)
+		}
+		if _, err := await.Promise(videoEl.Call("play")); err != nil {
+			t.Fatalf("video.play() err = %v", err)
+		}
+		photo, err := s.TakePhoto()
+		if err != nil {
+			t.Fatalf("TakePhoto() err = %v", err)
+		}
+		if len(photo) < 3 || photo[0] != 0xFF || photo[1] != 0xD8 || photo[2] != 0xFF {
+			t.Fatalf("TakePhoto() is not a JPEG: first bytes % x", photo[:3])
+		}
+	})
+
+	t.Run("TakePhotoAfterStop", func(t *testing.T) {
+		s.Stop()
+		if _, err := s.TakePhoto(); err != ErrStreamNotLive {
+			t.Fatalf("TakePhoto() after Stop err = %v, want ErrStreamNotLive", err)
+		}
+	})
+}
```
What it does: `AttachTo` remembers the `<video>`; `TakePhoto` refuses a stopped stream, a stream with no `<video>` and a
video with no frame yet (`readyState < HAVE_CURRENT_DATA`), then encodes the frame as JPEG quality 0.9, longest side
≤ 1920 px. Tests: `!wasm` stub returns `ErrNotInBrowser`; in the browser a canvas is the camera.

## Stage 2 — translations
The repo has no `lang.json` yet: `langc sync .` creates it with the 12 messages of `errors.go` (9 existing + 3 new) in
8 languages. Spanish values:
| key | es |
|---|---|
| media: attach the stream to a <video> before taking a photo | media: conecta la transmisión a un <video> antes de tomar una foto |
| media: camera and microphone require a secure context | media: la cámara y el micrófono requieren un contexto seguro |
| media: constraints unsatisfiable | media: no se pueden cumplir las restricciones pedidas |
| media: device busy | media: el dispositivo está ocupado |
| media: element is not a media element (<video> or <audio>) | media: el elemento no es de medios (<video> o <audio>) |
| media: no device found | media: no se encontró ningún dispositivo |
| media: no media requested | media: no se pidió ningún medio |
| media: not in browser environment | media: no se está en un navegador |
| media: permission denied | media: permiso denegado |
| media: request aborted | media: solicitud cancelada |
| media: the stream is not live | media: la transmisión no está activa |
| media: the video has no frame yet | media: el video aún no tiene imagen |

Fill the other seven languages (zh, hi, ar, pt, fr, de, ru) with the same meaning. `langc sync .` must end with zero
untranslated keys and zero reuse warnings.

## Stage 3 — documentation
`README.md`, four sections in this order:
- **Why This Exists** — typed camera/microphone access with typed errors. Without: `navigator.mediaDevices.getUserMedia`
  promises, DOMException names, a canvas to take a photo. With: the block below. Link [MDN getUserMedia](https://developer.mozilla.org/en-US/docs/Web/API/MediaDevices/getUserMedia).
- **Before You Start** — secure context (HTTPS or `localhost`); `webtyp dev` serves HTTPS; outside the browser every call returns `ErrNotInBrowser`.
- **Step-by-Step Guide** — complete:
  ```go
  stream, err := media.Request(media.Camera())
  if err == media.ErrPermissionDenied {
  	return // the user said no
  }
  defer stream.Stop()
  video := dom.NewElement("video") // already in the page
  if err := stream.AttachTo(*video); err != nil {
  	return
  }
  photo, err := stream.TakePhoto() // JPEG bytes
  ```
  with links to [stream_wasm.go](../stream_wasm.go) and [errors.go](../errors.go).
- **Documentation Map** — `docs/ARCHITECTURE.md` | how a request, a stream and a photo work.

`docs/ARCHITECTURE.md` (create): Purpose; Components (`Constraints`, `Request`, `Stream`, `Devices`); Flow (request →
stream → AttachTo → TakePhoto through `image/browser`); Decisions (no `ImageCapture`: Chromium only; encoding reused
from `image/browser`).

`docs/TESTS.md` (create), header `| Test | Rule |`, one row per subtest of `media_wasm_test.go` and `media_test.go`,
including `TakePhotoBeforeAttach`, `TakePhotoIsJPEG`, `TakePhotoAfterStop` linked to `../media_wasm_test.go`.

## Delivery check
```bash
gotest
```
It must pass (native and browser tests). A PR that does not compile, or whose tests could not run, is a failed delivery.

| Stage | Files |
|---|---|
| 1 | `stream_wasm.go`, `media_nowasm.go`, `errors.go`, `constants.go`, `media_test.go`, `media_wasm_test.go`, `go.mod`, `go.sum` |
| 2 | `lang.json` |
| 3 | `README.md`, `docs/ARCHITECTURE.md`, `docs/TESTS.md` |
