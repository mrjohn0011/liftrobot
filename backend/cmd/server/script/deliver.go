package script

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
)

// DeliverScript locates the marker identifying a shelf (via the find_marker
// algorithm), approaches and aligns to it the same way grab does, then
// places the item already held on the carriage onto the shelf: it raises
// the carriage to clear the shelf while carrying the item over it, fires a
// final forward pulse to push the item into place, lowers the carriage to
// release it onto the shelf, backs off the same pulse it drove forward with,
// and fully lowers the carriage.
//
// Parameters: {"cmd":"script", "name":"deliver", "marker_id":3}
type DeliverScript struct{}

type deliverParams struct {
	MarkerID int `json:"marker_id"`
}

const (
	deliverGapMm        = 15 // clearance above the shelf while carrying the item over it; tune experimentally
	deliverReleaseGapMm = 5  // clearance above the shelf when setting the item down (shelf legs are taller than this)

	deliverPulseSpeed = grabFinalPulseSpeed // reuse grab's final-pulse shape for the push/backoff
	deliverPulseMs    = grabFinalPulseMs
)

// shelfHeightMm maps a shelf marker's ID to the carriage height (mm, from
// fully lowered) at which the shelf surface sits. Filled in as shelves are
// measured.
var shelfHeightMm = map[int]int{
	8: 60, // test shelf
	9: 60, // test shelf
}

func (s *DeliverScript) Run(ctx context.Context, raw json.RawMessage, deps ScriptDeps) error {
	var params deliverParams
	if err := json.Unmarshal(raw, &params); err != nil {
		return fmt.Errorf("deliver: bad params: %w", err)
	}
	if params.MarkerID == 0 {
		return fmt.Errorf("deliver: marker_id is required")
	}

	shelfHeight, ok := shelfHeightMm[params.MarkerID]
	if !ok {
		return fmt.Errorf("deliver: no shelf height known for marker %d", params.MarkerID)
	}

	if err := findMarker(ctx, deps, params.MarkerID); err != nil {
		return fmt.Errorf("deliver: %w", err)
	}

	log.Printf("deliver: approaching shelf marker %d", params.MarkerID)
	if err := alignToMarker(ctx, deps, params.MarkerID); err != nil {
		return err
	}

	log.Printf("deliver: aligned to shelf marker %d, placing item", params.MarkerID)
	return placeOnShelf(ctx, deps, shelfHeight)
}

// placeOnShelf runs the final delivery sequence once the robot is aligned in
// front of the shelf marker: raise the carriage to clear the shelf while
// carrying the item over it, push it into place, lower the carriage to
// release the item onto the shelf, back off the same pulse driven forward
// with, then fully lower the carriage.
func placeOnShelf(ctx context.Context, deps ScriptDeps, shelfHeightMm int) error {
	carryHeightMm := shelfHeightMm + deliverGapMm
	if err := moveCarriage(ctx, deps, "carriage_up", carryHeightMm); err != nil {
		return err
	}

	if err := pulseStraight(ctx, deps, "forward", deliverPulseSpeed, deliverPulseMs); err != nil {
		return err
	}

	releaseHeightMm := shelfHeightMm + deliverReleaseGapMm
	if err := moveCarriage(ctx, deps, "carriage_down", carryHeightMm-releaseHeightMm); err != nil {
		return err
	}

	if err := pulseStraight(ctx, deps, "backward", deliverPulseSpeed, deliverPulseMs); err != nil {
		return err
	}

	return moveCarriage(ctx, deps, "carriage_down", grabCarriageDownMm)
}
