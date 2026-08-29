package script

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/mrjohn0011/liftrobot/cmd/server/vision"
)

// --- helpers ---

func makeParams(markerID int) json.RawMessage {
	raw, _ := json.Marshal(findMarkerParams{MarkerID: markerID})
	return raw
}

func runScript(d *fakeDeps, markerID int) error {
	r := newRunnerWithDeps(d)
	return (&FindMarkerScript{}).Run(r.ctx, makeParams(markerID), d)
}

func frameWith(markerID int, dx float64) vision.Frame {
	return vision.Frame{Markers: []vision.Marker{{Id: markerID, Dx: dx}}}
}

func emptyFrame() vision.Frame { return vision.Frame{} }

func idle() []byte { return []byte(`{"action":"idle"}`) }

// --- Run: parameter validation ---

// Missing marker_id (zero value) returns an error immediately without touching deps.
func TestRun_MissingMarkerID(t *testing.T) {
	d := newFakeDeps()
	r := newRunnerWithDeps(d)
	err := (&FindMarkerScript{}).Run(r.ctx, makeParams(0), d)
	if err == nil {
		t.Fatal("expected error for marker_id=0, got nil")
	}
}

// Marker not found at any servo angle — Run returns an error and resets servo to 90°.
func TestRun_MarkerNotFoundAnywhere(t *testing.T) {
	d := newFakeDeps()
	// Three angles × (idle + lookRetries+1 empty frames)
	for range []int{0, 90, 180} {
		d.robotMsgs <- idle()
		for i := 0; i <= lookRetries; i++ {
			d.frames <- emptyFrame()
		}
	}

	err := runScript(d, 3)
	if err == nil {
		t.Fatal("expected error when marker not found, got nil")
	}

	d.mu.Lock()
	last := d.sentCmds[len(d.sentCmds)-1]
	d.mu.Unlock()
	if last.Cmd != "servo" || last.Angle != 90 {
		t.Errorf("expected last cmd to reset servo to 90°, got %+v", last)
	}
}

// --- opposite ---

// opposite("right") returns "left".
func TestOpposite_RightToLeft(t *testing.T) {
	if got := opposite("right"); got != "left" {
		t.Errorf("expected left, got %q", got)
	}
}

// opposite("left") returns "right".
func TestOpposite_LeftToRight(t *testing.T) {
	if got := opposite("left"); got != "right" {
		t.Errorf("expected right, got %q", got)
	}
}

// --- Run: happy path ---

