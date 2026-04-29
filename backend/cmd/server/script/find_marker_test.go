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

// Full script run: marker found at servo 90° (dx>0), then centered after one turn.
func TestRun_HappyPath(t *testing.T) {
	d := newFakeDeps()
	// scanForMarker: angle 0 → no marker, angle 90 → marker found dx=50
	d.robotMsgs <- idle()
	for i := 0; i <= lookRetries; i++ {
		d.frames <- emptyFrame()
	}
	d.robotMsgs <- idle()
	d.frames <- frameWith(3, 50)
	// rotateToCenter: servo reset → idle, turn right, one frame centered
	d.robotMsgs <- idle()
	d.frames <- frameWith(3, 5)
	d.robotMsgs <- idle() // stopAndWait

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
	d.frames <- emptyFrame()   // first frame: no marker (motion blur / stale)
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

// --- rotateToCenter ---

// Marker is already centered on the first frame (|dx| < threshold) — robot stops immediately.
func TestRotateToCenter_CenteredOnFirstFrame(t *testing.T) {
	d := newFakeDeps()
	// servo reset to 90° → idle
	d.robotMsgs <- idle()
	// startTurn (no response needed)
	// first frame: marker centered
	d.frames <- frameWith(3, 5) // dx=5 < centerThresholdMm=10
	// stopAndWait → idle
	d.robotMsgs <- idle()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := rotateToCenter(ctx, d, 3, "right"); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

// Frames without the target marker are ignored — robot keeps turning
// until a frame with the marker arrives.
func TestRotateToCenter_IgnoresFramesWithoutMarker(t *testing.T) {
	d := newFakeDeps()
	d.robotMsgs <- idle() // servo reset
	d.frames <- emptyFrame()
	d.frames <- emptyFrame()
	d.frames <- frameWith(3, 5) // centered
	d.robotMsgs <- idle()       // stopAndWait

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := rotateToCenter(ctx, d, 3, "right"); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

// Robot overshoots: dx grows beyond overshootThreshold relative to previous reading.
// Expected sequence: stop → wait idle → turn in opposite direction.
func TestRotateToCenter_Overshoot_ReversesDirection(t *testing.T) {
	d := newFakeDeps()
	d.robotMsgs <- idle() // servo reset

	// First frame: dx=50 (sets prevAbsDx)
	d.frames <- frameWith(3, 50)
	// Second frame: dx=80 (grew by 30 > overshootThreshold=15) — overshoot
	d.frames <- frameWith(3, 80)
	// stopAndWait after overshoot
	d.robotMsgs <- idle()
	// After reversal: marker centered
	d.frames <- frameWith(3, 5)
	// stopAndWait after centering
	d.robotMsgs <- idle()

	var cmds []RobotCmd
	d.onSendRobotCmd = func(cmd RobotCmd) { cmds = append(cmds, cmd) }

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := rotateToCenter(ctx, d, 3, "right"); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	// Verify the reversal: after the initial "right" there must be a "left" turn.
	var turnCmds []string
	for _, c := range cmds {
		if c.Cmd == "left" || c.Cmd == "right" {
			turnCmds = append(turnCmds, c.Cmd)
		}
	}
	if len(turnCmds) < 2 || turnCmds[0] != "right" || turnCmds[1] != "left" {
		t.Errorf("expected turns [right left], got %v", turnCmds)
	}
}

// WaitFrame fails during centering loop (camera disconnect) — robot is stopped
// and an error is returned.
func TestRotateToCenter_WaitFrameError_StopsRobot(t *testing.T) {
	d := newFakeDeps()
	d.robotMsgs <- idle() // servo reset
	// No frames — camera disconnects immediately.
	close(d.frames)
	// stopAndWait after WaitFrame failure needs an idle message.
	d.robotMsgs <- idle()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	err := rotateToCenter(ctx, d, 3, "right")
	if err == nil {
		t.Fatal("expected error after camera disconnect, got nil")
	}
}

// Robot disconnects while stopAndWait is waiting for idle after centering —
// rotateToCenter returns that error.
func TestRotateToCenter_StopAndWait_RobotDisconnect(t *testing.T) {
	d := newFakeDeps()
	d.robotMsgs <- idle()       // servo reset
	d.frames <- frameWith(3, 5) // centered
	// Robot disconnects before confirming stop.
	close(d.robotMsgs)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	err := rotateToCenter(ctx, d, 3, "right")
	if err == nil {
		t.Fatal("expected error when robot disconnects during stop, got nil")
	}
}

// Robot disconnects while stopAndWait is waiting for idle during overshoot handling —
// rotateToCenter must propagate that error (not silently continue turning).
func TestRotateToCenter_Overshoot_StopAndWaitFails(t *testing.T) {
	d := newFakeDeps()
	d.robotMsgs <- idle()        // servo reset
	d.frames <- frameWith(3, 50) // prevAbsDx = 50
	d.frames <- frameWith(3, 80) // overshoot: 80 > 50+15 → stopAndWait called
	// Robot disconnects — stopAndWait cannot get idle confirmation.
	// If stopAndWait is skipped, startTurn succeeds and next frame centers → no error.
	// The test succeeds only if stopAndWait error is propagated.
	d.frames <- frameWith(3, 5) // centered — reached only if stopAndWait is skipped
	d.robotMsgs <- idle()       // stop-after-center — reached only if stopAndWait is skipped
	close(d.robotMsgs)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	err := rotateToCenter(ctx, d, 3, "right")
	if err == nil {
		t.Fatal("expected error when robot disconnects during overshoot stop, got nil")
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
	// rotateToCenter: servo reset → idle, turn right, one centered frame, stop → idle
	d.robotMsgs <- idle()
	d.frames <- frameWith(3, 5)
	d.robotMsgs <- idle()

	if err := runScript(d, 3); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := []RobotCmd{
		{Cmd: "servo", Angle: 0},
		{Cmd: "servo", Angle: 90},
		{Cmd: "servo", Angle: 90},
		{Cmd: "right", Speed: turnSpeed, Timeout: turnTimeoutMs},
		{Cmd: "stop"},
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

// After an overshoot and reversal, prevAbsDx is reset so the first frame
// in the new direction cannot trigger a spurious second overshoot.
func TestRotateToCenter_Overshoot_ResetsPrevDx(t *testing.T) {
	d := newFakeDeps()
	d.robotMsgs <- idle() // servo reset

	// Overshoot: dx goes 50 → 80
	d.frames <- frameWith(3, 50)
	d.frames <- frameWith(3, 80)
	d.robotMsgs <- idle() // stop after overshoot

	// First frame after reversal: dx=75 — higher than 80-after-reset would look,
	// but prevAbsDx was reset to MaxFloat64 so this must NOT trigger another reversal.
	d.frames <- frameWith(3, 75)
	// Converging frame: centered
	d.frames <- frameWith(3, 5)
	d.robotMsgs <- idle() // stop after centering

	var turnCmds []string
	d.onSendRobotCmd = func(cmd RobotCmd) {
		if cmd.Cmd == "left" || cmd.Cmd == "right" {
			turnCmds = append(turnCmds, cmd.Cmd)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := rotateToCenter(ctx, d, 3, "right"); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	// Exactly two turns: initial right, one reversal to left. No third turn.
	if len(turnCmds) != 2 || turnCmds[0] != "right" || turnCmds[1] != "left" {
		t.Errorf("expected exactly [right left], got %v", turnCmds)
	}
}
