package script

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"

	"github.com/mrjohn0011/liftrobot/cmd/server/dlog"
	"github.com/mrjohn0011/liftrobot/cmd/server/vision"
)

// DeliverScript raises the carriage to its upper limit (where the camera
// geometry below is calibrated), locates the marker identifying a shelf (via
// the find_marker algorithm), approaches and aligns to it the same way grab
// does, drives forward the same distance-gated approach grab uses to close
// the remaining gap once the marker is in the blind zone, then places the
// item already held on the carriage onto the shelf: it fires a forward pulse
// to push the item into place, lowers the carriage to the height computed
// from the shelf marker's pose to release it onto the shelf, backs off the
// same pulse it drove forward with, and fully lowers the carriage.
//
// Parameters: {"cmd":"script", "name":"deliver", "marker_id":3}
type DeliverScript struct{}

type deliverParams struct {
	MarkerID int `json:"marker_id"`
}

const (
	deliverPulseSpeed = grabFinalPulseSpeed // reuse grab's final-pulse shape for the push/backoff
	deliverPulseMs    = grabFinalPulseMs

	deliverCarriageToTopMm = 200 // overshoot past the upper limit before searching; the mechanism absorbs the excess

	// cameraEyeHeightMm and cameraToLoadMm are calibrated with the carriage
	// at its upper limit (deliverCarriageToTopMm), which is why Run drives
	// there before searching for the shelf marker.
	cameraEyeHeightMm = 340 // camera eye above the floor
	cameraToLoadMm    = 210 // camera eye down to the carried load

	forkClearanceMm = 15 // target fork height above the shelf surface, so the forks clear it on backoff
)

func (s *DeliverScript) Run(ctx context.Context, raw json.RawMessage, deps ScriptDeps) error {
	var params deliverParams
	if err := json.Unmarshal(raw, &params); err != nil {
		return fmt.Errorf("deliver: bad params: %w", err)
	}
	if params.MarkerID == 0 {
		return fmt.Errorf("deliver: marker_id is required")
	}
	dlog.Debugf("script.deliver", "starting deliver for marker_id=%d", params.MarkerID)

	log.Printf("deliver: raising carriage to upper limit before searching")
	if err := moveCarriage(ctx, deps, "carriage_up", deliverCarriageToTopMm); err != nil {
		return err
	}

	if err := findMarker(ctx, deps, params.MarkerID); err != nil {
		return fmt.Errorf("deliver: %w", err)
	}

	log.Printf("deliver: approaching shelf marker %d", params.MarkerID)
	marker, err := alignToMarker(ctx, deps, params.MarkerID)
	if err != nil {
		return err
	}

	log.Printf("deliver: marker %d aligned, closing remaining gap", params.MarkerID)
	if err := finalGrabPulse(ctx, deps); err != nil {
		return err
	}

	descendMm := shelfDescendMm(marker)
	log.Printf("deliver: aligned to shelf marker %d (dy=%.0fmm), descending %dmm to place item",
		params.MarkerID, marker.Dy, descendMm)
	return placeOnShelf(ctx, deps, descendMm)
}

// shelfDescendMm computes how far to lower the carriage from its upper
// limit so the forks sit forkClearanceMm above the shelf surface identified
// by marker, given the fixed camera/load geometry (see cameraEyeHeightMm,
// cameraToLoadMm). Returns 0 (with a logged warning) if the shelf is at or
// above the load's current height, since that would call for a negative,
// meaningless descent.
func shelfDescendMm(marker vision.Marker) int {
	shelfSurfaceMm := cameraEyeHeightMm - marker.Dy
	targetForkHeightMm := shelfSurfaceMm + forkClearanceMm
	loadHeightMm := float64(cameraEyeHeightMm - cameraToLoadMm)

	descendMm := loadHeightMm - targetForkHeightMm
	if descendMm <= 0 {
		log.Printf("deliver: computed non-positive descent (%.0fmm) for shelf at %.0fmm, load at %.0fmm; skipping descent",
			descendMm, shelfSurfaceMm, loadHeightMm)
		return 0
	}
	dlog.Debugf("script.deliver", "shelfDescendMm: shelfSurfaceMm=%.0f targetForkHeightMm=%.0f loadHeightMm=%.0f -> descendMm=%d",
		shelfSurfaceMm, targetForkHeightMm, loadHeightMm, int(math.Round(descendMm)))
	return int(math.Round(descendMm))
}

// placeOnShelf runs the final delivery sequence once the robot is aligned in
// front of the shelf marker and the carriage is at its upper limit: push the
// item into place, lower the carriage descendMm to release it onto the
// shelf, back off the same pulse driven forward with, then fully lower the
// carriage.
func placeOnShelf(ctx context.Context, deps ScriptDeps, descendMm int) error {
	dlog.Debugf("script.deliver", "placeOnShelf: pushing item forward")
	if err := pulseStraight(ctx, deps, "forward", deliverPulseSpeed, deliverPulseMs); err != nil {
		return err
	}

	if descendMm > 0 {
		dlog.Debugf("script.deliver", "placeOnShelf: lowering carriage %dmm to release item", descendMm)
		if err := moveCarriage(ctx, deps, "carriage_down", descendMm); err != nil {
			return err
		}
	}

	dlog.Debugf("script.deliver", "placeOnShelf: backing off")
	if err := pulseStraight(ctx, deps, "backward", deliverPulseSpeed, deliverPulseMs); err != nil {
		return err
	}

	dlog.Debugf("script.deliver", "placeOnShelf: fully lowering carriage to %dmm", grabCarriageDownMm)
	return moveCarriage(ctx, deps, "carriage_down", grabCarriageDownMm)
}