// Full script run: marker found at servo 90° (dx>0), then centered after one
// pulse at the minimum pulse duration.
func TestRun_HappyPath(t *testing.T) {
	d := newFakeDeps()
	// scanForMarker: angle 0 → no marker, angle 90 → marker found dx=50
	d.robotMsgs <- idle()
	for i := 0; i <= lookRetries; i++ {
		d.frames <- emptyFrame()
	}
	d.robotMsgs <- idle()
	d.frames <- frameWith(3, 50)
	// centerByPulses: servo reset → idle, pulses shrinking to pulseMinMs, then centered
	d.robotMsgs <- idle()
	// pulse 300ms: still off-center, same direction
	d.robotMsgs <- idle()
	d.frames <- frameWith(3, 50)
	// pulse 300ms: centered but pulse > pulseMinMs → halve to 150
	d.robotMsgs <- idle()
	d.frames <- frameWith(3, 5)
	// pulse 150ms: centered but pulse > pulseMinMs → halve to pulseMinMs (100)
	d.robotMsgs <- idle()
	d.frames <- frameWith(3, 5)
	// pulse 100ms: centered at minimum pulse → success
	d.robotMsgs <- idle()
	d.frames <- frameWith(3, 5)

	if err := runScript(d, 3); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

// --- turnDirectionForAngle ---

// Servo at 0°: marker is to the left of center regardless of dx — robot must turn left.
func TestTurnDirectionForAngle_Servo0(t *testing.T) {
	if got := turnDirectionForAngle(0, 999); got != "left" {
		t.Errorf("expected left, got %q", got)
	}
}

// Servo at 180°: marker is to the right of center — robot must turn right.
func TestTurnDirectionForAngle_Servo180(t *testing.T) {
	if got := turnDirectionForAngle(180, -999); got != "right" {
		t.Errorf("expected right, got %q", got)
	}
}

// Servo at 90°: dx > 0 means marker is to the right — robot must turn right.
func TestTurnDirectionForAngle_Servo90_DxPositive(t *testing.T) {
	if got := turnDirectionForAngle(90, 50); got != "right" {
		t.Errorf("expected right, got %q", got)
	}
}

// Servo at 90°: dx < 0 means marker is to the left — robot must turn left.
func TestTurnDirectionForAngle_Servo90_DxNegative(t *testing.T) {
	if got := turnDirectionForAngle(90, -50); got != "left" {
		t.Errorf("expected left, got %q", got)
	}
}

// --- lookAtAngle ---

// Marker found on the first frame after servo settles — no retries needed.
func TestLookAtAngle_MarkerFoundImmediately(t *testing.T) {
	d := newFakeDeps()
	d.robotMsgs <- idle()
	d.frames <- frameWith(3, 20)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	m, found, err := lookAtAngle(ctx, d, 3, 90)
	if err != nil || !found || m.Id != 3 {
		t.Fatalf("expected marker found, got found=%v err=%v", found, err)
	}
}

// First frame is stale/blurred (no marker), marker appears on the second frame.
// Verifies that lookRetries allows recovering from one bad frame.
func TestLookAtAngle_MarkerFoundOnRetry(t *testing.T) {
	d := newFakeDeps()
	d.robotMsgs <- idle()
	d.frames <- emptyFrame()     // first frame: no marker (motion blur / stale)
	d.frames <- frameWith(3, 20) // second frame: marker visible

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	_, found, err := lookAtAngle(ctx, d, 3, 90)
	if err != nil || !found {
		t.Fatalf("expected marker found on retry, got found=%v err=%v", found, err)
	}
}

// All lookRetries frames are empty — marker genuinely not visible at this angle.
func TestLookAtAngle_MarkerNotFound(t *testing.T) {
	d := newFakeDeps()
	d.robotMsgs <- idle()
	for i := 0; i <= lookRetries; i++ {
		d.frames <- emptyFrame()
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	_, found, err := lookAtAngle(ctx, d, 3, 90)
	if err != nil || found {
		t.Fatalf("expected marker not found, got found=%v err=%v", found, err)
	}
}

// --- scanForMarker ---

// Marker found at servo 0° — robot must turn left.
func TestScanForMarker_FoundAt0(t *testing.T) {
	d := newFakeDeps()
	// angle 0: idle + marker frame
	d.robotMsgs <- idle()
	d.frames <- frameWith(3, 0)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	dir, found, err := scanForMarker(ctx, d, 3)
	if err != nil || !found || dir != "left" {
		t.Fatalf("expected found=true dir=left, got found=%v dir=%q err=%v", found, dir, err)
	}
}

// Marker not found at 0°, found at 90° with dx > 0 — robot must turn right.
func TestScanForMarker_FoundAt90_DxPositive(t *testing.T) {
	d := newFakeDeps()
	// angle 0: idle + no marker (all retries)
	d.robotMsgs <- idle()
	for i := 0; i <= lookRetries; i++ {
		d.frames <- emptyFrame()
	}
	// angle 90: idle + marker with dx > 0
	d.robotMsgs <- idle()
	d.frames <- frameWith(3, 50)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	dir, found, err := scanForMarker(ctx, d, 3)
	if err != nil || !found || dir != "right" {
		t.Fatalf("expected found=true dir=right, got found=%v dir=%q err=%v", found, dir, err)
	}
}

// Marker not found at 0° or 90°, found at 180° — robot must turn right.
func TestScanForMarker_FoundAt180(t *testing.T) {
	d := newFakeDeps()
	for _, angle := range []int{0, 90} {
		_ = angle
		d.robotMsgs <- idle()
		for i := 0; i <= lookRetries; i++ {
			d.frames <- emptyFrame()
		}
	}
	// angle 180: idle + marker
	d.robotMsgs <- idle()
	d.frames <- frameWith(3, 0)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	dir, found, err := scanForMarker(ctx, d, 3)
	if err != nil || !found || dir != "right" {
		t.Fatalf("expected found=true dir=right, got found=%v dir=%q err=%v", found, dir, err)
	}
}

// Marker not found at any servo angle — scanForMarker returns found=false.
func TestScanForMarker_NotFound(t *testing.T) {
	d := newFakeDeps()
	for range []int{0, 90, 180} {
		d.robotMsgs <- idle()
		for i := 0; i <= lookRetries; i++ {
			d.frames <- emptyFrame()
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	_, found, err := scanForMarker(ctx, d, 3)
	if err != nil || found {
		t.Fatalf("expected not found, got found=%v err=%v", found, err)
	}
}

// --- overshotDirection ---

func TestOvershotDirection_Right(t *testing.T) {
	if overshotDirection("right", -5) != true {
		t.Error("expected overshoot when turning right but dx went negative")
	}
	if overshotDirection("right", 5) != false {
		t.Error("expected no overshoot when turning right and dx still positive")
	}
}

func TestOvershotDirection_Left(t *testing.T) {
	if overshotDirection("left", 5) != true {
		t.Error("expected overshoot when turning left but dx went positive")
	}
	if overshotDirection("left", -5) != false {
		t.Error("expected no overshoot when turning left and dx still negative")
	}
}

// --- centerByPulses ---

// Marker is centered on the very first pulse, but pulse duration starts at
// pulseStartMs (300) — the search must keep halving until it reaches
// pulseMinMs before declaring success.
func TestCenterByPulses_CenteredOnFirstFrame(t *testing.T) {
	d := newFakeDeps()
	d.robotMsgs <- idle() // servo reset

	d.robotMsgs <- idle()
	d.frames <- frameWith(3, 5) // centered at 300ms → halve to 150
	d.robotMsgs <- idle()
	d.frames <- frameWith(3, 5) // centered at 150ms → halve to 100
	d.robotMsgs <- idle()
	d.frames <- frameWith(3, 5) // centered at 100ms → success

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := centerByPulses(ctx, d, 3, "right"); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

// Marker stays off-center in the same direction across pulses — pulse
// duration does not change, direction does not change, until it centers.
func TestCenterByPulses_SameDirectionRepeatsPulse(t *testing.T) {
	d := newFakeDeps()
	d.robotMsgs <- idle() // servo reset

	d.robotMsgs <- idle()
	d.frames <- frameWith(3, 50) // still off-center, same direction (right, dx>0)
	d.robotMsgs <- idle()
	d.frames <- frameWith(3, 40) // still off-center, same direction
	d.robotMsgs <- idle()
	d.frames <- frameWith(3, 5) // centered at 300ms → halve to 150
	d.robotMsgs <- idle()
	d.frames <- frameWith(3, 5) // centered at 150ms → halve to 100
	d.robotMsgs <- idle()
	d.frames <- frameWith(3, 5) // centered at 100ms → success

	var cmds []RobotCmd
	d.onSendRobotCmd = func(cmd RobotCmd) { cmds = append(cmds, cmd) }

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := centerByPulses(ctx, d, 3, "right"); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	var turns []RobotCmd
	for _, c := range cmds {
		if c.Cmd == "left" || c.Cmd == "right" {
			turns = append(turns, c)
		}
	}
	if len(turns) != 5 {
		t.Fatalf("expected 5 turn pulses, got %d: %+v", len(turns), turns)
	}
	if turns[0].Timeout != pulseStartMs || turns[1].Timeout != pulseStartMs {
		t.Errorf("expected first two pulses to stay at %dms, got %+v", pulseStartMs, turns[:2])
	}
	for _, tc := range turns {
		if tc.Cmd != "right" {
			t.Errorf("expected all turns to stay right, got %+v", turns)
			break
		}
	}
}

// Marker overshoots (dx sign flips relative to travel direction) — direction
// reverses and pulse duration halves.
func TestCenterByPulses_Overshoot_ReversesAndHalves(t *testing.T) {
	d := newFakeDeps()
	d.robotMsgs <- idle() // servo reset

	d.robotMsgs <- idle()
	d.frames <- frameWith(3, -20) // turning right but dx went negative → overshoot
	d.robotMsgs <- idle()
	d.frames <- frameWith(3, 5) // centered at 150ms → halve to 100
	d.robotMsgs <- idle()
	d.frames <- frameWith(3, 5) // centered at 100ms → success

	var cmds []RobotCmd
	d.onSendRobotCmd = func(cmd RobotCmd) { cmds = append(cmds, cmd) }

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := centerByPulses(ctx, d, 3, "right"); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	var turns []RobotCmd
	for _, c := range cmds {
		if c.Cmd == "left" || c.Cmd == "right" {
			turns = append(turns, c)
		}
	}
	if len(turns) != 3 {
		t.Fatalf("expected 3 turn pulses, got %d: %+v", len(turns), turns)
	}
	if turns[0].Cmd != "right" || turns[0].Timeout != pulseStartMs {
		t.Errorf("expected first pulse right/%dms, got %+v", pulseStartMs, turns[0])
	}
	if turns[1].Cmd != "left" || turns[1].Timeout != pulseStartMs/2 {
		t.Errorf("expected reversal pulse left/%dms, got %+v", pulseStartMs/2, turns[1])
	}
}

// Marker disappears from the frame after a pulse — treated as overshoot:
// direction reverses and pulse duration halves.
func TestCenterByPulses_MarkerLost_ReversesAndHalves(t *testing.T) {
	d := newFakeDeps()
	d.robotMsgs <- idle() // servo reset

	d.robotMsgs <- idle()
	d.frames <- emptyFrame() // marker lost after pulse → reverse, halve
	d.robotMsgs <- idle()
	d.frames <- frameWith(3, 5) // centered at 150ms → halve to 100
	d.robotMsgs <- idle()
	d.frames <- frameWith(3, 5) // centered at 100ms → success

	var cmds []RobotCmd
	d.onSendRobotCmd = func(cmd RobotCmd) { cmds = append(cmds, cmd) }

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := centerByPulses(ctx, d, 3, "right"); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	var turns []RobotCmd
	for _, c := range cmds {
		if c.Cmd == "left" || c.Cmd == "right" {
			turns = append(turns, c)
		}
	}
	if len(turns) != 3 {
		t.Fatalf("expected 3 turn pulses, got %d: %+v", len(turns), turns)
	}
	if turns[1].Cmd != "left" || turns[1].Timeout != pulseStartMs/2 {
		t.Errorf("expected reversal pulse left/%dms, got %+v", pulseStartMs/2, turns[1])
	}
}

// Marker is lost for maxConsecutiveMisses pulses in a row — centerByPulses
// gives up and returns an error.
func TestCenterByPulses_TooManyMisses_Fails(t *testing.T) {
	d := newFakeDeps()
	d.robotMsgs <- idle() // servo reset

	for i := 0; i < maxConsecutiveMisses; i++ {
		d.robotMsgs <- idle()
		d.frames <- emptyFrame()
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	err := centerByPulses(ctx, d, 3, "right")
	if err == nil {
		t.Fatal("expected error after too many consecutive misses, got nil")
	}
}

// A frame with the marker resets the consecutive-miss counter, so misses
// don't accumulate across separated failures.
func TestCenterByPulses_MissesResetOnSighting(t *testing.T) {
	d := newFakeDeps()
	d.robotMsgs <- idle() // servo reset

	// One miss, then a sighting (resets counter), then repeated misses that
	// individually stay under the limit.
	d.robotMsgs <- idle()
	d.frames <- emptyFrame() // miss 1/5 → reverse to left, halve to 150
	d.robotMsgs <- idle()
	d.frames <- frameWith(3, -5) // sighting, centered (turning left, dx<0 expected) → resets misses, halve to 75→100
	d.robotMsgs <- idle()
	d.frames <- frameWith(3, 5) // centered at 100ms → success

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := centerByPulses(ctx, d, 3, "right"); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

// WaitFrame fails during the pulse loop (camera disconnect) — an error is
// returned without attempting to stop (the firmware already self-stopped).
func TestCenterByPulses_WaitFrameError(t *testing.T) {
	d := newFakeDeps()
	d.robotMsgs <- idle() // servo reset
	d.robotMsgs <- idle()
	close(d.frames) // camera disconnects before any frame arrives

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	err := centerByPulses(ctx, d, 3, "right")
	if err == nil {
		t.Fatal("expected error after camera disconnect, got nil")
	}
}

// Robot disconnects before confirming idle after a pulse — centerByPulses
// propagates that error.
func TestCenterByPulses_PulseIdle_RobotDisconnect(t *testing.T) {
	d := newFakeDeps()
	d.robotMsgs <- idle() // servo reset
	close(d.robotMsgs)    // disconnect before pulse idle confirmation

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	err := centerByPulses(ctx, d, 3, "right")
	if err == nil {
		t.Fatal("expected error when robot disconnects during pulse, got nil")
	}
}

// --- SendRobotCmd wire format ---

// Full happy-path run: verify the exact sequence and parameters of every RobotCmd sent.
func TestRun_SendsCorrectCommands(t *testing.T) {
	d := newFakeDeps()
	// scanForMarker: angle 0 → no marker, angle 90 → found dx=50
	d.robotMsgs <- idle()
	for i := 0; i <= lookRetries; i++ {
		d.frames <- emptyFrame()
	}
	d.robotMsgs <- idle()
	d.frames <- frameWith(3, 50)
	// centerByPulses: servo reset → idle, then pulses shrinking 300→150→100, each centered
	d.robotMsgs <- idle()
	d.robotMsgs <- idle()
	d.frames <- frameWith(3, 5)
	d.robotMsgs <- idle()
	d.frames <- frameWith(3, 5)
	d.robotMsgs <- idle()
	d.frames <- frameWith(3, 5)

	if err := runScript(d, 3); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := []RobotCmd{
		{Cmd: "servo", Angle: 0},
		{Cmd: "servo", Angle: 90},
		{Cmd: "servo", Angle: 90},
		{Cmd: "right", Speed: turnSpeed, Timeout: pulseStartMs},
		{Cmd: "right", Speed: turnSpeed, Timeout: pulseStartMs / 2},
		{Cmd: "right", Speed: turnSpeed, Timeout: pulseMinMs},
	}

	d.mu.Lock()
	got := d.sentCmds
	d.mu.Unlock()

	if len(got) != len(want) {
		t.Fatalf("expected %d commands, got %d: %+v", len(want), len(got), got)
	}
	for i, w := range want {
		if got[i] != w {
			t.Errorf("cmd[%d]: expected %+v, got %+v", i, w, got[i])
		}
	}
}
