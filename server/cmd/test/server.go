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
		droppedFrames: 0,
		fps: 0,
	}

	srv.mu.Lock()
	srv.viewers[conn] = viewer
	srv.mu.Unlock()

	log.Println("Viewer connected")
	if (srv.camera != nil){
		telemetry := &TelemetryResponse{}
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

func (srv *VideoServer) BroadcastTelemetry(){
	telemetry := &TelemetryResponse{}
	srv.camera.CollectTelemetry(telemetry)

	srv.mu.RLock()
	defer srv.mu.RUnlock()
	for _, cl := range srv.viewers {
		_ = cl.SendTelemetry(telemetry)
	}
}

func (srv *VideoServer) Broadcast(frame []byte){
	srv.mu.RLock()
	defer srv.mu.RUnlock()

	for _, v := range srv.viewers {
		select {
		case v.frames <- frame:
		default:
			select {
			case <- v.frames:
				atomic.AddInt64(&v.droppedFrames, 1)
			default:
			}

			select {
			case v.frames <- frame:
			default:
				atomic.AddInt64(&v.droppedFrames, 1)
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
	fpsCheckTime := time.Now()
	fps := 0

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
				srv.camera = &Camera{}
			}
			srv.mu.Unlock()
			srv.camera.Set(camStatus.Connected, camStatus.Ip, 0)

			srv.BroadcastTelemetry()
			continue
		}

		// Broadcast frame binary data
		if msgType == websocket.BinaryMessage {
			fps++
			if (time.Since(fpsCheckTime) >= 5 * time.Second){
				srv.camera.SetFps(fps / 5)
				fpsCheckTime = time.Now()
				fps = 0
			}

			srv.Broadcast(frame)
		}
	}

	fmt.Println("Camera disconnected")
	srv.camera.Set(false, "", 0)
	srv.BroadcastTelemetry()
}

func (srv *VideoServer) ViewerHandler(w http.ResponseWriter, r *http.Request){
	// Upgrading to websockets
	conn, err := srv.upgrader.Upgrade(w, r, nil)
	if (err != nil) {
		return
	}
	defer conn.Close()
	
	// Registering a new client
	client := srv.AddViewer(conn)

	// Sending frames to client
	go func () {
		fpsCheckTime := time.Now()
		fps := 0	

		for {
			select {
			case statusData, ok := <- client.telemetry:
				if (!ok){
					return
				}
				conn.SetWriteDeadline(time.Now().Add(time.Second * 2))
				if err := conn.WriteMessage(websocket.TextMessage, statusData); err != nil {
					return
				}
				
			case frame, ok := <- client.frames:
				if (!ok) {
					return
				}
				fps++
				if (time.Since(fpsCheckTime) >= 5 * time.Second){
					client.SetFps(fps / 5)
					fpsCheckTime = time.Now()
					fps = 0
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
	close(client.frames)
	close(client.telemetry)
	log.Println("Viewer disconnected")
}