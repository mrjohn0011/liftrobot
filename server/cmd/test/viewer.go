package main

import (
	"encoding/json"
	"sync"
)

type Viewer struct {
	frames chan []byte
	telemetry chan []byte
	fps int
	droppedFrames int64
	mu sync.RWMutex
}

func (v *Viewer) CollectTelemetry(telemetry *TelemetryResponse) {
	v.mu.RLock()
	telemetry.ClientFps = v.fps
	telemetry.ClientDroppedFrames = v.droppedFrames
	v.mu.RUnlock()
}

func (v *Viewer) SendTelemetry(telemetry *TelemetryResponse) error {
	clientTelemetry := *telemetry
	v.CollectTelemetry(&clientTelemetry)
	data, err := json.Marshal(clientTelemetry)
	if err != nil {
		return err
	}

	select {
	case v.telemetry <- data:
	default:
	}

	return nil
}

func (v *Viewer) SetFps(fps int) {
	v.mu.Lock()
	v.fps = fps
	v.mu.Unlock()
}
