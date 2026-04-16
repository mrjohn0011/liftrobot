package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

type VideoServer struct {
	viewers map[*websocket.Conn] *Viewer
	upgrader websocket.Upgrader
	camera *Camera
	mu sync.RWMutex
}

func (srv *VideoServer) RemoveConnection(conn *websocket.Conn){
	srv.mu.Lock()
	delete(srv.viewers, conn)
	srv.mu.Unlock()
}

func (srv *VideoServer) AddViewer(conn *websocket.Conn) *Viewer {
	viewer := &Viewer{
		frames: make(chan []byte, 1),
		telemetry: make(chan []byte, 1),
		tData: NewTelemetry(),
	}

	srv.mu.Lock()
	srv.viewers[conn] = viewer
	srv.mu.Unlock()

	log.Println("Viewer connected")
	if (srv.camera != nil){
		telemetry := NewTelemetryResponse()
		srv.camera.CollectTelemetry(telemetry)
		_ = viewer.SendTelemetry(telemetry)
	}

	return viewer
}

func NewVideoServer() *VideoServer {
	return &VideoServer{
		viewers: make(map[*websocket.Conn] *Viewer),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
	}
}

func (srv *VideoServer) StartTelemetryWorker(){
	go func(){
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			srv.BroadcastTelemetry(true)
		}
	}()
}

func (srv *VideoServer) BroadcastTelemetry(shouldClear bool){
	telemetry := NewTelemetryResponse()
	if (srv.camera != nil){
		srv.camera.CollectTelemetry(telemetry)
		if (shouldClear){
			srv.camera.TData.Clear()
		}
	}

	srv.mu.RLock()
	defer srv.mu.RUnlock()
	for _, v := range srv.viewers {
		_ = v.SendTelemetry(telemetry)
		if (shouldClear){
			v.tData.Clear()
		}
	}
}

func (srv *VideoServer) Broadcast(frame []byte){
	srv.mu.RLock()
	defer srv.mu.RUnlock()

	for _, v := range srv.viewers {
		select {
		case v.frames <- frame:
			atomic.AddInt64(&v.tData.frameCount, 1)
		default:
			select {
			case <- v.frames:
				atomic.AddInt64(&v.tData.dropFrameCount, 1)
			default:
			}

			select {
			case v.frames <- frame:
				atomic.AddInt64(&v.tData.frameCount, 1)
			default:
				atomic.AddInt64(&v.tData.dropFrameCount, 1)
			}
		}
	}
}

func (srv *VideoServer) CameraHandler(w http.ResponseWriter, r *http.Request){
	// Upgrading to websockets
	conn, err := srv.upgrader.Upgrade(w, r, nil)
	if (err != nil) {
		return
	}
	defer conn.Close()

	log.Println("Camera connected")

	for {
		msgType, frame, err := conn.ReadMessage()
		conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		if (err != nil) {
			break
		}

		// Camera status data received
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

		// Broadcast frame binary data
		if msgType == websocket.BinaryMessage {
			atomic.AddInt64(&srv.camera.TData.frameCount, 1)
			srv.Broadcast(frame)
		}
	}

	fmt.Println("Camera disconnected")
	srv.camera.Set(false, "")
	srv.camera.TData.Clear()
	srv.BroadcastTelemetry(true)
}

func (srv *VideoServer) ViewerHandler(w http.ResponseWriter, r *http.Request){
	// Upgrading to websockets
	conn, err := srv.upgrader.Upgrade(w, r, nil)
	if (err != nil) {
		return
	}
	defer conn.Close()
	
	// Registering a new viewer
	viewer := srv.AddViewer(conn)

	// Sending data to browser
	go func () {	
		for {
			select {
			case telemetryData, ok := <- viewer.telemetry:
				if (!ok){
					return
				}
				conn.SetWriteDeadline(time.Now().Add(time.Second * 2))
				if err := conn.WriteMessage(websocket.TextMessage, telemetryData); err != nil {
					return
				}
				
			case frame, ok := <- viewer.frames:
				if (!ok) {
					return
				}

				conn.SetWriteDeadline(time.Now().Add(time.Second * 2))
				
				if err := conn.WriteMessage(websocket.BinaryMessage, frame); err != nil {
					return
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

	// Unregistering client and closing the channel
	srv.RemoveConnection(conn)
	close(viewer.frames)
	close(viewer.telemetry)
	log.Println("Viewer disconnected")
}