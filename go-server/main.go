package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// ── Robot broker ──────────────────────────────────────────────────────────────

var (
	robotMu sync.RWMutex
	robotWS *websocket.Conn

	uiMu      sync.RWMutex
	uiClients = make(map[*websocket.Conn]struct{})
)

func broadcastUI(msg []byte) {
	uiMu.Lock()
	defer uiMu.Unlock()
	for c := range uiClients {
		if err := c.WriteMessage(websocket.TextMessage, msg); err != nil {
			c.Close()
			delete(uiClients, c)
		}
	}
}

func broadcastRobotStatus(connected bool) {
	type robotStatus struct {
		Type      string `json:"type"`
		Connected bool   `json:"connected"`
	}
	b, _ := json.Marshal(robotStatus{"robot_status", connected})
	broadcastUI(b)
}

func robotHandler(w http.ResponseWriter, r *http.Request) {
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	robotMu.Lock()
	if robotWS != nil {
		robotWS.Close()
	}
	robotWS = ws
	robotMu.Unlock()

	log.Println("Robot connected")
	broadcastRobotStatus(true)

	for {
		_, msg, err := ws.ReadMessage()
		if err != nil {
			break
		}
		broadcastUI(msg)
	}

	robotMu.Lock()
	if robotWS == ws {
		robotWS = nil
	}
	robotMu.Unlock()
	log.Println("Robot disconnected")
	broadcastRobotStatus(false)
}

func uiHandler(w http.ResponseWriter, r *http.Request) {
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	uiMu.Lock()
	uiClients[ws] = struct{}{}
	n := len(uiClients)
	uiMu.Unlock()

	// Send current robot status to new client
	robotMu.RLock()
	connected := robotWS != nil
	robotMu.RUnlock()
	type robotStatus struct {
		Type      string `json:"type"`
		Connected bool   `json:"connected"`
	}
	b, _ := json.Marshal(robotStatus{"robot_status", connected})
	ws.WriteMessage(websocket.TextMessage, b)
	log.Printf("UI client connected (%d total)", n)

	for {
		_, msg, err := ws.ReadMessage()
		if err != nil {
			break
		}
		robotMu.RLock()
		rws := robotWS
		robotMu.RUnlock()
		if rws != nil {
			rws.WriteMessage(websocket.TextMessage, msg)
		}
	}

	uiMu.Lock()
	delete(uiClients, ws)
	n = len(uiClients)
	uiMu.Unlock()
	log.Printf("UI client disconnected (%d remaining)", n)
}

// ── Camera broker ─────────────────────────────────────────────────────────────

const camFrameTimeout = 5 * time.Second

var (
	camMu            sync.RWMutex
	camWS            *websocket.Conn
	camIP            string
	camAlive         bool
	camStreamMu      sync.Mutex
	camStreamClients = make(map[*websocket.Conn]struct{})
)

func broadcastCamStatus(connected bool) {
	type camStatus struct {
		Type      string `json:"type"`
		Connected bool   `json:"connected"`
		IP        string `json:"ip,omitempty"`
	}
	camMu.RLock()
	ip := camIP
	camMu.RUnlock()
	b, _ := json.Marshal(camStatus{"cam_status", connected, ip})
	camStreamMu.Lock()
	defer camStreamMu.Unlock()
	for c := range camStreamClients {
		if err := c.WriteMessage(websocket.TextMessage, b); err != nil {
			c.Close()
			delete(camStreamClients, c)
		}
	}
}

func broadcastCamFrame(frame []byte, aruco []byte) {
	camStreamMu.Lock()
	defer camStreamMu.Unlock()
	for c := range camStreamClients {
		if err := c.WriteMessage(websocket.BinaryMessage, frame); err != nil {
			c.Close()
			delete(camStreamClients, c)
			continue
		}
		if err := c.WriteMessage(websocket.TextMessage, aruco); err != nil {
			c.Close()
			delete(camStreamClients, c)
		}
	}
}

