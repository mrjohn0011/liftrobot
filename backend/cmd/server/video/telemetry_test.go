package video

import (
	"sync/atomic"
	"testing"
	"time"
)

type mockClock struct {
	now time.Time
}

func (m mockClock) Now() time.Time { return m.now }

func TestTelemetry_GetFpsCalculation(t *testing.T) {
	base := time.Date(2022, 5, 1, 12, 13, 14, 0, time.UTC)
	tel := NewTelemetry()
	tel.Clock = mockClock{now: base}
	atomic.StoreInt64(&tel.startTime, base.Add(-5*time.Second).UnixNano())
	atomic.StoreInt64(&tel.frameCount, 50)

	if fps := tel.GetFps(); fps != 10 {
		t.Errorf("expected fps=10, got %d", fps)
	}
}

func TestTelemetry_GetFpsZero(t *testing.T) {
	base := time.Date(2022, 5, 1, 12, 13, 14, 0, time.UTC)
	tel := NewTelemetry()
	tel.Clock = mockClock{now: base}
	atomic.StoreInt64(&tel.startTime, base.UnixNano())

	if fps := tel.GetFps(); fps != 0 {
		t.Errorf("expected fps=0, got %d", fps)
	}
}

func TestTelemetry_GetFpsNoFrames(t *testing.T) {
	base := time.Date(2022, 5, 1, 12, 13, 14, 0, time.UTC)
	tel := NewTelemetry()
	tel.Clock = mockClock{now: base}
	atomic.StoreInt64(&tel.startTime, base.Add(-10*time.Second).UnixNano())
	atomic.StoreInt64(&tel.frameCount, 0)

	if fps := tel.GetFps(); fps != 0 {
		t.Errorf("expected fps=0 with no frames, got %d", fps)
	}
}

func TestTelemetry_GetDropFrameCount(t *testing.T) {
	tel := NewTelemetry()
	atomic.StoreInt64(&tel.dropFrameCount, 42)

	if got := tel.GetDropFrameCount(); got != 42 {
		t.Errorf("expected 42, got %d", got)
	}
}

func TestTelemetry_Clear(t *testing.T) {
	base := time.Date(2022, 5, 1, 12, 13, 14, 0, time.UTC)
	tel := NewTelemetry()
	tel.Clock = mockClock{now: base}
	atomic.StoreInt64(&tel.frameCount, 99)
	atomic.StoreInt64(&tel.dropFrameCount, 7)

	tel.Clear()

	if got := atomic.LoadInt64(&tel.frameCount); got != 0 {
		t.Errorf("expected frameCount=0, got %d", got)
	}
	if got := atomic.LoadInt64(&tel.dropFrameCount); got != 0 {
		t.Errorf("expected dropFrameCount=0, got %d", got)
	}
	if fps := tel.GetFps(); fps != 0 {
		t.Errorf("expected fps=0 right after Clear, got %d", fps)
	}
}

func TestNewTelemetrySnapshot_Defaults(t *testing.T) {
	snap := newTelemetrySnapshot()
	if snap.Type != "telemetry" {
		t.Errorf("expected Type=telemetry, got %q", snap.Type)
	}
	if snap.CameraOnline {
		t.Error("expected CameraOnline=false by default")
	}
	if snap.CameraIp != "" {
		t.Errorf("expected empty CameraIp, got %q", snap.CameraIp)
	}
	if snap.CameraFps != 0 || snap.ClientFps != 0 || snap.ClientDroppedFrames != 0 {
		t.Error("expected all numeric fields zero by default")
	}
}
