package script

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/mrjohn0011/liftrobot/cmd/server/vision"
)

const testShelfMarkerID = 7

func runDeliver(ctx context.Context, deps ScriptDeps, markerID int) error {
	params, _ := json.Marshal(deliverParams{MarkerID: markerID})
	return (&DeliverScript{}).Run(ctx, params, deps)
}

// --- shelfDescendMm: the geometry driving placeOnShelf's descent ---

func TestShelfDescendMm_ComputesFromMarkerDy(t *testing.T) {
	// shelfSurface = 340 - dy; target fork height = shelfSurface + 15;
	// load height = 340 - 210 = 130; descend = loadHeight - targetForkHeight.
	m := vision.Marker{Dy: 100} // shelf surface at 240mm
	got := shelfDescendMm(m)
	want := 130 - (240 + forkClearanceMm)
	if got != want {
		t.Errorf("expected descend %d, got %d", want, got)
	}
}

func TestShelfDescendMm_ClampsToZero_WhenShelfAboveLoad(t *testing.T) {
	// Shelf surface at 340 - 0 = 340mm, well above the 130mm load height.
	m := vision.Marker{Dy: 0}
	if got := shelfDescendMm(m); got != 0 {
		t.Errorf("expected clamped descend 0, got %d", got)
	}
}

// --- placeOnShelf: the delivery-specific final sequence ---

func TestPlaceOnShelf_SendsExpectedCommandSequence(t *testing.T) {
	d := newFakeDeps()
	for i := 0; i < 3; i++ {
		d.robotMsgs <- idle()
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	const descendMm = 90
	if err := placeOnShelf(ctx, d, descendMm); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	d.mu.Lock()
	cmds := d.sentCmds
	d.mu.Unlock()

	if len(cmds) != 4 {
		t.Fatalf("expected 4 commands, got %+v", cmds)
	}

	if cmds[0].Cmd != "forward" || cmds[0].Speed != deliverPulseSpeed || cmds[0].Timeout != deliverPulseMs {
		t.Errorf("expected forward/%d/%dms, got %+v", deliverPulseSpeed, deliverPulseMs, cmds[0])
	}
	if cmds[1].Cmd != "carriage_down" || cmds[1].Mm != descendMm {
		t.Errorf("expected carriage_down/%d, got %+v", descendMm, cmds[1])
	}
	if cmds[2].Cmd != "backward" || cmds[2].Speed != deliverPulseSpeed || cmds[2].Timeout != deliverPulseMs {
		t.Errorf("expected backward/%d/%dms, got %+v", deliverPulseSpeed, deliverPulseMs, cmds[2])
	}
	if cmds[3].Cmd != "carriage_down" || cmds[3].Mm != grabCarriageDownMm {
		t.Errorf("expected final carriage_down/%d, got %+v", grabCarriageDownMm, cmds[3])
	}
}

func TestPlaceOnShelf_SkipsDescentCommand_WhenClampedToZero(t *testing.T) {
	d := newFakeDeps()
	for i := 0; i < 2; i++ {
		d.robotMsgs <- idle()
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := placeOnShelf(ctx, d, 0); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	d.mu.Lock()
	cmds := d.sentCmds
	d.mu.Unlock()

	if len(cmds) != 3 {
		t.Fatalf("expected 3 commands (no carriage_down for descent), got %+v", cmds)
	}
	if cmds[0].Cmd != "forward" {
		t.Errorf("expected forward first, got %+v", cmds[0])
	}
	if cmds[1].Cmd != "backward" {
		t.Errorf("expected backward second, got %+v", cmds[1])
	}
	if cmds[2].Cmd != "carriage_down" || cmds[2].Mm != grabCarriageDownMm {
		t.Errorf("expected final carriage_down/%d, got %+v", grabCarriageDownMm, cmds[2])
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

func TestDeliver_RaisesCarriageToTop_BeforeSearching(t *testing.T) {
	d := newFakeDeps()
	d.robotMsgs <- idle() // carriage_up to top limit
	// scanForMarker looks at 0°, 90°, 180°; none show the marker.
	for range []int{0, 90, 180} {
		d.robotMsgs <- idle()
		for i := 0; i <= lookRetries; i++ {
			d.frames <- emptyFrame()
		}
	}
	d.robotMsgs <- idle() // servo reset to 90 on failure

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	_ = runDeliver(ctx, d, testShelfMarkerID)

	d.mu.Lock()
	cmds := d.sentCmds
	d.mu.Unlock()

	if len(cmds) == 0 || cmds[0].Cmd != "carriage_up" || cmds[0].Mm != deliverCarriageToTopMm {
		t.Fatalf("expected first command carriage_up/%d, got %+v", deliverCarriageToTopMm, cmds)
	}
}

func TestDeliver_MarkerNotFound_ReturnsError(t *testing.T) {
	d := newFakeDeps()
	d.robotMsgs <- idle() // carriage_up to top limit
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

// --- alignToMarker (shared extraction): behavior preserved, returns marker, no final pulse ---

func TestAlignToMarker_ReturnsWithoutFinalPulse_WhenAlignedInWindow(t *testing.T) {
	d := newFakeDeps()
	d.frames <- markerFrame(3, 260, 5, 2) // inside window, aligned

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if _, err := alignToMarker(ctx, d, 3); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.sentCmds) != 0 {
		t.Errorf("expected no commands sent (already aligned, no final pulse fired), got %+v", d.sentCmds)
	}
}

func TestAlignToMarker_ReturnsAligningMarker(t *testing.T) {
	d := newFakeDeps()
	d.frames <- markerFrameWithDy(3, 260, 5, 2, 42) // inside window, aligned

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	m, err := alignToMarker(ctx, d, 3)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if m.Id != 3 || m.Dy != 42 {
		t.Errorf("expected returned marker to match the aligning frame's marker, got %+v", m)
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

	if _, err := alignToMarker(ctx, d, 3); err != nil {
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
