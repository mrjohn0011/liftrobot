package main

import (
	"encoding/json"
	"sync"
)

type Viewer struct {
	frames chan []byte
	telemetry chan []byte
	tData *Telemetry
	mu sync.RWMutex
}

func (v *Viewer) CollectTelemetry(telemetry *TelemetryResponse) {
	telemetry.ClientFps = v.tData.GetFps()
	telemetry.ClientDroppedFrames = v.tData.GetDropFrameCount()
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

