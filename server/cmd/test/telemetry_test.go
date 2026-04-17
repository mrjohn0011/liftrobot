package main

import (
	"sync/atomic"
	"testing"
	"time"
)

type MockClock struct {
	now time.Time
}

func (m MockClock) Now() time.Time { return m.now }

func TestTelemetry_GetFpsCalculation(t *testing.T) {
	base := time.Date(2022, 5, 1, 12, 13, 14, 0, time.UTC)
	clock := MockClock{now: base}
	telemetry := NewTelemetry()
	telemetry.Clock = clock

	atomic.StoreInt64(&telemetry.startTime, base.Add(-5*time.Second).UnixNano())
	atomic.StoreInt64(&telemetry.frameCount, 50)

	fps := telemetry.GetFps()
	if fps != 10 {
		t.Errorf("expected fps=10, got %d", fps)
	}
}

func TestTelemetry_GetFpsZero(t *testing.T) {
	base := time.Date(2022, 5, 1, 12, 13, 14, 0, time.UTC)
	clock := MockClock{now: base}
	telemetry := NewTelemetry()
	telemetry.Clock = clock
	// startTime == now → dT == 0
	atomic.StoreInt64(&telemetry.startTime, base.UnixNano())

	fps := telemetry.GetFps()
	if fps != 0 {
		t.Errorf("expected fps=0, got %d", fps)
	}
}

func TestTelemetry_GetFpsNoFrames(t *testing.T) {
	base := time.Date(2022, 5, 1, 12, 13, 14, 0, time.UTC)
	clock := MockClock{now: base}
	telemetry := NewTelemetry()
	telemetry.Clock = clock

	atomic.StoreInt64(&telemetry.startTime, base.Add(-10*time.Second).UnixNano())
	atomic.StoreInt64(&telemetry.frameCount, 0)

	fps := telemetry.GetFps()
	if fps != 0 {
		t.Errorf("expected fps=0 with no frames, got %d", fps)
	}
}

func TestTelemetry_GetDropFrameCount(t *testing.T) {
	telemetry := NewTelemetry()
	atomic.StoreInt64(&telemetry.dropFrameCount, 42)

	if got := telemetry.GetDropFrameCount(); got != 42 {
		t.Errorf("expected dropFrameCount=42, got %d", got)
	}
}

func TestTelemetry_Clear(t *testing.T) {
	base := time.Date(2022, 5, 1, 12, 13, 14, 0, time.UTC)
	clock := MockClock{now: base}
	telemetry := NewTelemetry()
	telemetry.Clock = clock

	atomic.StoreInt64(&telemetry.frameCount, 99)
	atomic.StoreInt64(&telemetry.dropFrameCount, 7)

	telemetry.Clear()

	if got := atomic.LoadInt64(&telemetry.frameCount); got != 0 {
		t.Errorf("expected frameCount=0 after Clear, got %d", got)
	}
	if got := atomic.LoadInt64(&telemetry.dropFrameCount); got != 0 {
		t.Errorf("expected dropFrameCount=0 after Clear, got %d", got)
	}
	// startTime reset to ~now; GetFps should return 0 (no frames yet)
	fps := telemetry.GetFps()
	if fps != 0 {
		t.Errorf("expected fps=0 right after Clear, got %d", fps)
	}
}

func TestNewTelemetryResponse_Defaults(t *testing.T) {
	resp := NewTelemetryResponse()
	if resp.ResponseType != "telemetry" {
		t.Errorf("expected ResponseType=telemetry, got %q", resp.ResponseType)
	}
	if resp.CameraOnline != false {
		t.Error("expected CameraOnline=false by default")
	}
	if resp.CameraIp != "" {
		t.Errorf("expected empty CameraIp, got %q", resp.CameraIp)
	}
	if resp.CameraFps != 0 || resp.ClientFps != 0 || resp.ClientDroppedFrames != 0 {
		t.Error("expected all numeric fields zero by default")
	}
}
