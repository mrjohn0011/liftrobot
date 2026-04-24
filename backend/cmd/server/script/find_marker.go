package script

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"

	"github.com/esp32ota/backend/cmd/server/vision"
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
	centerThresholdMm = 10 // stop when |dx| drops below this (accounts for braking lag)
	turnSpeed         = 30
	turnTimeoutMs     = 2000
)

func (s *FindMarkerScript) Run(ctx context.Context, cmd Cmd, deps Deps) error {
	var params findMarkerParams
	if err := json.Unmarshal(cmd.RawParams, &params); err != nil {
		return fmt.Errorf("find_marker: bad params: %w", err)
	}
	if params.MarkerID == 0 {
		return fmt.Errorf("find_marker: marker_id is required")
	}

	log.Printf("find_marker: searching for marker %d", params.MarkerID)

	turnCmd, found, err := scanForMarker(ctx, deps, params.MarkerID)
	if err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("find_marker: marker %d not found in field of view", params.MarkerID)
	}

	return rotateToCenter(ctx, deps, params.MarkerID, turnCmd)
}

// scanForMarker sweeps the servo across 0°, 90°, 180° looking for the marker.
// Returns the turn direction to center the robot body, and true if found.
func scanForMarker(ctx context.Context, deps Deps, markerID int) (turnCmd string, found bool, err error) {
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
// Returns the target marker and true if it is visible.
func lookAtAngle(ctx context.Context, deps Deps, markerID, angle int) (vision.Marker, bool, error) {
	if err := deps.SendRobotCmd(map[string]any{"cmd": "servo", "angle": angle}); err != nil {
		return vision.Marker{}, false, fmt.Errorf("find_marker: set servo to %d°: %w", angle, err)
	}
	if _, err := deps.WaitRobotStatus(ctx, isIdle); err != nil {
		return vision.Marker{}, false, fmt.Errorf("find_marker: waiting for idle after servo: %w", err)
	}

	frame, err := deps.WaitFrame(ctx)
	if err != nil {
		return vision.Marker{}, false, fmt.Errorf("find_marker: waiting for frame: %w", err)
	}

	for _, m := range frame.Markers {
		if m.Id == markerID {
			return m, true, nil
		}
	}
	return vision.Marker{}, false, nil
}

// rotateToCenter resets the servo to 90°, starts rotating the robot body,
// and sends stop as soon as the marker is centered in the frame.
func rotateToCenter(ctx context.Context, deps Deps, markerID int, turnCmd string) error {
	if err := deps.SendRobotCmd(map[string]any{"cmd": "servo", "angle": 90}); err != nil {
		return fmt.Errorf("find_marker: reset servo: %w", err)
	}
	if _, err := deps.WaitRobotStatus(ctx, isIdle); err != nil {
		return fmt.Errorf("find_marker: waiting for idle after servo reset: %w", err)
	}

	if err := deps.SendRobotCmd(map[string]any{
		"cmd":     turnCmd,
		"speed":   turnSpeed,
		"timeout": turnTimeoutMs,
	}); err != nil {
		return fmt.Errorf("find_marker: send turn: %w", err)
	}

	for {
		frame, err := deps.WaitFrame(ctx)
		if err != nil {
			_ = deps.SendRobotCmd(map[string]any{"cmd": "stop"})
			return fmt.Errorf("find_marker: center: %w", err)
		}

		for _, m := range frame.Markers {
			if m.Id != markerID {
				continue
			}
			if math.Abs(m.Dx) < centerThresholdMm {
				if err := deps.SendRobotCmd(map[string]any{"cmd": "stop"}); err != nil {
					return fmt.Errorf("find_marker: send stop: %w", err)
				}
				log.Printf("find_marker: marker %d centered (dx=%.0fmm, distance=%.0fmm)",
					markerID, m.Dx, m.Distance)
				return nil
			}
		}
	}
}

func isIdle(msg []byte) bool {
	var state struct {
		Action string `json:"action"`
	}
	return json.Unmarshal(msg, &state) == nil && state.Action == "idle"
}
