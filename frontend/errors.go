package frontend

import (
	"webtyp.com/fmt"
	"webtyp.com/media"
)

const (
	domErrNotAllowed      = "NotAllowedError"
	domErrNotFound        = "NotFoundError"
	domErrNotReadable     = "NotReadableError"
	domErrOverconstrained = "OverconstrainedError"
	domErrSecurity        = "SecurityError"
	domErrAbort           = "AbortError"
)

func buildInsecureContextErr(origin string) error {
	msg := fmt.Sprintf("media: camera and microphone require a secure context; this page is served over http from %s. Run `webtyp dev`, which serves HTTPS, or install the development certificate on the device.", origin)
	return fmt.Err(msg)
}

func mapDOMException(name string) error {
	switch name {
	case domErrNotAllowed:
		return media.ErrPermissionDenied
	case domErrNotFound:
		return media.ErrNoDevice
	case domErrNotReadable:
		return media.ErrDeviceBusy
	case domErrOverconstrained:
		return media.ErrConstraintsUnsatisfiable
	case domErrSecurity:
		return media.ErrInsecureContext
	case domErrAbort:
		return media.ErrAborted
	default:
		return fmt.Err(fmt.Sprintf("media: %s", name))
	}
}

// errFromRejection maps a promise rejection surfaced by webtyp.com/await to a
// typed media error. A DOMException stringifies as "<name>: <message>", so the
// name is the text before the first ": "; a rejection with no usable name
// (await.ErrRejected) is treated as a permission failure — the safe default the
// platform itself falls back to.
func errFromRejection(err error) error {
	if err == nil {
		return nil
	}
	name := err.Error()
	if i := fmt.Index(name, ": "); i > 0 {
		name = name[:i]
	}
	switch name {
	case domErrNotAllowed, domErrNotFound, domErrNotReadable,
		domErrOverconstrained, domErrSecurity, domErrAbort:
		return mapDOMException(name)
	default:
		return media.ErrPermissionDenied
	}
}
