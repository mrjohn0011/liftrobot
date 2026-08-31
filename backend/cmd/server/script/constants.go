package script

import "time"

// Constants shared across scripts in this package.
const (
	centerThresholdMm    = 20 // marker is considered centered (by dx) below this
	maxConsecutiveMisses = 5  // give up after this many consecutive frames without the marker

	// frameSettleDelay gives the camera pipeline time to capture and publish
	// a frame reflecting the post-stop scene before we read one. Without it,
	// the next frame delivered after the robot reports idle can be one that
	// was already in flight (captured while still moving), causing scripts to
	// misjudge the marker's position.
	frameSettleDelay = 200 * time.Millisecond
)
