package script

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

const testShelfMarkerID = 7
const testShelfHeightMm = 100

func withTestShelf(t *testing.T, height int) {
	t.Helper()
	prev, had := shelfHeightMm[testShelfMarkerID]
	shelfHeightMm[testShelfMarkerID] = height
	t.Cleanup(func() {
		if had {
			shelfHeightMm[testShelfMarkerID] = prev
		} else {
			delete(shelfHeightMm, testShelfMarkerID)
		}
	})
}

func runDeliver(ctx context.Context, deps ScriptDeps, markerID int) error {
	params, _ := json.Marshal(deliverParams{MarkerID: markerID})
	return (&DeliverScript{}).Run(ctx, params, deps)
}

// --- placeOnShelf: the delivery-specific final sequence ---

func TestPlaceOnShelf_SendsExpectedCommandSequence(t *testing.T) {
	d := newFakeDeps()
	for i := 0; i < 5; i++ {
		d.robotMsgs <- idle()
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := placeOnShelf(ctx, d, testShelfHeightMm); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	d.mu.Lock()
	cmds := d.sentCmds
	d.mu.Unlock()

	if len(cmds) != 5 {
		t.Fatalf("expected 5 commands, got %+v", cmds)
	}

	carryHeight := testShelfHeightMm + deliverGapMm
	releaseHeight := testShelfHeightMm + deliverReleaseGapMm

	if cmds[0].Cmd != "carriage_up" || cmds[0].Mm != carryHeight {
		t.Errorf("expected carriage_up/%d, got %+v", carryHeight, cmds[0])
	}
	if cmds[1].Cmd != "forward" || cmds[1].Speed != deliverPulseSpeed || cmds[1].Timeout != deliverPulseMs {
		t.Errorf("expected forward/%d/%dms, got %+v", deliverPulseSpeed, deliverPulseMs, cmds[1])
	}
	if cmds[2].Cmd != "carriage_down" || cmds[2].Mm != carryHeight-releaseHeight {
		t.Errorf("expected carriage_down/%d, got %+v", carryHeight-releaseHeight, cmds[2])
	}
	if cmds[3].Cmd != "backward" || cmds[3].Speed != deliverPulseSpeed || cmds[3].Timeout != deliverPulseMs {
		t.Errorf("expected backward/%d/%dms, got %+v", deliverPulseSpeed, deliverPulseMs, cmds[3])
	}
	if cmds[4].Cmd != "carriage_down" || cmds[4].Mm != grabCarriageDownMm {
		t.Errorf("expected final carriage_down/%d, got %+v", grabCarriageDownMm, cmds[4])
	}
}

// --- DeliverScript.Run: param validation and marker lookup ---

func TestDeliver_MissingMarkerID_ReturnsError(t *testing.T) {
	d := newFakeDeps()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := runDeliver(ctx, d, 0); err == nil {
		t.Fatal("expected error for missing marker_id, got nil")
	}
}

func TestDeliver_UnknownShelfMarker_ReturnsErrorWithoutSendingCommands(t *testing.T) {
	d := newFakeDeps()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := runDeliver(ctx, d, 999); err == nil {
		t.Fatal("expected error for unknown shelf marker, got nil")
	}

	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.sentCmds) != 0 {
		t.Errorf("expected no commands sent before shelf height is resolved, got %+v", d.sentCmds)
	}
}

func TestDeliver_MarkerNotFound_ReturnsError(t *testing.T) {
	withTestShelf(t, testShelfHeightMm)
	d := newFakeDeps()
	// scanForMarker looks at 0°, 90°, 180°; none show the marker.
	// Each angle reads idle + lookRetries+1 empty frames (see lookAtAngle).
	for range []int{0, 90, 180} {
		d.robotMsgs <- idle()
		for i := 0; i <= lookRetries; i++ {
			d.frames <- emptyFrame()
		}
	}
	d.robotMsgs <- idle() // servo reset to 90 on failure

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := runDeliver(ctx, d, testShelfMarkerID); err == nil {
		t.Fatal("expected error when shelf marker is never found, got nil")
	}
}

// --- alignToMarker (shared extraction): behavior preserved, no final pulse ---

func TestAlignToMarker_ReturnsWithoutFinalPulse_WhenAlignedInWindow(t *testing.T) {
	d := newFakeDeps()
	d.frames <- markerFrame(3, 260, 5, 2) // inside window, aligned

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := alignToMarker(ctx, d, 3); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.sentCmds) != 0 {
		t.Errorf("expected no commands sent (already aligned, no final pulse fired), got %+v", d.sentCmds)
	}
}

func TestAlignToMarker_FarZone_CorrectsThenAdvances(t *testing.T) {
	d := newFakeDeps()
	d.frames <- markerFrame(3, 500, 50, 0) // far, off-center -> correct heading
	d.robotMsgs <- idle()
	d.frames <- markerFrame(3, 500, 5, 0) // far, centered -> forward pulse
	d.robotMsgs <- idle()
	d.frames <- markerFrame(3, approachWindowMaxMm, 5, 0) // enters window, aligned -> return

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := alignToMarker(ctx, d, 3); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	d.mu.Lock()
	cmds := d.sentCmds
	d.mu.Unlock()

	turns := turnCmds(cmds)
	if len(turns) != 1 || turns[0].Cmd != "right" {
		t.Fatalf("expected one right turn correction, got %+v", turns)
	}
	last := cmds[len(cmds)-1]
	if last.Cmd != "forward" || last.Speed != approachForwardSpeed {
		t.Errorf("expected last command to be the approach forward pulse, got %+v", last)
	}
}

// --- moveCarriage ---

func TestMoveCarriage_SendsCmdWithMm(t *testing.T) {
	d := newFakeDeps()
	d.robotMsgs <- idle()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := moveCarriage(ctx, d, "carriage_up", 42); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.sentCmds) != 1 || d.sentCmds[0].Cmd != "carriage_up" || d.sentCmds[0].Mm != 42 {
		t.Errorf("expected carriage_up/42, got %+v", d.sentCmds)
	}
}
