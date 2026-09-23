package script

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"time"

	"github.com/mrjohn0011/liftrobot/cmd/server/dlog"
	"github.com/mrjohn0011/liftrobot/cmd/server/vision"
)

// FindMarkerScript scans with the servo camera at 0°, 90°, 180°.
// When the marker is found, it resets the servo to 90°, turns the robot
// body toward the marker's last known side to bring it back into frame,
// then turns in short pulses, binary-searching the pulse duration to
// center the marker in the frame.
//
// Parameters: {"cmd":"script", "name":"find_marker", "marker_id":3}
type FindMarkerScript struct{}

type findMarkerParams struct {
	MarkerID int `json:"marker_id"`
}

const (
	lookRetries = 2 // extra frames to try if marker not found after servo settles
	turnSpeed   = 40

	pulseStartMs = 300 // initial turn pulse duration
	pulseMinMs   = 100 // smallest pulse; success requires this floor

	acquireForwardPulseMs   = 300 // pulse duration while acquiring in the scanned direction
	acquireForwardAttempts  = 5   // max pulses before reversing
	acquireBackwardPulseMs  = 100 // pulse duration after reversing
	acquireBackwardAttempts = 10  // max pulses before giving up
)

func (s *FindMarkerScript) Run(ctx context.Context, raw json.RawMessage, deps ScriptDeps) error {
	var params findMarkerParams
	if err := json.Unmarshal(raw, &params); err != nil {
		return fmt.Errorf("find_marker: bad params: %w", err)
	}
	if params.MarkerID == 0 {
		return fmt.Errorf("find_marker: marker_id is required")
	}

	return findMarker(ctx, deps, params.MarkerID)
}

// findMarker scans for markerID (see scanForMarker) and, once spotted,
// centers it in frame (see centerByPulses). Shared by find_marker and any
// other script that needs the robot body turned to face a marker before
// proceeding (e.g. deliver, before approaching a shelf marker).
func findMarker(ctx context.Context, deps ScriptDeps, markerID int) error {
	log.Printf("find_marker: searching for marker %d", markerID)

	dir, found, err := scanForMarker(ctx, deps, markerID)
	if err != nil {
		return err
	}
	if !found {
		_ = deps.SendRobotCmd(RobotCmd{Cmd: "servo", Angle: 90})
		return fmt.Errorf("find_marker: marker %d not found in field of view", markerID)
	}

	return centerByPulses(ctx, deps, markerID, dir)
}

// scanForMarker sweeps the servo across 0°, 90°, 180° looking for the marker.
// Returns the turn direction to center the robot body, and true if found.
func scanForMarker(ctx context.Context, deps ScriptDeps, markerID int) (dir string, found bool, err error) {
	for _, angle := range []int{0, 90, 180} {
		marker, seen, err := lookAtAngle(ctx, deps, markerID, angle)
		if err != nil {
			return "", false, err
		}
		if !seen {
			dlog.Debugf("script.findMarker", "marker %d not seen at servo=%d°", markerID, angle)
			continue
		}
		dir := turnDirectionForAngle(angle, marker.Dx)
		log.Printf("find_marker: marker %d found at servo=%d°, dx=%.0fmm, will turn %s",
			markerID, angle, marker.Dx, dir)
		return dir, true, nil
	}
	dlog.Debugf("script.findMarker", "marker %d not seen at any of servo angles 0°/90°/180°", markerID)
	return "", false, nil
}

// turnDirectionForAngle determines which way to turn the robot body based on
// the servo angle at which the marker was spotted.
func turnDirectionForAngle(angle int, dx float64) string {
	switch angle {
	case 0:
		return "right"
	case 180:
		return "left"
	default: // 90°: use dx sign
		if dx > 0 {
			return "right"
		}
		return "left"
	}
}

