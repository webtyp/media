| Test | Rule |
|---|---|
| [TestConstraints](../media_test.go) | the constraints builder: `Camera`, `Microphone`, `And`, `Front`, `Back`, `Device`, and a zero `Constraints` is nil |
| [TestAll](../frontend/frontend_test.go) | in the browser: `Request(Constraints{})` → `ErrNoMediaRequested`, constraints as JavaScript, typed errors (`InsecureContext`, `AttachToNonMedia`, `DevicesWithoutPermission`), `StopTwice`, and the photo: `TakePhotoBeforeAttach` → `ErrNoVideoAttached`, `TakePhotoIsJPEG` (a 2400×1200 canvas is the camera: `SmallerPhoto` is 1920 px wide, `FullQualityPhoto` 2400), `TakePhotoAfterStop` → `ErrStreamNotLive` |
| [TestSimulateCamera_AComputerWithoutCameraGetsOne](../frontend/simulate_test.go) | with `enumerateDevices` answering no device, `SimulateCamera()`: `Devices()` lists one `KindCamera`; `Request(media.Camera())` gives a live stream with video of `VideoSize` 1280×720 that `TakePhoto` turns into a photo once attached and playing |
| [TestAttachTo_SilentCameraPlaysByItself](../frontend/attach_test.go) | a `<video autoplay>` given a stream with no sound by `AttachTo` plays within 2 s, with no `play()` call |
