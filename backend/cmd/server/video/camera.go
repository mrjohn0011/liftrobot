package video

import "sync"

// Camera tracks the connection state and telemetry of the camera device.
type Camera struct {
	Ip        string
	Connected bool
	TData     *Telemetry
	mu        sync.RWMutex
}

func NewCamera() *Camera {
	return &Camera{TData: NewTelemetry()}
}

func (c *Camera) Set(connected bool, ip string) {
	c.mu.Lock()
	c.Ip = ip
	c.Connected = connected
	c.mu.Unlock()
}

func (c *Camera) IsOnline() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Connected
}

func (c *Camera) collectTelemetry(snap *TelemetrySnapshot) {
	c.mu.RLock()
	snap.CameraIp = c.Ip
	snap.CameraOnline = c.Connected
	snap.CameraFps = c.TData.GetFps()
	c.mu.RUnlock()
}