// lookAtAngle points the servo to angle and reads one camera frame.
// Retries up to lookRetries extra frames to handle motion blur or stale frames.
// Returns the target marker and true if it is visible.
func lookAtAngle(ctx context.Context, deps ScriptDeps, markerID, angle int) (vision.Marker, bool, error) {
	if err := deps.SendRobotCmd(RobotCmd{Cmd: "servo", Angle: angle}); err != nil {
		return vision.Marker{}, false, fmt.Errorf("find_marker: set servo to %d°: %w", angle, err)
	}
	if _, err := deps.WaitRobotStatus(ctx, isIdle); err != nil {
		return vision.Marker{}, false, fmt.Errorf("find_marker: waiting for idle after servo: %w", err)
	}
	time.Sleep(frameSettleDelay)

	for attempt := 0; attempt <= lookRetries; attempt++ {
		frame, err := deps.WaitFrame(ctx)
		if err != nil {
			return vision.Marker{}, false, fmt.Errorf("find_marker: waiting for frame: %w", err)
		}
		if m, found := findMarkerInFrame(frame, markerID); found {
			dlog.Debugf("script.lookAtAngle", "marker %d found at servo=%d° on attempt %d/%d, dx=%.0fmm",
				markerID, angle, attempt, lookRetries, m.Dx)
			return m, true, nil
		}
		dlog.Debugf("script.lookAtAngle", "marker %d not found at servo=%d° on attempt %d/%d", markerID, angle, attempt, lookRetries)
	}
	return vision.Marker{}, false, nil
}

// opposite returns the opposite horizontal direction.
func opposite(dir string) string {
	if dir == "left" {
		return "right"
	}
	return "left"
}

// stopAndWait sends stop and blocks until the robot reports idle.
func stopAndWait(ctx context.Context, deps ScriptDeps) error {
	if err := deps.SendRobotCmd(RobotCmd{Cmd: "stop"}); err != nil {
		return fmt.Errorf("find_marker: stop: %w", err)
	}
	if _, err := deps.WaitRobotStatus(ctx, isIdle); err != nil {
		return fmt.Errorf("find_marker: waiting for idle after stop: %w", err)
	}
	return nil
}

// overshotDirection reports whether dx is on the wrong side for dir to still
// be closing the gap — i.e. the previous turn(s) already passed the center.
func overshotDirection(dir string, dx float64) bool {
	if dir == "right" {
		return dx < 0
	}
	return dx > 0
}

// pulseTurn sends a single turn pulse of durationMs in dir and blocks until
// the firmware self-stops (via its timeout) and reports idle.
func pulseTurn(ctx context.Context, deps ScriptDeps, dir string, durationMs int) error {
	if err := deps.SendRobotCmd(RobotCmd{Cmd: dir, Speed: turnSpeed, Timeout: durationMs}); err != nil {
		return fmt.Errorf("find_marker: send turn %s: %w", dir, err)
	}
	if _, err := deps.WaitRobotStatus(ctx, isIdle); err != nil {
		return fmt.Errorf("find_marker: waiting for idle after turn: %w", err)
	}
	time.Sleep(frameSettleDelay)
	return nil
}

// acquireMarker turns the robot body toward dir (the side where the scan
// phase spotted the marker) in acquireForwardPulseMs pulses, up to
// acquireForwardAttempts times, until the marker reappears in frame. If it
// is still not seen, it reverses direction and tries acquireBackwardAttempts
// pulses of acquireBackwardPulseMs. Returns the marker, the direction that
// found it, and true if acquired.
func acquireMarker(ctx context.Context, deps ScriptDeps, markerID int, dir string) (vision.Marker, string, bool, error) {
	if frame, err := deps.WaitFrame(ctx); err != nil {
		return vision.Marker{}, dir, false, fmt.Errorf("find_marker: waiting for frame: %w", err)
	} else if m, found := findMarkerInFrame(frame, markerID); found {
		log.Printf("find_marker: marker %d already in frame at dx=%.0fmm, skipping acquire turn", markerID, m.Dx)
		return m, dir, true, nil
	}

	attempts := []struct {
		pulseMs int
		count   int
	}{
		{acquireForwardPulseMs, acquireForwardAttempts},
		{acquireBackwardPulseMs, acquireBackwardAttempts},
	}

	for i, stage := range attempts {
		if i > 0 {
			dir = opposite(dir)
			log.Printf("find_marker: marker %d not acquired, reversing to %s at %dms pulses",
				markerID, dir, stage.pulseMs)
		}

		for attempt := 0; attempt < stage.count; attempt++ {
			if err := pulseTurn(ctx, deps, dir, stage.pulseMs); err != nil {
				return vision.Marker{}, dir, false, err
			}

			frame, err := deps.WaitFrame(ctx)
			if err != nil {
				return vision.Marker{}, dir, false, fmt.Errorf("find_marker: waiting for frame: %w", err)
			}

			if m, found := findMarkerInFrame(frame, markerID); found {
				log.Printf("find_marker: marker %d acquired at dx=%.0fmm turning %s", markerID, m.Dx, dir)
				return m, dir, true, nil
			}
			dlog.Debugf("script.acquireMarker", "marker %d not acquired turning %s, attempt %d/%d at %dms pulse",
				markerID, dir, attempt+1, stage.count, stage.pulseMs)
		}
	}

	return vision.Marker{}, dir, false, nil
}

