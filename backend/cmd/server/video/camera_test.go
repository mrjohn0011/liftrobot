package video

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCamera_NewCameraDefaults(t *testing.T) {
	c := NewCamera()
	if c.Connected {
		t.Error("expected Connected=false")
	}
	if c.Ip != "" {
		t.Errorf("expected empty Ip, got %q", c.Ip)
	}
	if c.TData == nil {
		t.Error("expected non-nil TData")
	}
}

func TestCamera_Set(t *testing.T) {
	c := NewCamera()
	c.Set(true, "192.168.1.1")
	if !c.Connected {
		t.Error("expected Connected=true")
	}
	if c.Ip != "192.168.1.1" {
		t.Errorf("expected Ip=192.168.1.1, got %q", c.Ip)
	}
}

func TestCamera_CollectTelemetry(t *testing.T) {
	base := time.Date(2022, 5, 1, 12, 0, 0, 0, time.UTC)
	c := NewCamera()
	c.Set(true, "10.0.0.1")
	c.TData.Clock = mockClock{now: base}
	atomic.StoreInt64(&c.TData.startTime, base.Add(-2*time.Second).UnixNano())
	atomic.StoreInt64(&c.TData.frameCount, 20)

	snap := newTelemetrySnapshot()
	c.collectTelemetry(snap)

	if !snap.CameraOnline {
		t.Error("expected CameraOnline=true")
	}
	if snap.CameraIp != "10.0.0.1" {
		t.Errorf("expected CameraIp=10.0.0.1, got %q", snap.CameraIp)
	}
	if snap.CameraFps != 10 {
		t.Errorf("expected CameraFps=10, got %d", snap.CameraFps)
	}
}

func TestCamera_ConcurrentSetAndCollect(t *testing.T) {
	c := NewCamera()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			c.Set(true, "1.2.3.4")
		}()
		go func() {
			defer wg.Done()
			c.collectTelemetry(newTelemetrySnapshot())
		}()
	}
	wg.Wait()
}