func camWSHandler(w http.ResponseWriter, r *http.Request) {
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	camMu.Lock()
	if camWS != nil {
		camWS.Close()
	}
	camWS = ws
	camAlive = false
	camMu.Unlock()

	log.Println("Camera connected")

	for {
		ws.SetReadDeadline(time.Now().Add(camFrameTimeout))
		mt, msg, err := ws.ReadMessage()
		if err != nil {
			// Timeout or disconnect
			camMu.Lock()
			alive := camAlive
			camMu.Unlock()
			if alive {
				camMu.Lock()
				camAlive = false
				camMu.Unlock()
				log.Println("Camera frame timeout — declaring offline")
				broadcastCamStatus(false)
			}
			if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) ||
				websocket.IsUnexpectedCloseError(err) {
				break
			}
			// Timeout: reset deadline and continue waiting
			ws.SetReadDeadline(time.Time{})
			continue
		}

		if mt == websocket.TextMessage {
			// IP announcement from camera
			var data struct {
				IP string `json:"ip"`
			}
			if json.Unmarshal(msg, &data) == nil && data.IP != "" {
				camMu.Lock()
				camIP = data.IP
				camMu.Unlock()
				log.Printf("Camera IP: %s", data.IP)
			}
			broadcastCamStatus(true)
			continue
		}

		// Binary: JPEG frame
		camMu.Lock()
		wasAlive := camAlive
		camAlive = true
		camMu.Unlock()
		if !wasAlive {
			log.Println("Camera frames resumed — declaring online")
			broadcastCamStatus(true)
		}

		markers := DetectAruco(msg)
		type arucoMsg struct {
			Type    string       `json:"type"`
			Markers []MarkerInfo `json:"markers"`
		}
		arucoJSON, _ := json.Marshal(arucoMsg{"aruco_data", markers})
		broadcastCamFrame(msg, arucoJSON)
	}

	camMu.Lock()
	if camWS == ws {
		camWS = nil
		camIP = ""
		camAlive = false
	}
	camMu.Unlock()
	log.Println("Camera disconnected")
	broadcastCamStatus(false)
}

func camStreamHandler(w http.ResponseWriter, r *http.Request) {
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	// Send current camera status immediately
	camMu.RLock()
	connected := camAlive
	ip := camIP
	camMu.RUnlock()
	type camStatus struct {
		Type      string `json:"type"`
		Connected bool   `json:"connected"`
		IP        string `json:"ip,omitempty"`
	}
	b, _ := json.Marshal(camStatus{"cam_status", connected, ip})
	ws.WriteMessage(websocket.TextMessage, b)

	camStreamMu.Lock()
	camStreamClients[ws] = struct{}{}
	camStreamMu.Unlock()

	// Read until disconnect (client sends nothing, just drains)
	for {
		if _, _, err := ws.ReadMessage(); err != nil {
			break
		}
	}

	camStreamMu.Lock()
	delete(camStreamClients, ws)
	camStreamMu.Unlock()
}

// ── HTTP ──────────────────────────────────────────────────────────────────────

func main() {
	addr := flag.String("addr", ":8000", "listen address")
	frontendDir := flag.String("frontend", envOr("FRONTEND_DIR", "../frontend"), "path to frontend dir")
	flag.Parse()

	distDir := filepath.Join(*frontendDir, "dist")
	assetsDir := filepath.Join(distDir, "assets")

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"ok":true}`))
	})
	mux.HandleFunc("/robot", robotHandler)
	mux.HandleFunc("/ui", uiHandler)
	mux.HandleFunc("/cam/ws", camWSHandler)
	mux.HandleFunc("/cam/stream", camStreamHandler)

	if _, err := os.Stat(assetsDir); err == nil {
		mux.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir(assetsDir))))
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(distDir, "index.html"))
	})

	log.Printf("Listening on %s, frontend: %s", *addr, distDir)
	if err := http.ListenAndServe(*addr, mux); err != nil {
		log.Fatal(err)
	}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
