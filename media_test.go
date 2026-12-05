package media

import (
	"testing"
)

// TestConstraints covers the builder state; the JavaScript object it becomes is asserted
// in frontend/frontend_test.go (testConstraintsJS).
func TestConstraints(t *testing.T) {
	if c := Camera(); !c.hasVideo || c.hasAudio {
		t.Errorf("Camera() = %+v, want video only", c)
	}
	if c := Microphone(); c.hasVideo || !c.hasAudio {
		t.Errorf("Microphone() = %+v, want audio only", c)
	}

	both := Camera().And(Microphone())
	if !both.hasVideo || !both.hasAudio {
		t.Errorf("Camera().And(Microphone()) = %+v, want video and audio", both)
	}

	if c := Camera().Front(); c.facingMode != facingUser {
		t.Errorf("Front() facingMode = %q, want %q", c.facingMode, facingUser)
	}
	if c := Camera().Back(); c.facingMode != facingEnvironment {
		t.Errorf("Back() facingMode = %q, want %q", c.facingMode, facingEnvironment)
	}
	if c := Camera().Device("abc"); c.deviceID != "abc" {
		t.Errorf("Device(\"abc\") deviceID = %q, want \"abc\"", c.deviceID)
	}

	if Camera().IsNil() {
		t.Errorf("Camera().IsNil() = true, want false")
	}
	if !(Constraints{}).IsNil() {
		t.Errorf("Constraints{}.IsNil() = false, want true")
	}
}
