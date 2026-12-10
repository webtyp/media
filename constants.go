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
