package main

import (
	"sync"
)

type Camera struct {
	Ip string `json:"ip,omitempty"`
	Connected bool `json:"connected"`
	Fps int `json:"fps"`
	mu sync.RWMutex
}

func (c *Camera) CollectTelemetry(telemetry *TelemetryResponse) {
	c.mu.RLock()
	telemetry.CameraIp = c.Ip
	telemetry.CameraOnline = c.Connected
	telemetry.CameraFps = c.Fps
	c.mu.RUnlock()
}

func (c *Camera) SetFps(fps int){
	c.mu.Lock()
	c.Fps = fps
	c.mu.Unlock()
}

func (c *Camera) Set(connected bool, ip string, fps int){
	c.mu.Lock()
	c.Ip = ip
	c.Connected = true
	c.Fps = fps
	c.mu.Unlock()
}