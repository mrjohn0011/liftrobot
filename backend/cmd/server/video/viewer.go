package video

import (
	"encoding/json"

	"github.com/mrjohn0011/liftrobot/cmd/server/vision"
)

// Viewer represents a single browser WebSocket connection receiving the stream.
type Viewer struct {
	Frames    chan vision.Frame
	Telemetry chan []byte
	tData     *Telemetry
}

func newViewer() *Viewer {
	return &Viewer{
		Frames:    make(chan vision.Frame, 1),
		Telemetry: make(chan []byte, 1),
		tData:     NewTelemetry(),
	}
}

func (v *Viewer) collectTelemetry(snap *TelemetrySnapshot) {
	snap.ClientFps = v.tData.GetFps()
	snap.ClientDroppedFrames = v.tData.GetDropFrameCount()
}

// SendTelemetry marshals a per-viewer snapshot and enqueues it (drops if full).
func (v *Viewer) SendTelemetry(snap *TelemetrySnapshot) error {
	clientSnap := *snap
	v.collectTelemetry(&clientSnap)
	data, err := json.Marshal(clientSnap)
	if err != nil {
		return err
	}
	select {
	case v.Telemetry <- data:
	default:
	}
	return nil
}
