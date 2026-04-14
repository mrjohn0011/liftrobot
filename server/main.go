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

const (
	camFrameTimeout  = 5 * time.Second
	camWriteTimeout  = 2 * time.Second
	camClientBufSize = 1
)

// camFrame holds a decoded JPEG and its ArUco JSON payload.
type camFrame struct {
	jpeg  []byte
	aruco []byte
}

// camStreamClient is a fan-out recipient with its own send channel.
type camStreamClient struct {
	ws   *websocket.Conn
	send chan camFrame
}

// sendLoop runs in a dedicated goroutine per client. It pulls frames from the
// personal channel and writes them with a deadline, so a slow/hung client
// never blocks the broadcaster.
func (c *camStreamClient) sendLoop() {
	for f := range c.send {
		c.ws.SetWriteDeadline(time.Now().Add(camWriteTimeout))
		if err := c.ws.WriteMessage(websocket.BinaryMessage, f.jpeg); err != nil {
			break
		}
		c.ws.SetWriteDeadline(time.Now().Add(camWriteTimeout))
		if err := c.ws.WriteMessage(websocket.TextMessage, f.aruco); err != nil {
			break
		}
	}
	c.ws.Close()
}

var (
	camMu            sync.RWMutex
	camWS            *websocket.Conn
	camIP            string
	camAlive         bool
	camStreamMu      sync.Mutex
	camStreamClients = make(map[*websocket.Conn]*camStreamClient)

	// frameQueue decouples ArUco detection from the camera reader.
	// Buffer of 1: if detection is slow, the oldest unprocessed frame is
	// replaced by the newest one (drop-and-replace via non-blocking send).
	frameQueue = make(chan []byte, 1)
)

func init() {
	go frameProcessor()
}

// frameProcessor runs DetectAruco off the camera read goroutine so that
// detection latency never delays reading the next frame from the camera.
func frameProcessor() {
	type arucoMsg struct {
		Type    string       `json:"type"`
		Markers []MarkerInfo `json:"markers"`
	}
	for jpeg := range frameQueue {
		markers := DetectAruco(jpeg)
		arucoJSON, _ := json.Marshal(arucoMsg{"aruco_data", markers})
		broadcastCamFrame(camFrame{jpeg: jpeg, aruco: arucoJSON})
	}
}

// enqueueFrame puts a JPEG into frameQueue, replacing a stale frame if the
// processor has not caught up yet.
func enqueueFrame(jpeg []byte) {
	select {
	case frameQueue <- jpeg:
	default:
		// Drain the stale frame, then enqueue the fresh one.
		select {
		case <-frameQueue:
		default:
		}
		frameQueue <- jpeg
	}
}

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
	for _, c := range camStreamClients {
		c.ws.SetWriteDeadline(time.Now().Add(camWriteTimeout))
		if err := c.ws.WriteMessage(websocket.TextMessage, b); err != nil {
			c.ws.Close()
			close(c.send)
			delete(camStreamClients, c.ws)
		}
	}
}

func broadcastCamFrame(f camFrame) {
	camStreamMu.Lock()
	defer camStreamMu.Unlock()
	for ws, c := range camStreamClients {
		select {
		case c.send <- f:
		default:
			// Client send buffer full — drop this frame for that client.
			_ = ws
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
			camMu.Lock()
			alive := camAlive
			if alive {
				camAlive = false
			}
			camMu.Unlock()
			if alive {
				log.Println("Camera frame timeout — declaring offline")
				broadcastCamStatus(false)
			}
			if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) ||
				websocket.IsUnexpectedCloseError(err) {
				break
			}
			// Timeout: reset deadline and keep waiting
			ws.SetReadDeadline(time.Time{})
			continue
		}

		if mt == websocket.TextMessage {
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

		enqueueFrame(msg)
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

	// Send current camera status immediately before entering the map.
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
	ws.SetWriteDeadline(time.Now().Add(camWriteTimeout))
	ws.WriteMessage(websocket.TextMessage, b)
	ws.SetWriteDeadline(time.Time{})

	client := &camStreamClient{
		ws:   ws,
		send: make(chan camFrame, camClientBufSize),
	}
	go client.sendLoop()

	camStreamMu.Lock()
	camStreamClients[ws] = client
	camStreamMu.Unlock()

	// Drain incoming messages until the client disconnects.
	for {
		if _, _, err := ws.ReadMessage(); err != nil {
			break
		}
	}

	camStreamMu.Lock()
	delete(camStreamClients, ws)
	camStreamMu.Unlock()
	close(client.send) // signals sendLoop to exit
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
