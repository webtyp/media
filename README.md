# media
<img src="docs/img/badges.svg">

Typed camera, microphone and media-device access for WebTyp: `getUserMedia`, device enumeration, typed permission
errors and a photo of the live video.

## Why This Exists

[`getUserMedia`](https://developer.mozilla.org/en-US/docs/Web/API/MediaDevices/getUserMedia) answers with promises and
DOMException names, and a photo of the video needs a canvas.

| Without | With |
|---|---|
| promises, `DOMException` names to compare, a canvas and an encoder to take a photo | `frontend.Request(media.Camera())`, typed errors, `stream.TakePhoto(media.SmallerPhoto)` |

## Before You Start

- Secure context only (HTTPS or `localhost`); `webtyp dev` serves HTTPS.
- Two places: the root `webtyp.com/media` (what to ask for, the errors) is shared; `webtyp.com/media/frontend` (`Request`,
  `Stream`, `Devices`) builds only for the browser, so server code cannot call it.
- `Request` and `TakePhoto` wait for the browser: call them from a goroutine started by `Init` or by a click.

## Step-by-Step Guide

```go
stream, err := frontend.Request(media.Camera()) // import "webtyp.com/media/frontend"
if err == media.ErrPermissionDenied {
	return // the person said no
}
defer stream.Stop()
video := dom.NewElement("video") // already in the page, with its id
if err := stream.AttachTo(*video); err != nil {
	return
}
photo, err := stream.TakePhoto(media.SmallerPhoto) // JPEG bytes, longest side ≤ 1920 px
full, err := stream.TakePhoto(media.FullQualityPhoto) // every pixel the camera gives, JPEG 0.95

frontend.SimulateCamera() // a demo: with no camera on the computer, a moving test picture is the camera
```

Source: [frontend/stream.go](frontend/stream.go), [photo_size.go](photo_size.go), [frontend/simulate.go](frontend/simulate.go), [errors.go](errors.go), [constraints.go](constraints.go).

## Documentation Map

| Document | What it explains |
|---|---|
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | how a request, a stream and a photo work |
| [docs/TESTS.md](docs/TESTS.md) | what each test proves |
