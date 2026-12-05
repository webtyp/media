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
	propReadyState      = "readyState"
	kindVideoInput      = "videoinput"
	kindAudioInput      = "audioinput"
	tagVideo            = "VIDEO"
	tagAudio            = "AUDIO"
)

// A photo is a JPEG at this quality: the format every viewer and PDF reads.
const (
	photoType    = "image/jpeg"
	photoQuality = 0.9
)

// haveCurrentData is HTMLMediaElement.HAVE_CURRENT_DATA: the video has a frame to copy.
const haveCurrentData = 2
