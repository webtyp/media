package media

// Keys of the JavaScript MediaStreamConstraints object that Constraints writes.
const (
	propVideo         = "video"
	propAudio         = "audio"
	propFacingMode    = "facingMode"
	propDeviceID      = "deviceId"
	propExact         = "exact"
	facingUser        = "user"
	facingEnvironment = "environment"
	propWidth         = "width"
	propHeight        = "height"
	propIdeal         = "ideal"
)

// The size asked for every camera: 4K, so the browser picks the largest the device supports.
const (
	highestWidth  int64 = 4096
	highestHeight int64 = 2160
)

// Browser properties and values the browser side reads.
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
	propKind            = "kind"
	propLabel           = "label"
	propVideoRequest    = "video"
	propMuted           = "muted"
	propReadyState      = "readyState"
	kindVideoInput      = "videoinput"
	kindAudioInput      = "audioinput"
	tagVideo            = "VIDEO"
	tagAudio            = "AUDIO"
)

// A photo is a JPEG, the format every viewer and PDF reads: at photoQuality when smaller, at fullPhotoQuality and with
// no resize (noResize is image.CompressConfig's «keep the size») when full quality.
const (
	photoType        = "image/jpeg"
	photoQuality     = 0.9
	fullPhotoQuality = 0.95
	noResize         = 0
)

// haveCurrentData is HTMLMediaElement.HAVE_CURRENT_DATA: the video has a frame to copy.
const haveCurrentData = 2

// A photo asked as the camera opens is tried again every frameRetry until its first picture arrives, up to
// firstFrameWait (milliseconds): a slow computer or a capture card takes a moment.
const (
	frameRetry     = 100
	firstFrameWait = 3000
)
