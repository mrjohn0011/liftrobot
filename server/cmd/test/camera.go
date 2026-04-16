package main

import (
	"sync"
)

type Camera struct {
	Ip string
	Connected bool
	TData *Telemetry
	mu sync.RWMutex
}

func NewCamera() *Camera {
	return &Camera{
		Ip: "",
		Connected: false,
		TData: NewTelemetry(),
	}
}

func (c *Camera) CollectTelemetry(telemetry *TelemetryResponse) {
	c.mu.RLock()
	telemetry.CameraIp = c.Ip
	telemetry.CameraOnline = c.Connected
	telemetry.CameraFps = c.TData.GetFps()
	c.mu.RUnlock()
}

func (c *Camera) Set(connected bool, ip string){
	c.mu.Lock()
	c.Ip = ip
	c.Connected = connected
	c.mu.Unlock()
}
