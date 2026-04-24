package video

import (
	"sync/atomic"
	"time"
)

// Clock is an interface for time, allowing tests to inject a fake clock.
type Clock interface {
	Now() time.Time
}

type realClock struct{}

func (realClock) Now() time.Time { return time.Now() }

// Telemetry tracks frame counts using lock-free atomics.
type Telemetry struct {
	frameCount     int64
	dropFrameCount int64
	startTime      int64
	Clock          Clock
}

func NewTelemetry() *Telemetry {
	return &Telemetry{
		startTime: time.Now().UnixNano(),
		Clock:     realClock{},
	}
}

func (t *Telemetry) GetFps() int64 {
	now := t.Clock.Now().UnixNano()
	dT := float64(now-atomic.LoadInt64(&t.startTime)) / float64(time.Second)
	if dT <= 0 {
		return 0
	}
	return int64(float64(atomic.LoadInt64(&t.frameCount)) / dT)
}

func (t *Telemetry) GetDropFrameCount() int64 {
	return atomic.LoadInt64(&t.dropFrameCount)
}

func (t *Telemetry) Clear() {
	atomic.StoreInt64(&t.dropFrameCount, 0)
	atomic.StoreInt64(&t.frameCount, 0)
	atomic.StoreInt64(&t.startTime, time.Now().UnixNano())
}

// TelemetrySnapshot is the JSON payload sent to viewers every 5 seconds.
type TelemetrySnapshot struct {
	Type                string `json:"type"`
	CameraOnline        bool   `json:"camera_online"`
	CameraIp            string `json:"camera_ip,omitempty"`
	CameraFps           int64  `json:"camera_fps,omitempty"`
	ClientFps           int64  `json:"client_fps,omitempty"`
	ClientDroppedFrames int64  `json:"client_dropped_frames"`
}

func newTelemetrySnapshot() *TelemetrySnapshot {
	return &TelemetrySnapshot{Type: "telemetry"}
}
