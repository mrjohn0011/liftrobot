package script

import (
	"context"
	"testing"
	"time"

	"github.com/mrjohn0011/liftrobot/cmd/server/vision"
)

// --- helpers ---

// markerFrame builds a frame with the given marker id, distance (mm), dx
// (mm), and yaw (degrees).
func markerFrame(markerID int, distance, dx, angle float64) vision.Frame {
	return vision.Frame{Markers: []vision.Marker{{Id: markerID, Distance: distance, Dx: dx, Angle: angle}}}
}

// markerFrameWithDy builds a frame like markerFrame but with an explicit
// vertical offset (dy, mm), for tests exercising deliver's height math.
func markerFrameWithDy(markerID int, distance, dx, angle, dy float64) vision.Frame {
	return vision.Frame{Markers: []vision.Marker{{Id: markerID, Distance: distance, Dx: dx, Angle: angle, Dy: dy}}}
}

func turnCmds(cmds []RobotCmd) []RobotCmd {
	var turns []RobotCmd
	for _, c := range cmds {
		if c.Cmd == "left" || c.Cmd == "right" {
			turns = append(turns, c)
		}
	}
	return turns
}

// --- isAligned ---

func TestIsAligned_CenteredAndPerpendicular(t *testing.T) {
	m := vision.Marker{Dx: 10, Angle: 3}
	if !isAligned(m) {
		t.Errorf("expected aligned, got not aligned for %+v", m)
	}
}

func TestIsAligned_DxOutOfRange(t *testing.T) {
	m := vision.Marker{Dx: 30, Angle: 0}
	if isAligned(m) {
		t.Errorf("expected not aligned (dx out of range), got aligned for %+v", m)
	}
}

func TestIsAligned_AngleOutOfRange(t *testing.T) {
	m := vision.Marker{Dx: 0, Angle: 10}
	if isAligned(m) {
		t.Errorf("expected not aligned (angle out of range), got aligned for %+v", m)
	}
}

// --- approachMarker: far zone (unchanged heading correction) ---

// Marker far away and off-center: correctHeading pulses until centered, then
// a forward pulse is sent.
func TestApproachMarker_FarZone_CorrectsThenAdvances(t *testing.T) {
	d := newFakeDeps()
	d.frames <- markerFrame(3, 500, 50, 0) // far, off-center → correct heading
	d.robotMsgs <- idle()
	d.frames <- markerFrame(3, 500, 5, 0) // far, centered → forward pulse
	d.robotMsgs <- idle()
	d.frames <- markerFrame(3, approachWindowMaxMm, 5, 0) // enters window, aligned → final pulse
	d.robotMsgs <- idle()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := approachMarker(ctx, d, 3); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	d.mu.Lock()
	cmds := d.sentCmds
	d.mu.Unlock()

	turns := turnCmds(cmds)
	if len(turns) != 1 || turns[0].Cmd != "right" {
		t.Fatalf("expected one right turn correction, got %+v", turns)
	}
	last := cmds[len(cmds)-1]
	if last.Cmd != "forward" || last.Speed != grabFinalPulseSpeed || last.Timeout != grabFinalPulseMs {
		t.Errorf("expected final pulse forward/%d/%dms, got %+v", grabFinalPulseSpeed, grabFinalPulseMs, last)
	}
}

// --- approachMarker: capture window ---

// Marker inside the window and aligned: fires exactly one final pulse and
// returns without reading another frame.
func TestApproachMarker_Window_Aligned_FiresFinalPulse(t *testing.T) {
	d := newFakeDeps()
	d.frames <- markerFrame(3, 260, 5, 2) // inside window, aligned
	d.robotMsgs <- idle()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := approachMarker(ctx, d, 3); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	d.mu.Lock()
	cmds := d.sentCmds
	d.mu.Unlock()

	if len(cmds) != 1 {
		t.Fatalf("expected exactly one command (final pulse), got %+v", cmds)
	}
	if cmds[0].Cmd != "forward" || cmds[0].Speed != grabFinalPulseSpeed || cmds[0].Timeout != grabFinalPulseMs {
		t.Errorf("expected forward/%d/%dms, got %+v", grabFinalPulseSpeed, grabFinalPulseMs, cmds[0])
	}
}

// Marker inside the window but not aligned: backs off instead of turning in
// place, then resumes normal heading correction once back over the window.
func TestApproachMarker_Window_NotAligned_BacksOff(t *testing.T) {
	d := newFakeDeps()
	d.frames <- markerFrame(3, 260, 50, 0) // inside window, dx too large
	d.robotMsgs <- idle()                  // backoff idle
	d.frames <- markerFrame(3, approachWindowMaxMm+10, 5, 0)
	d.robotMsgs <- idle() // forward idle
	d.frames <- markerFrame(3, approachWindowMaxMm, 5, 0)
	d.robotMsgs <- idle() // final pulse idle

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := approachMarker(ctx, d, 3); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	d.mu.Lock()
	cmds := d.sentCmds
	d.mu.Unlock()

	if len(cmds) != 3 {
		t.Fatalf("expected 3 commands (backward, forward, final pulse), got %+v", cmds)
	}
	if cmds[0].Cmd != "backward" || cmds[0].Speed != approachBackoffSpeed || cmds[0].Timeout != approachBackoffTimeoutMs {
		t.Errorf("expected backward/%d/%dms, got %+v", approachBackoffSpeed, approachBackoffTimeoutMs, cmds[0])
	}
	if cmds[1].Cmd != "forward" || cmds[1].Speed != approachForwardSpeed {
		t.Errorf("expected forward after backing off, got %+v", cmds[1])
	}
	if cmds[2].Cmd != "forward" || cmds[2].Speed != grabFinalPulseSpeed {
		t.Errorf("expected final grab pulse, got %+v", cmds[2])
	}
}

// --- approachMarker: noisy detector tolerance ---

// A single dropped frame (detector miss) does not fail the script — it
// retries and continues once the marker reappears.
func TestApproachMarker_SingleMiss_DoesNotFail(t *testing.T) {
	d := newFakeDeps()
	d.frames <- emptyFrame() // one miss, treated as noise
	d.frames <- markerFrame(3, approachWindowMaxMm, 5, 0)
	d.robotMsgs <- idle()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := approachMarker(ctx, d, 3); err != nil {
		t.Fatalf("expected single miss to be tolerated, got error: %v", err)
	}
}

// maxConsecutiveMisses dropped frames in a row cause approachMarker to give
// up and return an error.
func TestApproachMarker_TooManyMisses_Fails(t *testing.T) {
	d := newFakeDeps()
	for i := 0; i < maxConsecutiveMisses; i++ {
		d.frames <- emptyFrame()
	}
	d.robotMsgs <- idle() // stopAndWait on failure

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	err := approachMarker(ctx, d, 3)
	if err == nil {
		t.Fatal("expected error after too many consecutive misses, got nil")
	}
}

// A sighting between misses resets the consecutive-miss counter, so
// non-consecutive misses never accumulate to the failure threshold.
func TestApproachMarker_MissesResetOnSighting(t *testing.T) {
	d := newFakeDeps()
	for i := 0; i < maxConsecutiveMisses-1; i++ {
		d.frames <- emptyFrame()
	}
	d.frames <- markerFrame(3, approachWindowMaxMm, 5, 0) // sighting resets counter
	d.robotMsgs <- idle()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := approachMarker(ctx, d, 3); err != nil {
		t.Fatalf("expected nil error after reset, got %v", err)
	}
}
