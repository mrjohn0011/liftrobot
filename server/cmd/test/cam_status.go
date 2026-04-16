package main

import (
	"encoding/json"
	"log"
	"sync"
)

type CameraStatus struct {
	Ip string `json:"ip,omitempty"`
	Connected bool `json:"connected"`
	Fps int `json:"fps"`
	mu sync.RWMutex
}

type CameraStatusResponse struct {
	ResponseType string `json:"type"`
	Connected bool `json:"connected"`
	Ip string `json:"ip,omitempty"`
	Fps int `json:"fps"`
}

func (cs *CameraStatus) MakeResponse() ([]byte, error) {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	response := &CameraStatusResponse{
		ResponseType: "cam_status",
		Ip: cs.Ip,
		Fps: cs.Fps,
		Connected: cs.Connected,
	}
	data, e := json.Marshal(response)
	if (e != nil){
		log.Printf("Error marshaling status: %v", e)
		return nil, e
	}

	return data, nil
}

func (cs *CameraStatus) SetFps(fps int){
	cs.mu.Lock()
	cs.Fps = fps
	cs.mu.Unlock()
}

func (cs *CameraStatus) Set(connected bool, ip string, fps int){
	cs.mu.Lock()
	cs.Ip = ip
	cs.Connected = true
	cs.Fps = fps
	cs.mu.Unlock()
}