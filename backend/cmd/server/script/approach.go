package script

import (
	"context"
	"fmt"
	"log"
	"math"
	"time"

	"github.com/mrjohn0011/liftrobot/cmd/server/dlog"
	"github.com/mrjohn0011/liftrobot/cmd/server/vision"
)

// Constants governing the shared approach/alignment behavior used by both
// grab and deliver: drive straight towards a marker, correcting heading with
// short pulses, until centered, perpendicular, and inside the capture
// window.
const (
	approachHeadingErrorThreshold = 15  // combined heading error below this is considered centered, no correction needed
	approachCorrectSpeed          = 25  // speed for short left/right heading corrections
	approachCorrectTimeoutBaseMs  = 100 // minimum duration of a heading-correction pulse
	approachCorrectTimeoutMaxMs   = 300 // duration cap for large heading errors
	approachForwardSpeed          = 20  // slow forward speed while approaching the marker
	approachForwardTimeoutMs      = 400 // duration of a single forward pulse between frame checks

	// The camera loses the marker below ~24cm, so the final approach is
	// handled as a distance window rather than a single stop threshold: once
	// inside it, callers either take their final maneuver (if aligned) or
	// back off to regain room to correct heading (if not).
	approachWindowMinMm = 240 // below this the marker is expected to leave the frame
	approachWindowMaxMm = 300 // above this, use the regular far-approach loop

	approachAngleAlignThresholdDeg = 5 // marker yaw below this is considered perpendicular; tune experimentally

	approachBackoffSpeed     = 20  // speed while backing off to regain heading-correction room
	approachBackoffTimeoutMs = 300 // duration of a single backoff pulse

	// headingAngleWeightMm converts marker yaw (degrees) into the same "mm of
	// error" units as dx, so both can be combined into one heading-error value.
	// A marker rotated so its far edge trails away from the robot's line of
	// travel needs the robot to steer towards the side the marker is turning
	// away from in order to keep approaching it perpendicular to its face.
	headingAngleWeightMm = 2.0
)

// alignToMarker repeatedly nudges the robot forward, correcting heading from
// the latest camera frame, until it is centered, perpendicular to markerID,
// and inside the capture window (approachWindowMinMm..approachWindowMaxMm).
// It returns the aligning frame's marker as soon as that alignment is
// reached; callers are responsible for whatever final maneuver (grab pulse,
// delivery pulse) follows.
//
// A single frame without the marker is treated as detector noise, not a
// failure — the field environment is unreliable (glare, motion blur), so we
// only give up after maxConsecutiveMisses in a row.
func alignToMarker(ctx context.Context, deps ScriptDeps, markerID int) (vision.Marker, error) {
	consecutiveMisses := 0

	for {
		frame, err := deps.WaitFrame(ctx)
		if err != nil {
			_ = stopAndWait(ctx, deps)
			return vision.Marker{}, fmt.Errorf("script: waiting for frame: %w", err)
		}

		m, found := findMarkerInFrame(frame, markerID)
		if !found {
			consecutiveMisses++
			log.Printf("script: marker %d not seen (%d/%d misses)", markerID, consecutiveMisses, maxConsecutiveMisses)
			if consecutiveMisses >= maxConsecutiveMisses {
				_ = stopAndWait(ctx, deps)
				return vision.Marker{}, fmt.Errorf("script: lost marker %d after %d consecutive misses", markerID, consecutiveMisses)
			}
			time.Sleep(frameSettleDelay)
			continue
		}
		consecutiveMisses = 0

		dlog.Debugf("script.alignToMarker", "marker %d frame: dx=%.0fmm dy=%.0fmm distance=%.0fmm angle=%.1f°",
			markerID, m.Dx, m.Dy, m.Distance, m.Angle)

		if m.Distance <= approachWindowMaxMm {
			if isAligned(m) {
				log.Printf("script: marker %d aligned in capture window (distance=%.0fmm, dx=%.0fmm, angle=%.1f°)",
					markerID, m.Distance, m.Dx, m.Angle)
				return m, nil
			}

			log.Printf("script: marker %d in capture window but not aligned (dx=%.0fmm, angle=%.1f°), backing off",
				markerID, m.Dx, m.Angle)
			if err := backoffFromWindow(ctx, deps); err != nil {
				return vision.Marker{}, err
			}
			continue
		}

		headingError := m.Dx + m.Angle*headingAngleWeightMm
		if math.Abs(headingError) > approachHeadingErrorThreshold {
			dlog.Debugf("script.alignToMarker", "marker %d headingError=%.1f exceeds threshold %.0f, correcting heading",
				markerID, headingError, float64(approachHeadingErrorThreshold))
			if err := correctHeading(ctx, deps, headingError); err != nil {
				return vision.Marker{}, err
			}
			continue
		}

		dlog.Debugf("script.alignToMarker", "marker %d headingError=%.1f within threshold, pulsing forward", markerID, headingError)
		if err := pulseStraight(ctx, deps, "forward", approachForwardSpeed, approachForwardTimeoutMs); err != nil {
			return vision.Marker{}, err
		}
	}
}

