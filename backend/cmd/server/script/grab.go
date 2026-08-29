package script

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
)

// GrabScript drives the robot straight towards an already-visible marker,
// correcting heading with short left/right pulses, until the marker is as
// close as possible. It then stops and lifts the carriage to grab it.
//
// Parameters: {"cmd":"script", "name":"grab", "marker_id":3}
type GrabScript struct{}

type grabParams struct {
	MarkerID int `json:"marker_id"`
}

const (
	grabHeadingErrorThreshold = 15  // combined heading error below this is considered centered, no correction needed
	grabCorrectSpeed          = 25  // speed for short left/right heading corrections
	grabCorrectTimeoutBaseMs  = 100 // minimum duration of a heading-correction pulse
	grabCorrectTimeoutMaxMs   = 300 // duration cap for large heading errors
	grabForwardSpeed          = 20  // slow forward speed while approaching the marker
	grabForwardTimeoutMs      = 400 // duration of a single forward pulse between frame checks
	grabTargetDistanceMm      = 120 // stop approaching once marker distance drops to this

	grabCarriageDownMm = 200 // fully lower the carriage before approaching (rides down to the endstop)
	grabCarriageUpMm   = 30  // lift the carriage 3cm to grab the marker

	// headingAngleWeightMm converts marker yaw (degrees) into the same "mm of
	// error" units as dx, so both can be combined into one heading-error value.
	// A marker rotated so its far edge trails away from the robot's line of
	// travel needs the robot to steer towards the side the marker is turning
	// away from in order to keep approaching it perpendicular to its face.
	headingAngleWeightMm = 2.0
)

func (s *GrabScript) Run(ctx context.Context, raw json.RawMessage, deps ScriptDeps) error {
	var params grabParams
	if err := json.Unmarshal(raw, &params); err != nil {
		return fmt.Errorf("grab: bad params: %w", err)
	}
	if params.MarkerID == 0 {
		return fmt.Errorf("grab: marker_id is required")
	}

	log.Printf("grab: lowering carriage before approach")
	if err := lowerCarriage(ctx, deps); err != nil {
		return err
	}

	log.Printf("grab: approaching marker %d", params.MarkerID)
	if err := approachMarker(ctx, deps, params.MarkerID); err != nil {
		return err
	}

	log.Printf("grab: marker %d reached, lifting carriage", params.MarkerID)
	return liftCarriage(ctx, deps)
}

// approachMarker repeatedly nudges the robot forward, correcting heading from
// the latest camera frame, until the marker distance reaches the target or
// the marker is lost from view.
func approachMarker(ctx context.Context, deps ScriptDeps, markerID int) error {
	for {
		frame, err := deps.WaitFrame(ctx)
		if err != nil {
			_ = stopAndWait(ctx, deps)
			return fmt.Errorf("grab: waiting for frame: %w", err)
		}

		m, found := findMarkerInFrame(frame, markerID)
		if !found {
			_ = stopAndWait(ctx, deps)
			return fmt.Errorf("grab: marker %d lost from view", markerID)
		}

		if m.Distance <= grabTargetDistanceMm {
			log.Printf("grab: marker %d close enough (distance=%.0fmm, dx=%.0fmm)",
				markerID, m.Distance, m.Dx)
			return stopAndWait(ctx, deps)
		}

		headingError := m.Dx + m.Angle*headingAngleWeightMm
		if math.Abs(headingError) > grabHeadingErrorThreshold {
			if err := correctHeading(ctx, deps, headingError); err != nil {
				return err
			}
			continue
		}

		if err := deps.SendRobotCmd(RobotCmd{Cmd: "forward", Speed: grabForwardSpeed, Timeout: grabForwardTimeoutMs}); err != nil {
			return fmt.Errorf("grab: send forward: %w", err)
		}
		if _, err := deps.WaitRobotStatus(ctx, isIdle); err != nil {
			return fmt.Errorf("grab: waiting for idle after forward: %w", err)
		}
	}
}

// correctHeading turns briefly towards the marker to recenter it, then waits
// for the robot to settle back to idle. The pulse duration scales with the
// magnitude of the combined heading error (dx + weighted yaw) so large
// misalignments are corrected faster than small ones.
func correctHeading(ctx context.Context, deps ScriptDeps, headingError float64) error {
	dir := "right"
	if headingError < 0 {
		dir = "left"
	}

	timeoutMs := min(grabCorrectTimeoutBaseMs+int(math.Abs(headingError)), grabCorrectTimeoutMaxMs)

	if err := deps.SendRobotCmd(RobotCmd{Cmd: dir, Speed: grabCorrectSpeed, Timeout: timeoutMs}); err != nil {
		return fmt.Errorf("grab: send correction turn %s: %w", dir, err)
	}
	if _, err := deps.WaitRobotStatus(ctx, isIdle); err != nil {
		return fmt.Errorf("grab: waiting for idle after correction: %w", err)
	}
	return nil
}

// lowerCarriage fully lowers the carriage (rides down to the endstop) before
// the robot starts approaching the marker.
func lowerCarriage(ctx context.Context, deps ScriptDeps) error {
	if err := deps.SendRobotCmd(RobotCmd{Cmd: "carriage_down", Mm: grabCarriageDownMm}); err != nil {
		return fmt.Errorf("grab: send carriage_down: %w", err)
	}
	if _, err := deps.WaitRobotStatus(ctx, isIdle); err != nil {
		return fmt.Errorf("grab: waiting for idle after carriage_down: %w", err)
	}
	return nil
}

// liftCarriage raises the carriage 3cm to grab the marker and waits for it to finish.
func liftCarriage(ctx context.Context, deps ScriptDeps) error {
	if err := deps.SendRobotCmd(RobotCmd{Cmd: "carriage_up", Mm: grabCarriageUpMm}); err != nil {
		return fmt.Errorf("grab: send carriage_up: %w", err)
	}
	if _, err := deps.WaitRobotStatus(ctx, isIdle); err != nil {
		return fmt.Errorf("grab: waiting for idle after carriage_up: %w", err)
	}
	return nil
}
