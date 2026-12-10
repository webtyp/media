package frontend

// Browser properties and values the frontend reads.
const (
	propNavigator       = "navigator"
	propMediaDevices    = "mediaDevices"
	propGetUserMedia    = "getUserMedia"
	propEnumerateDevs   = "enumerateDevices"
	propSrcObject       = "srcObject"
	propIsSecureContext = "isSecureContext"
	propLocation        = "location"
	propOrigin          = "origin"
	propTagName         = "tagName"
	propDeviceID        = "deviceId"
	propKind            = "kind"
	propLabel           = "label"
	propVideoRequest    = "video"
	propWidth           = "width"
	propMuted           = "muted"
	propHeight          = "height"
	propReadyState      = "readyState"
	kindVideoInput      = "videoinput"
	kindAudioInput      = "audioinput"
	tagVideo            = "VIDEO"
	tagAudio            = "AUDIO"
)

// A photo is a JPEG, the format every viewer and PDF reads: at photoQuality when smaller, at fullPhotoQuality and with
// no resize (noResize is imagefrontend.Config's «keep the size») when full quality.
const (
	photoType        = "image/jpeg"
	photoQuality     = 0.9
	fullPhotoQuality = 0.95
	noResize         = 0
)

// haveCurrentData is HTMLMediaElement.HAVE_CURRENT_DATA: the video has a frame to copy.
const haveCurrentData = 2
