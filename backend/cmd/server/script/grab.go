package script

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/mrjohn0011/liftrobot/cmd/server/dlog"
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
	grabFinalPulseSpeed = 40   // speed of the final grab approach
	grabFinalPulseMs    = 1000 // timeout fallback if the distance gate never fires (sensor loses the echo, or overshoots)

	grabFinalDistanceMm = 40 // stop the final approach once the sensor reads closer than this; tune experimentally

	grabFinalPulse2Ms = 100 // short closing pulse after the distance gate fires, to drive the forks the rest of the way in

	grabCarriageDownMm = 200 // fully lower the carriage before approaching (rides down to the endstop)
	grabCarriageUpMm   = 40  // lift the carriage 4cm to grab the marker
)

func (s *GrabScript) Run(ctx context.Context, raw json.RawMessage, deps ScriptDeps) error {
	var params grabParams
	if err := json.Unmarshal(raw, &params); err != nil {
		return fmt.Errorf("grab: bad params: %w", err)
	}
	if params.MarkerID == 0 {
		return fmt.Errorf("grab: marker_id is required")
	}
	dlog.Debugf("script.grab", "starting grab for marker_id=%d", params.MarkerID)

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

// approachMarker aligns to markerID (see alignToMarker) and then fires the
// final grab pulse to drive the forks into it.
func approachMarker(ctx context.Context, deps ScriptDeps, markerID int) error {
	if _, err := alignToMarker(ctx, deps, markerID); err != nil {
		return err
	}
	log.Printf("grab: marker %d aligned, firing final pulse", markerID)
	return finalGrabPulse(ctx, deps)
}

// finalGrabPulse drives forward until the onboard distance sensor reads
// closer than grabFinalDistanceMm, meant to drive the forks into the marker
// once the robot is centered, perpendicular, and inside the capture window.
// The marker is expected to leave the frame during this move, so no frame
// check follows it. grabFinalPulseMs bounds it in case the distance gate
// never fires. A short closing pulse follows to finish driving the forks in.
func finalGrabPulse(ctx context.Context, deps ScriptDeps) error {
	dlog.Debugf("script.grab", "finalGrabPulse: approaching until close (distance<=%dmm, timeout=%dms)", grabFinalDistanceMm, grabFinalPulseMs)
	if err := approachUntilClose(ctx, deps, grabFinalPulseSpeed, grabFinalDistanceMm, grabFinalPulseMs); err != nil {
		return err
	}
	dlog.Debugf("script.grab", "finalGrabPulse: closing pulse (timeout=%dms)", grabFinalPulse2Ms)
	return pulseStraight(ctx, deps, "forward", grabFinalPulseSpeed, grabFinalPulse2Ms)
}

// lowerCarriage fully lowers the carriage (rides down to the endstop) before
// the robot starts approaching the marker.
func lowerCarriage(ctx context.Context, deps ScriptDeps) error {
	return moveCarriage(ctx, deps, "carriage_down", grabCarriageDownMm)
}

// liftCarriage raises the carriage 4cm to grab the marker and waits for it to finish.
func liftCarriage(ctx context.Context, deps ScriptDeps) error {
	return moveCarriage(ctx, deps, "carriage_up", grabCarriageUpMm)
}
