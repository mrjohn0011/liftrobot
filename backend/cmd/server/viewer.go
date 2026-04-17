package main

import (
	"encoding/json"
)

type Viewer struct {
	frames    chan FrameMessage
	telemetry chan []byte
	tData     *Telemetry
}
 
func (v *Viewer) collectTelemetry(telemetry *TelemetryResponse) {
	telemetry.ClientFps = v.tData.GetFps()
	telemetry.ClientDroppedFrames = v.tData.GetDropFrameCount()
}

func (v *Viewer) SendTelemetry(telemetry *TelemetryResponse) error {
	clientTelemetry := *telemetry
	v.collectTelemetry(&clientTelemetry)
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
