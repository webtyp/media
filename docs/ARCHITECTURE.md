# Architecture — media

## Purpose

Give Go code in the browser the camera and microphone with typed errors, and a photo of what the camera shows.

## Components

- `Constraints` (`constraints.go`, shared root): what to ask for — `Camera()`, `Microphone()`, `Front()`, `Back()`, `Device(id)`.
- `Request` (`frontend/request.go`): calls `getUserMedia`, maps each `DOMException` to a typed error.
- `Stream` (`frontend/stream.go`): `AttachTo` a `<video>`/`<audio>`, `TakePhoto(media.PhotoSize)` (`photo_size.go`: `SmallerPhoto` or `FullQualityPhoto`), `Live`, `Stop`.
- `Devices` (`frontend/devices.go`): the cameras and microphones the browser lists.

## Flow

`Request` → `Stream` → `AttachTo(<video>)` (the stream remembers the video) → `TakePhoto` passes that `<video>` to
`webtyp.com/image/frontend.Compress`, which draws it on an `OffscreenCanvas` and encodes a JPEG (quality 0.9).

## Decisions

- **Two places, no build tags** (BUILD_DESTINATIONS D25): the root holds what both sides read (`Constraints`, the
  errors); `frontend/` holds what touches `navigator`. There is no server stub: code that cannot run on a server does
  not compile there.

- **No `ImageCapture`**: only Chromium has it; drawing the `<video>` works in every browser.
- **One encoder**: `image/browser` already compresses uploads; `TakePhoto` reuses it.
- **A stopped stream, a stream without `<video>` and a video without a frame are errors**, never an empty photo.
