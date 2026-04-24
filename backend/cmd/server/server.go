package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

type frameSubscriber chan FrameMessage

type VideoServer struct {
	viewers    map[*websocket.Conn]*Viewer
	upgrader   websocket.Upgrader
	camera     *Camera
	mu         sync.RWMutex
	scriptSubs map[frameSubscriber]struct{}
}

func NewVideoServer() *VideoServer {
	return &VideoServer{
		viewers:    make(map[*websocket.Conn]*Viewer),
		scriptSubs: make(map[frameSubscriber]struct{}),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
	}
}

func (srv *VideoServer) getCamera() *Camera {
	srv.mu.RLock()
	defer srv.mu.RUnlock()
	return srv.camera
}

func (srv *VideoServer) removeViewer(conn *websocket.Conn) {
	srv.mu.Lock()
	delete(srv.viewers, conn)
	srv.mu.Unlock()
}

func (srv *VideoServer) addViewer(conn *websocket.Conn) *Viewer {
	viewer := &Viewer{
		frames:    make(chan FrameMessage, 1),
		telemetry: make(chan []byte, 1),
		tData:     NewTelemetry(),
	}

	srv.mu.Lock()
	srv.viewers[conn] = viewer
	cam := srv.camera
	srv.mu.Unlock()

	fmt.Println("Viewer connected")
	if cam != nil {
		telemetry := NewTelemetryResponse()
		cam.CollectTelemetry(telemetry)
		_ = viewer.SendTelemetry(telemetry)
	}

	return viewer
}

func (srv *VideoServer) StartTelemetryWorker() {
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			srv.BroadcastTelemetry(true)
		}
	}()
}

func (srv *VideoServer) BroadcastTelemetry(shouldClear bool) {
	telemetry := NewTelemetryResponse()
	cam := srv.getCamera()
	if cam != nil {
		cam.CollectTelemetry(telemetry)
		if shouldClear {
			cam.TData.Clear()
		}
	}

	srv.mu.RLock()
	defer srv.mu.RUnlock()
	for _, v := range srv.viewers {
		_ = v.SendTelemetry(telemetry)
		if shouldClear {
			v.tData.Clear()
		}
	}
}

func (srv *VideoServer) Broadcast(msg FrameMessage) {
	srv.mu.RLock()
	defer srv.mu.RUnlock()

	for _, v := range srv.viewers {
		select {
		case v.frames <- msg:
			atomic.AddInt64(&v.tData.frameCount, 1)
		default:
			select {
			case <-v.frames:
				atomic.AddInt64(&v.tData.dropFrameCount, 1)
			default:
			}

			select {
			case v.frames <- msg:
				atomic.AddInt64(&v.tData.frameCount, 1)
			default:
				atomic.AddInt64(&v.tData.dropFrameCount, 1)
			}
		}
	}

	for ch := range srv.scriptSubs {
		select {
		case ch <- msg:
		default:
		}
	}
}

// subscribeFrames Register a channel for frames
func (srv *VideoServer) subscribeFrames() frameSubscriber {
	ch := make(frameSubscriber, 1)
	srv.mu.Lock()
	srv.scriptSubs[ch] = struct{}{}
	srv.mu.Unlock()
	return ch
}

// unsubscribeFrames Unregister a subscriber for frames
func (srv *VideoServer) unsubscribeFrames(ch frameSubscriber) {
	srv.mu.Lock()
	delete(srv.scriptSubs, ch)
	srv.mu.Unlock()
	close(ch)
}

func (srv *VideoServer) CameraHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := srv.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	fmt.Println("Camera connected")

	rawFrames := make(chan []byte, 1)
	defer close(rawFrames)

	go func() {
		for frame := range rawFrames {
			markers := DetectMarkers(frame)
			srv.Broadcast(NewFrameMessage(frame, markers))
		}
	}()

	for {
		conn.SetReadDeadline(time.Now().Add(15 * time.Second))
		msgType, frame, err := conn.ReadMessage()
		if err != nil {
			break
		}

		if msgType == websocket.TextMessage {
			var camStatus Camera
			fmt.Printf("Status received: %s\n", string(frame))
			if err := json.Unmarshal(frame, &camStatus); err != nil {
				fmt.Println("Status decoding error")
				continue
			}

			srv.mu.Lock()
			if srv.camera == nil {
				srv.camera = NewCamera()
			}
			srv.mu.Unlock()

			srv.camera.Set(true, camStatus.Ip)
			srv.BroadcastTelemetry(false)
			continue
		}

		if msgType == websocket.BinaryMessage {
			cam := srv.getCamera()
			if cam == nil {
				continue
			}
			atomic.AddInt64(&cam.TData.frameCount, 1)

			// Drop frame if detector is still busy with the previous one.
			select {
			case rawFrames <- frame:
			default:
			}
		}
	}

	fmt.Println("Camera disconnected")
	cam := srv.getCamera()
	if cam != nil {
		cam.Set(false, "")
		cam.TData.Clear()
	}
	srv.BroadcastTelemetry(true)
}

func (srv *VideoServer) ViewerHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := srv.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	viewer := srv.addViewer(conn)

	go func() {
		for {
			select {
			case telemetryData, ok := <-viewer.telemetry:
				if !ok {
					return
				}
				conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
				if err := conn.WriteMessage(websocket.TextMessage, telemetryData); err != nil {
					return
				}
			case msg, ok := <-viewer.frames:
				if !ok {
					return
				}
				conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
				if err := conn.WriteMessage(websocket.BinaryMessage, msg.Image); err != nil {
					return
				}
				markersData, err := json.Marshal(msg)
				if err == nil {
					conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
					if err := conn.WriteMessage(websocket.TextMessage, markersData); err != nil {
						return
					}
				}
			}
		}
	}()

	// Awaiting user to disconnect
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			break
		}
	}

	srv.removeViewer(conn)
	close(viewer.frames)
	close(viewer.telemetry)
	fmt.Println("Viewer disconnected")
}
