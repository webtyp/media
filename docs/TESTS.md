| Test | Rule |
|---|---|
| [TestConstraints](../media_test.go) | the constraints builder: `Camera`, `Microphone`, `And`, `Front`, `Back`, `Device`, and a zero `Constraints` is nil |
| [TestAll](../frontend/frontend_test.go) | in the browser: `Request(Constraints{})` → `ErrNoMediaRequested`, constraints as JavaScript, typed errors (`InsecureContext`, `AttachToNonMedia`, `DevicesWithoutPermission`), `StopTwice`, and the photo: `TakePhotoBeforeAttach` → `ErrNoVideoAttached`, `TakePhotoIsJPEG` (a canvas is the camera), `TakePhotoAfterStop` → `ErrStreamNotLive` |
