package media

// PhotoSize says how big a photo taken from a camera is (Stream.TakePhoto).
//
//	photo, err := stream.TakePhoto(media.SmallerPhoto)
type PhotoSize uint8

const (
	// SmallerPhoto is at most 1920 px on its longest side, JPEG 0.9: a few hundred kilobytes, enough to read on any
	// screen. The zero value.
	SmallerPhoto PhotoSize = iota
	// FullQualityPhoto is every pixel the camera gives, JPEG 0.95: for pictures examined closely (a lesion, an
	// endoscopy), several megabytes each.
	FullQualityPhoto
)