// isAligned reports whether the marker is centered and the robot is
// approaching close enough to perpendicular to take a final maneuver.
func isAligned(m vision.Marker) bool {
	return math.Abs(m.Dx) <= centerThresholdMm && math.Abs(m.Angle) <= approachAngleAlignThresholdDeg
}

// pulseStraight sends a single forward/backward pulse of durationMs at speed
// and waits for the robot to report idle.
func pulseStraight(ctx context.Context, deps ScriptDeps, cmd string, speed, timeoutMs int) error {
	dlog.Debugf("script.pulseStraight", "sending cmd=%s speed=%d timeoutMs=%d", cmd, speed, timeoutMs)
	if err := deps.SendRobotCmd(RobotCmd{Cmd: cmd, Speed: speed, Timeout: timeoutMs}); err != nil {
		return fmt.Errorf("script: send %s: %w", cmd, err)
	}
	if _, err := deps.WaitRobotStatus(ctx, isIdle); err != nil {
		return fmt.Errorf("script: waiting for idle after %s: %w", cmd, err)
	}
	dlog.Debugf("script.pulseStraight", "cmd=%s reported idle", cmd)
	return nil
}

// approachUntilClose drives forward gated by the onboard ultrasonic sensor:
// the firmware stops the move as soon as its distance reading drops below
// minDistanceMm. timeoutMs is a mandatory fallback bound — the sensor reads 0
// (no valid echo) once the robot gets close enough that the ping and its echo
// overlap, and the firmware treats 0 as "no reading" rather than "very close",
// so the distance gate alone cannot be trusted to ever fire.
func approachUntilClose(ctx context.Context, deps ScriptDeps, speed, minDistanceMm, timeoutMs int) error {
	cmd := RobotCmd{Cmd: "forward", Speed: speed, Timeout: timeoutMs, MinDistance: minDistanceMm}
	dlog.Debugf("script.approachUntilClose", "sending forward speed=%d minDistanceMm=%d timeoutMs=%d", speed, minDistanceMm, timeoutMs)
	if err := deps.SendRobotCmd(cmd); err != nil {
		return fmt.Errorf("script: send forward (minDistance=%d): %w", minDistanceMm, err)
	}
	if _, err := deps.WaitRobotStatus(ctx, isIdle); err != nil {
		return fmt.Errorf("script: waiting for idle after forward (minDistance=%d): %w", minDistanceMm, err)
	}
	dlog.Debugf("script.approachUntilClose", "forward (minDistanceMm=%d) reported idle", minDistanceMm)
	return nil
}

// backoffFromWindow backs the robot up a short pulse to regain room for
// heading correction without losing the marker below approachWindowMinMm.
func backoffFromWindow(ctx context.Context, deps ScriptDeps) error {
	if err := pulseStraight(ctx, deps, "backward", approachBackoffSpeed, approachBackoffTimeoutMs); err != nil {
		return err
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

	timeoutMs := min(approachCorrectTimeoutBaseMs+int(math.Abs(headingError)), approachCorrectTimeoutMaxMs)

	dlog.Debugf("script.correctHeading", "headingError=%.1f -> dir=%s speed=%d timeoutMs=%d",
		headingError, dir, approachCorrectSpeed, timeoutMs)
	if err := deps.SendRobotCmd(RobotCmd{Cmd: dir, Speed: approachCorrectSpeed, Timeout: timeoutMs}); err != nil {
		return fmt.Errorf("script: send correction turn %s: %w", dir, err)
	}
	if _, err := deps.WaitRobotStatus(ctx, isIdle); err != nil {
		return fmt.Errorf("script: waiting for idle after correction: %w", err)
	}
	return nil
}
