package script

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"time"

	"github.com/mrjohn0011/liftrobot/cmd/server/vision"
)

// GrabScript drives the robot straight towards an already-visible marker,
// correcting heading with short left/right pulses, until it is centered,
// perpendicular to the marker, and inside the capture window (24-30cm). It
// then fires a final forward pulse to drive the forks into the marker and
// lifts the carriage to grab it.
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

	// The camera loses the marker below ~24cm, so the final approach is
	// handled as a distance window rather than a single stop threshold: once
	// inside it, we either take the final grab pulse (if aligned) or back off
	// to regain room to correct heading (if not).
	grabWindowMinMm = 240 // below this the marker is expected to leave the frame
	grabWindowMaxMm = 300 // above this, use the regular far-approach loop

	grabAngleAlignThresholdDeg = 5 // marker yaw below this is considered perpendicular; tune experimentally

	grabFinalPulseSpeed = 40  // speed of the final grab pulse
	grabFinalPulseMs    = 400 // duration of the final grab pulse; tune experimentally so the forks catch the marker

	grabBackoffSpeed     = 20  // speed while backing off to regain heading-correction room
	grabBackoffTimeoutMs = 300 // duration of a single backoff pulse

	grabCarriageDownMm = 200 // fully lower the carriage before approaching (rides down to the endstop)
	grabCarriageUpMm   = 40  // lift the carriage 4cm to grab the marker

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
// the latest camera frame. Below grabWindowMaxMm it switches to the capture
// window: if aligned (centered and perpendicular), it fires the final grab
// pulse; otherwise it backs off to regain room for heading correction, since
// the camera loses the marker entirely below grabWindowMinMm.
//
// A single frame without the marker is treated as detector noise, not a
// failure — the field environment is unreliable (glare, motion blur), so we
// only give up after maxConsecutiveMisses in a row.
func approachMarker(ctx context.Context, deps ScriptDeps, markerID int) error {
	consecutiveMisses := 0

	for {
		frame, err := deps.WaitFrame(ctx)
		if err != nil {
			_ = stopAndWait(ctx, deps)
			return fmt.Errorf("grab: waiting for frame: %w", err)
		}

		m, found := findMarkerInFrame(frame, markerID)
		if !found {
			consecutiveMisses++
			log.Printf("grab: marker %d not seen (%d/%d misses)", markerID, consecutiveMisses, maxConsecutiveMisses)
			if consecutiveMisses >= maxConsecutiveMisses {
				_ = stopAndWait(ctx, deps)
				return fmt.Errorf("grab: lost marker %d after %d consecutive misses", markerID, consecutiveMisses)
			}
			time.Sleep(frameSettleDelay)
			continue
		}
		consecutiveMisses = 0

		if m.Distance <= grabWindowMaxMm {
			if isAligned(m) {
				log.Printf("grab: marker %d aligned in capture window (distance=%.0fmm, dx=%.0fmm, angle=%.1f°), firing final pulse",
					markerID, m.Distance, m.Dx, m.Angle)
				return finalGrabPulse(ctx, deps)
			}

			log.Printf("grab: marker %d in capture window but not aligned (dx=%.0fmm, angle=%.1f°), backing off",
				markerID, m.Dx, m.Angle)
			if err := backoffFromWindow(ctx, deps); err != nil {
				return err
			}
			continue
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

// isAligned reports whether the marker is centered and the robot is
// approaching close enough to perpendicular to take the final grab pulse.
func isAligned(m vision.Marker) bool {
	return math.Abs(m.Dx) <= centerThresholdMm && math.Abs(m.Angle) <= grabAngleAlignThresholdDeg
}

// finalGrabPulse fires the single forward pulse meant to drive the forks into
// the marker once the robot is centered, perpendicular, and inside the
// capture window. The marker is expected to leave the frame during this
// pulse, so no frame check follows it.
func finalGrabPulse(ctx context.Context, deps ScriptDeps) error {
	if err := deps.SendRobotCmd(RobotCmd{Cmd: "forward", Speed: grabFinalPulseSpeed, Timeout: grabFinalPulseMs}); err != nil {
		return fmt.Errorf("grab: send final pulse: %w", err)
	}
	if _, err := deps.WaitRobotStatus(ctx, isIdle); err != nil {
		return fmt.Errorf("grab: waiting for idle after final pulse: %w", err)
	}
	return nil
}

// backoffFromWindow backs the robot up a short pulse to regain room for
// heading correction without losing the marker below grabWindowMinMm.
func backoffFromWindow(ctx context.Context, deps ScriptDeps) error {
	if err := deps.SendRobotCmd(RobotCmd{Cmd: "backward", Speed: grabBackoffSpeed, Timeout: grabBackoffTimeoutMs}); err != nil {
		return fmt.Errorf("grab: send backoff: %w", err)
	}
	if _, err := deps.WaitRobotStatus(ctx, isIdle); err != nil {
		return fmt.Errorf("grab: waiting for idle after backoff: %w", err)
	}
	time.Sleep(frameSettleDelay)
	return nil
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

// liftCarriage raises the carriage 4cm to grab the marker and waits for it to finish.
func liftCarriage(ctx context.Context, deps ScriptDeps) error {
	if err := deps.SendRobotCmd(RobotCmd{Cmd: "carriage_up", Mm: grabCarriageUpMm}); err != nil {
		return fmt.Errorf("grab: send carriage_up: %w", err)
	}
	if _, err := deps.WaitRobotStatus(ctx, isIdle); err != nil {
		return fmt.Errorf("grab: waiting for idle after carriage_up: %w", err)
	}
	return nil
}
