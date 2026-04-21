package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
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
	findMarkerCenterThresholdMm = 50 // stop when |dx| drops below this (accounts for braking lag)
	findMarkerTurnSpeed         = 30
	findMarkerTurnTimeoutMs     = 2000
)

func (s *FindMarkerScript) Run(ctx context.Context, cmd ScriptCmd, deps ScriptDeps) error {
	var params findMarkerParams
	if err := json.Unmarshal(cmd.RawParams, &params); err != nil {
		return fmt.Errorf("find_marker: bad params: %w", err)
	}
	if params.MarkerID == 0 {
		return fmt.Errorf("find_marker: marker_id is required")
	}

	fmt.Printf("find_marker: searching for marker %d\n", params.MarkerID)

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
func scanForMarker(ctx context.Context, deps ScriptDeps, markerID int) (turnCmd string, found bool, err error) {
	for _, servoAngle := range []int{0, 90, 180} {
		marker, seen, err := lookAtAngle(ctx, deps, markerID, servoAngle)
		if err != nil {
			return "", false, err
		}
		if !seen {
			continue
		}

		turnCmd := getSideByAngle(servoAngle, marker.Dx)
		fmt.Printf("find_marker: marker %d found at servo=%d°, dx=%.0fmm, will turn %s\n",
			markerID, servoAngle, marker.Dx, turnCmd)
		return turnCmd, true, nil
	}
	return "", false, nil
}

// getSideByAngle determines which direction to turn the robot body
// based on the servo angle at which the marker was found.
func getSideByAngle(servoAngle int, dx float64) string {
	switch servoAngle {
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

// lookAtAngle points the servo to the given angle and reads one camera frame.
// Returns the marker and true if it is visible.
func lookAtAngle(ctx context.Context, deps ScriptDeps, markerID, angle int) (Marker, bool, error) {
	if err := deps.SendRobotCmd(map[string]any{"cmd": "servo", "angle": angle}); err != nil {
		return Marker{}, false, fmt.Errorf("find_marker: set servo to %d°: %w", angle, err)
	}
	if _, err := deps.WaitRobotStatus(ctx, isIdle); err != nil {
		return Marker{}, false, fmt.Errorf("find_marker: waiting for idle after servo: %w", err)
	}

	frame, err := deps.WaitFrameMessage(ctx)
	if err != nil {
		return Marker{}, false, fmt.Errorf("find_marker: waiting for frame: %w", err)
	}

	for _, m := range frame.Markers {
		if m.Id == markerID {
			return m, true, nil
		}
	}
	return Marker{}, false, nil
}

// rotateToCenter resets the servo to 90°, starts rotating the robot body,
// and sends stop as soon as the marker is centered in the frame.
func rotateToCenter(ctx context.Context, deps ScriptDeps, markerID int, turnCmd string) error {
	// Reset camera to face forward before rotating the body.
	if err := deps.SendRobotCmd(map[string]any{"cmd": "servo", "angle": 90}); err != nil {
		return fmt.Errorf("find_marker: reset servo: %w", err)
	}
	if _, err := deps.WaitRobotStatus(ctx, isIdle); err != nil {
		return fmt.Errorf("find_marker: waiting for idle after servo reset: %w", err)
	}

	if err := deps.SendRobotCmd(map[string]any{
		"cmd":     turnCmd,
		"speed":   findMarkerTurnSpeed,
		"timeout": findMarkerTurnTimeoutMs,
	}); err != nil {
		return fmt.Errorf("find_marker: send turn: %w", err)
	}

	// Watch frames and stop as soon as the marker is close to center.
	// We send stop slightly early to compensate for braking distance.
	for {
		frame, err := deps.WaitFrameMessage(ctx)
		if err != nil {
			_ = deps.SendRobotCmd(map[string]any{"cmd": "stop"})
			return fmt.Errorf("find_marker: center: %w", err)
		}

		for _, m := range frame.Markers {
			if m.Id != markerID {
				continue
			}
			if math.Abs(m.Dx) < findMarkerCenterThresholdMm {
				if err := deps.SendRobotCmd(map[string]any{"cmd": "stop"}); err != nil {
					return fmt.Errorf("find_marker: send stop: %w", err)
				}
				fmt.Printf("find_marker: marker %d centered (dx=%.0fmm, distance=%.0fmm)\n",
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
