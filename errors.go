package media

import (
	"webtyp.com/fmt"
)

var (
	ErrPermissionDenied         = fmt.Err("media: permission denied")
	ErrNoDevice                 = fmt.Err("media: no device found")
	ErrDeviceBusy               = fmt.Err("media: device busy")
	ErrConstraintsUnsatisfiable = fmt.Err("media: constraints unsatisfiable")
	ErrInsecureContext          = fmt.Err("media: camera and microphone require a secure context")
	ErrAborted                  = fmt.Err("media: request aborted")
	ErrNoMediaRequested         = fmt.Err("media: no media requested")
	ErrNotInBrowser             = fmt.Err("media: not in browser environment")
	ErrElementNotMedia          = fmt.Err("media: element is not a media element (<video> or <audio>)")
	ErrStreamNotLive            = fmt.Err("media: the stream is not live")
	ErrNoVideoAttached          = fmt.Err("media: attach the stream to a <video> before taking a photo")
	ErrNoFrameYet               = fmt.Err("media: the video has no frame yet")
)
