package script

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"

	"github.com/mrjohn0011/liftrobot/cmd/server/vision"
)

// FindMarkerScript scans with the servo camera at 0°, 90°, 180°.
// When the marker is found, it resets the servo to 90° and rotates
// the robot body until the marker is centered in the frame.
//
// Parameters: {"cmd":"script", "name":"find_marker", "marker_id":3}
type FindMarkerScript struct{}

type findMarkerParams struct {
	MarkerID int `json:"marker_id"`
}

const (
	centerThresholdMm  = 10 // stop when |dx| drops below this
	overshootThreshold = 15 // reverse direction when dx grows by more than this vs previous reading
	lookRetries        = 2  // extra frames to try if marker not found after servo settles
	turnSpeed          = 30
	turnTimeoutMs      = 2000
)

func (s *FindMarkerScript) Run(ctx context.Context, raw json.RawMessage, deps ScriptDeps) error {
	var params findMarkerParams
	if err := json.Unmarshal(raw, &params); err != nil {
		return fmt.Errorf("find_marker: bad params: %w", err)
	}
	if params.MarkerID == 0 {
		return fmt.Errorf("find_marker: marker_id is required")
	}

	log.Printf("find_marker: searching for marker %d", params.MarkerID)

	dir, found, err := scanForMarker(ctx, deps, params.MarkerID)
	if err != nil {
		return err
	}
	if !found {
		_ = deps.SendRobotCmd(RobotCmd{Cmd: "servo", Angle: 90})
		return fmt.Errorf("find_marker: marker %d not found in field of view", params.MarkerID)
	}

	return rotateToCenter(ctx, deps, params.MarkerID, dir)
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
			continue
		}
		dir := turnDirectionForAngle(angle, marker.Dx)
		log.Printf("find_marker: marker %d found at servo=%d°, dx=%.0fmm, will turn %s",
			markerID, angle, marker.Dx, dir)
		return dir, true, nil
	}
	return "", false, nil
}

// turnDirectionForAngle determines which way to turn the robot body based on
// the servo angle at which the marker was spotted.
func turnDirectionForAngle(angle int, dx float64) string {
	switch angle {
	case 0:
		return "left"
	case 180:
		return "right"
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

	for attempt := 0; attempt <= lookRetries; attempt++ {
		frame, err := deps.WaitFrame(ctx)
		if err != nil {
			return vision.Marker{}, false, fmt.Errorf("find_marker: waiting for frame: %w", err)
		}
		if m, found := findMarkerInFrame(frame, markerID); found {
			return m, true, nil
		}
	}
	return vision.Marker{}, false, nil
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

// startTurn sends a turn command in the given direction.
func startTurn(deps ScriptDeps, dir string) error {
	if err := deps.SendRobotCmd(RobotCmd{Cmd: dir, Speed: turnSpeed, Timeout: turnTimeoutMs}); err != nil {
		return fmt.Errorf("find_marker: send turn %s: %w", dir, err)
	}
	return nil
}

// opposite returns the opposite horizontal direction.
func opposite(dir string) string {
	if dir == "left" {
		return "right"
	}
	return "left"
}

// rotateToCenter resets the servo to 90°, starts rotating the robot body,
// and sends stop as soon as the marker is centered in the frame.
// Reverses direction if dx starts growing — the robot overshot the center.
func rotateToCenter(ctx context.Context, deps ScriptDeps, markerID int, dir string) error {
	if err := deps.SendRobotCmd(RobotCmd{Cmd: "servo", Angle: 90}); err != nil {
		return fmt.Errorf("find_marker: reset servo: %w", err)
	}
	if _, err := deps.WaitRobotStatus(ctx, isIdle); err != nil {
		return fmt.Errorf("find_marker: waiting for idle after servo reset: %w", err)
	}

	if err := startTurn(deps, dir); err != nil {
		return err
	}

	prevAbsDx := math.MaxFloat64

	for {
		frame, err := deps.WaitFrame(ctx)
		if err != nil {
			_ = stopAndWait(ctx, deps)
			return fmt.Errorf("find_marker: center: %w", err)
		}

		m, found := findMarkerInFrame(frame, markerID)
		if !found {
			continue
		}

		absDx := math.Abs(m.Dx)

		if absDx < centerThresholdMm {
			if err := stopAndWait(ctx, deps); err != nil {
				return err
			}
			log.Printf("find_marker: marker %d centered (dx=%.0fmm, distance=%.0fmm)",
				markerID, m.Dx, m.Distance)
			return nil
		}

		if absDx > prevAbsDx+overshootThreshold {
			dir = opposite(dir)
			log.Printf("find_marker: overshot (dx=%.0fmm > prev=%.0fmm), reversing to %s",
				absDx, prevAbsDx, dir)
			if err := stopAndWait(ctx, deps); err != nil {
				return err
			}
			if err := startTurn(deps, dir); err != nil {
				return err
			}
			prevAbsDx = math.MaxFloat64
			continue
		}

		prevAbsDx = absDx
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