// centerByPulses resets the servo to 90°, acquires the marker in frame by
// turning the robot body toward it, then fine-tunes with short pulses,
// binary-searching the pulse duration down to pulseMinMs until the marker
// is centered in the frame at that minimum duration, or gives up after too
// many consecutive misses.
func centerByPulses(ctx context.Context, deps ScriptDeps, markerID int, dir string) error {
	if err := deps.SendRobotCmd(RobotCmd{Cmd: "servo", Angle: 90}); err != nil {
		return fmt.Errorf("find_marker: reset servo: %w", err)
	}
	if _, err := deps.WaitRobotStatus(ctx, isIdle); err != nil {
		return fmt.Errorf("find_marker: waiting for idle after servo reset: %w", err)
	}
	time.Sleep(frameSettleDelay)

	_, dir, found, err := acquireMarker(ctx, deps, markerID, dir)
	if err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("find_marker: could not reacquire marker %d after servo reset", markerID)
	}

	pulseMs := pulseStartMs
	misses := 0

	for {
		if err := pulseTurn(ctx, deps, dir, pulseMs); err != nil {
			return err
		}

		frame, err := deps.WaitFrame(ctx)
		if err != nil {
			return fmt.Errorf("find_marker: waiting for frame: %w", err)
		}

		m, found := findMarkerInFrame(frame, markerID)
		if !found {
			misses++
			log.Printf("find_marker: marker %d not seen after %dms pulse (%d/%d misses)",
				markerID, pulseMs, misses, maxConsecutiveMisses)
			if misses >= maxConsecutiveMisses {
				return fmt.Errorf("find_marker: lost marker %d after %d consecutive misses", markerID, misses)
			}
			dir = opposite(dir)
			pulseMs = int(math.Max(pulseMinMs, float64(pulseMs)/2))
			continue
		}

		misses = 0
		absDx := math.Abs(m.Dx)

		if absDx < centerThresholdMm {
			if pulseMs <= pulseMinMs {
				log.Printf("find_marker: marker %d centered (dx=%.0fmm, distance=%.0fmm, pulse=%dms)",
					markerID, m.Dx, m.Distance, pulseMs)
				return nil
			}
			pulseMs = int(math.Max(pulseMinMs, float64(pulseMs)/2))
			continue
		}

		if overshotDirection(dir, m.Dx) {
			dir = opposite(dir)
			pulseMs = int(math.Max(pulseMinMs, float64(pulseMs)/2))
			log.Printf("find_marker: overshot (dx=%.0fmm), reversing to %s at %dms", m.Dx, dir, pulseMs)
			continue
		}

		// Still off-center in the same direction: repeat the same pulse.
	}
}

func findMarkerInFrame(frame vision.Frame, markerID int) (vision.Marker, bool) {
	for _, m := range frame.Markers {
		if m.Id == markerID {
			return m, true
		}
	}
	return vision.Marker{}, false
}

func isIdle(msg []byte) bool {
	var state struct {
		Action string `json:"action"`
	}
	return json.Unmarshal(msg, &state) == nil && state.Action == "idle"
}
