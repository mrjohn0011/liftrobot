package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type VideoServer struct {
	wsClients map[*websocket.Conn] *ServerClient
	upgrader websocket.Upgrader
	cameraStatus *CameraStatus
	mu sync.RWMutex
}

func (vs *VideoServer) RemoveConnection(conn *websocket.Conn){
	vs.mu.Lock()
	delete(vs.wsClients, conn)
	vs.mu.Unlock()
}

func (vs *VideoServer) AddClient(conn *websocket.Conn) *ServerClient {
	client := &ServerClient{
		frames: make(chan []byte, 4),
		statuses: make(chan []byte, 1),
		fps: 0,
	}

	vs.mu.Lock()
	vs.wsClients[conn] = client
	vs.mu.Unlock()

	log.Println("Viewer connected")
	if (vs.cameraStatus != nil){
		status, _ := vs.cameraStatus.MakeResponse()
		client.statuses <- status
	}
	return client
}

func NewVideoServer() *VideoServer {
	return &VideoServer{
		wsClients: make(map[*websocket.Conn] *ServerClient),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
	}
}

func (vs *VideoServer) BroadcastStatus(){
	data, err := vs.cameraStatus.MakeResponse()
	if (err != nil){
		return
	}

	vs.mu.RLock()
	defer vs.mu.RUnlock()
	for _, cl := range vs.wsClients {
		select {
		case cl.statuses <- data:
		default:
		}
	}
}

func (vs *VideoServer) Broadcast(frame []byte){
	vs.mu.RLock()
	defer vs.mu.RUnlock()

	for _, cl := range vs.wsClients {
		select {
		case cl.frames <- frame:
		default:
		}
	}
}

func (vs *VideoServer) CameraHandler(w http.ResponseWriter, r *http.Request){
	// Upgrading to websockets
	conn, err := vs.upgrader.Upgrade(w, r, nil)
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

		// Broadcast status camera data
		if msgType == websocket.TextMessage {
			var camStatus CameraStatus

			fmt.Printf("Status received: %s\n", string(frame))
			if err := json.Unmarshal(frame, &camStatus); err != nil {
				fmt.Println("Status decoding error")
				continue
			}

			vs.mu.Lock()
			if vs.cameraStatus == nil {
				vs.cameraStatus = &CameraStatus{}
			}
			vs.mu.Unlock()
			vs.cameraStatus.Set(camStatus.Connected, camStatus.Ip, 0)

			vs.BroadcastStatus()
			continue
		}

		// Broadcast frame binary data
		if msgType == websocket.BinaryMessage {
			fps++
			if (time.Since(fpsCheckTime) >= 5 * time.Second){
				vs.cameraStatus.SetFps(fps / 5)
				log.Printf("FPS: %d", fps / 5)
				fpsCheckTime = time.Now()
				fps = 0
			}

			vs.Broadcast(frame)
		}
	}

	fmt.Println("Camera disconnected")
	vs.cameraStatus.Set(false, "", 0)
	vs.BroadcastStatus()
}

func (vs *VideoServer) ViewerHandler(w http.ResponseWriter, r *http.Request){
	// Upgrading to websockets
	conn, err := vs.upgrader.Upgrade(w, r, nil)
	if (err != nil) {
		return
	}
	defer conn.Close()
	
	// Registering a new client
	client := vs.AddClient(conn)

	// Sending frames to client
	go func () {
		fpsCheckTime := time.Now()
		fps := 0	

		for {
			select {
			case statusData, ok := <- client.statuses:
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
					log.Printf("FPS [%s]: %d", conn.RemoteAddr().String(), fps / 5)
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
	vs.RemoveConnection(conn)
	close(client.frames)
	log.Println("Viewer disconnected")
}