package script

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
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
	grabFinalPulseSpeed = 40  // speed of the final grab pulse
	grabFinalPulseMs    = 400 // duration of the final grab pulse; tune experimentally so the forks catch the marker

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

// finalGrabPulse fires the single forward pulse meant to drive the forks into
// the marker once the robot is centered, perpendicular, and inside the
// capture window. The marker is expected to leave the frame during this
// pulse, so no frame check follows it.
func finalGrabPulse(ctx context.Context, deps ScriptDeps) error {
	return pulseStraight(ctx, deps, "forward", grabFinalPulseSpeed, grabFinalPulseMs)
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
