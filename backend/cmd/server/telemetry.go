package main

import (
	"sync/atomic"
	"time"
)

type Clock interface {
	Now() time.Time
}
type RealClock struct{}
func (RealClock) Now() time.Time { return time.Now() }

type Telemetry struct {
	frameCount int64 // How many frames have been sent successfully
	dropFrameCount int64 // How many frames have been declined
	startTime int64 // The time we started frame counting
	Clock Clock // The current time (hack for testing)
}

type TelemetryResponse struct {
	ResponseType  string `json:"type"`
	CameraOnline  bool   `json:"camera_online"`
	CameraIp      string `json:"camera_ip,omitempty"`
	CameraFps     int64    `json:"camera_fps,omitempty"`
	ClientFps     int64    `json:"client_fps,omitempty"`
	ClientDroppedFrames int64    `json:"client_dropped_frames"`
}

func NewTelemetryResponse() *TelemetryResponse {
	return &TelemetryResponse{
		ResponseType: "telemetry",
	}
}

func NewTelemetry() *Telemetry {
	return &Telemetry{
		frameCount: 0,
		dropFrameCount: 0,
		startTime: time.Now().UnixNano(),
		Clock: RealClock{},
	}
}

func (t *Telemetry) GetFps() int64 {
	now := t.Clock.Now().UnixNano()
	dT := float64(now - atomic.LoadInt64(&t.startTime)) / float64(time.Second)
	if dT <= 0 {
		return 0
	}
	fps := float64(atomic.LoadInt64(&t.frameCount)) / dT
	return int64(fps)
}

func (t *Telemetry) GetDropFrameCount() int64 {
	return atomic.LoadInt64(&t.dropFrameCount)
}

func (t *Telemetry) Clear() {
	atomic.SwapInt64(&t.dropFrameCount, 0)
	atomic.SwapInt64(&t.frameCount, 0)
	atomic.SwapInt64(&t.startTime, time.Now().UnixNano())
}