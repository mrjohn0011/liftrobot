package main

import (
	"encoding/json"
	"sync/atomic"
	"testing"
	"time"
)

func newTestViewer() *Viewer {
	return &Viewer{
		frames:    make(chan FrameMessage, 1),
		telemetry: make(chan []byte, 1),
		tData:     NewTelemetry(),
	}
}

func TestViewer_SendTelemetry_EnqueuesJSON(t *testing.T) {
	v := newTestViewer()
	resp := NewTelemetryResponse()
	resp.CameraOnline = true
	resp.CameraFps = 30

	if err := v.SendTelemetry(resp); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	select {
	case data := <-v.telemetry:
		var got TelemetryResponse
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatalf("invalid JSON: %v", err)
		}
		if !got.CameraOnline {
			t.Error("expected CameraOnline=true in JSON")
		}
		if got.CameraFps != 30 {
			t.Errorf("expected CameraFps=30, got %d", got.CameraFps)
		}
	default:
		t.Error("expected message in telemetry channel")
	}
}

// If the telemetry channel is full, SendTelemetry must drop silently (select default).
func TestViewer_SendTelemetry_NonBlocking(t *testing.T) {
	v := newTestViewer()
	resp := NewTelemetryResponse()

	_ = v.SendTelemetry(resp) // fills the channel (capacity 1)
	done := make(chan struct{})
	go func() {
		_ = v.SendTelemetry(resp)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Error("SendTelemetry blocked on full channel")
	}
}

func TestViewer_CollectTelemetry(t *testing.T) {
	base := time.Date(2022, 5, 1, 12, 0, 0, 0, time.UTC)
	v := newTestViewer()
	v.tData.Clock = MockClock{now: base}
	atomic.StoreInt64(&v.tData.startTime, base.Add(-4*time.Second).UnixNano())
	atomic.StoreInt64(&v.tData.frameCount, 40)
	atomic.StoreInt64(&v.tData.dropFrameCount, 5)

	resp := NewTelemetryResponse()
	v.collectTelemetry(resp)

	if resp.ClientFps != 10 {
		t.Errorf("expected ClientFps=10, got %d", resp.ClientFps)
	}
	if resp.ClientDroppedFrames != 5 {
		t.Errorf("expected ClientDroppedFrames=5, got %d", resp.ClientDroppedFrames)
	}
}
