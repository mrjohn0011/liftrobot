package main

import "sync"

type ServerClient struct {
	frames chan []byte
	statuses chan []byte
	fps int
	mu sync.RWMutex
}

func (sc *ServerClient) SetFps(fps int) {
	sc.mu.Lock()
	sc.fps = fps
	sc.mu.Unlock()
}
