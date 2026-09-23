package video

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
	"github.com/mrjohn0011/liftrobot/cmd/server/dlog"
	"github.com/mrjohn0011/liftrobot/cmd/server/vision"
)

const (
	cameraReadTimeout   = 15 * time.Second
	viewerWriteTimeout  = 2 * time.Second
	telemetryInterval   = 5 * time.Second
)

// FrameSubscriber is a channel that receives frames from the video server.
type FrameSubscriber chan vision.Frame

// Server manages one camera connection and fans frames out to browser viewers.
type Server struct {
	viewers    map[*websocket.Conn]*Viewer
	camera     *Camera
	scriptSubs map[FrameSubscriber]struct{}
	mu         sync.RWMutex
	upgrader   websocket.Upgrader
}

func NewServer() *Server {
	return &Server{
		viewers:    make(map[*websocket.Conn]*Viewer),
		scriptSubs: make(map[FrameSubscriber]struct{}),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
	}
}

// IsCameraConnected reports whether a camera WebSocket is currently registered.
func (s *Server) IsCameraConnected() bool {
	c := s.getCamera()
	return c != nil && c.IsOnline()
}

func (s *Server) getCamera() *Camera {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.camera
}

func (s *Server) addViewer(conn *websocket.Conn) *Viewer {
	v := newViewer()

	s.mu.Lock()
	s.viewers[conn] = v
	cam := s.camera
	s.mu.Unlock()

	log.Println("Viewer connected")
	if cam != nil {
		snap := newTelemetrySnapshot()
		cam.collectTelemetry(snap)
		_ = v.SendTelemetry(snap)
	}
	return v
}

func (s *Server) removeViewer(conn *websocket.Conn) {
	s.mu.Lock()
	delete(s.viewers, conn)
	s.mu.Unlock()
}

// SubscribeFrames returns a channel that receives every broadcast frame.
// Call UnsubscribeFrames when done.
func (s *Server) SubscribeFrames() FrameSubscriber {
	ch := make(FrameSubscriber, 1)
	s.mu.Lock()
	s.scriptSubs[ch] = struct{}{}
	s.mu.Unlock()
	return ch
}

// UnsubscribeFrames removes the subscriber and closes its channel.
func (s *Server) UnsubscribeFrames(ch FrameSubscriber) {
	s.mu.Lock()
	delete(s.scriptSubs, ch)
	s.mu.Unlock()
	close(ch)
}

// Broadcast sends a frame to all viewers and script subscribers.
// Viewers with a full buffer have their oldest frame dropped (backpressure).
func (s *Server) Broadcast(frame vision.Frame) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, v := range s.viewers {
		select {
		case v.Frames <- frame:
			atomic.AddInt64(&v.tData.frameCount, 1)
		default:
			// Drop oldest frame, try again.
			select {
			case <-v.Frames:
				atomic.AddInt64(&v.tData.dropFrameCount, 1)
			default:
			}
			select {
			case v.Frames <- frame:
				atomic.AddInt64(&v.tData.frameCount, 1)
			default:
				atomic.AddInt64(&v.tData.dropFrameCount, 1)
			}
		}
	}

	for ch := range s.scriptSubs {
		select {
		case ch <- frame:
		default:
		}
	}
}

// BroadcastTelemetry collects and sends a telemetry snapshot to all viewers.
// If shouldClear is true, counters are reset after the snapshot is taken.
func (s *Server) BroadcastTelemetry(shouldClear bool) {
	snap := newTelemetrySnapshot()
	cam := s.getCamera()
	if cam != nil {
		cam.collectTelemetry(snap)
		if shouldClear {
			cam.TData.Clear()
		}
	}

	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, v := range s.viewers {
		_ = v.SendTelemetry(snap)
		if shouldClear {
			v.tData.Clear()
		}
	}
}

// StartTelemetryWorker launches a background goroutine that broadcasts
// telemetry every telemetryInterval and resets counters.
func (s *Server) StartTelemetryWorker() {
	go func() {
		ticker := time.NewTicker(telemetryInterval)
		defer ticker.Stop()
		for range ticker.C {
			s.BroadcastTelemetry(true)
		}
	}()
}

// CameraHandler is the HTTP handler for the camera WebSocket endpoint (/cam/ws).
func (s *Server) CameraHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	log.Println("Camera connected")
	s.mu.Lock()
	if s.camera == nil {
		s.camera = NewCamera()
	}
	s.mu.Unlock()
	s.camera.Set(true, "")
	s.BroadcastTelemetry(false)

	rawFrames := make(chan []byte, 1)
	defer close(rawFrames)

	go func() {
		for frame := range rawFrames {
			dlog.Debugf("camera-detect", "received frame: %d bytes", len(frame))
			markers := vision.DetectMarkers(frame)
			dlog.Debugf("camera-detect", "frame produced %d marker(s)", len(markers))
			s.Broadcast(vision.Frame{Image: frame, Markers: markers})
		}
	}()

	for {
		conn.SetReadDeadline(time.Now().Add(cameraReadTimeout))
		msgType, data, err := conn.ReadMessage()
		if err != nil {
			break
		}

		switch msgType {
		case websocket.TextMessage:
			s.handleCameraStatus(data)
		case websocket.BinaryMessage:
			s.handleCameraFrame(data, rawFrames)
		}
	}

	log.Println("Camera disconnected")
	if cam := s.getCamera(); cam != nil {
		cam.Set(false, "")
		cam.TData.Clear()
	}
	s.BroadcastTelemetry(true)
}

func (s *Server) handleCameraStatus(data []byte) {
	log.Printf("Camera status: %s", data)
	var status struct {
		Ip string `json:"ip"`
	}
	if err := json.Unmarshal(data, &status); err != nil {
		log.Println("Camera: status decode error:", err)
		return
	}
	s.camera.Set(true, status.Ip)
	s.BroadcastTelemetry(false)
}

func (s *Server) handleCameraFrame(data []byte, rawFrames chan<- []byte) {
	cam := s.getCamera()
	if cam == nil {
		return
	}
	atomic.AddInt64(&cam.TData.frameCount, 1)
	select {
	case rawFrames <- data:
	default: // Drop frame if detector is still busy.
	}
}

// ViewerHandler is the HTTP handler for the browser stream endpoint (/cam/stream).
func (s *Server) ViewerHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	viewer := s.addViewer(conn)
	go viewer.writeLoop(conn)

	// Read and discard inbound messages (viewers are receive-only).
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			break
		}
	}

	s.removeViewer(conn)
	close(viewer.Frames)
	close(viewer.Telemetry)
	log.Println("Viewer disconnected")
}

// writeLoop fans frames and telemetry out to a single viewer connection.
func (v *Viewer) writeLoop(conn *websocket.Conn) {
	for {
		select {
		case data, ok := <-v.Telemetry:
			if !ok {
				return
			}
			conn.SetWriteDeadline(time.Now().Add(viewerWriteTimeout))
			if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
				return
			}

		case frame, ok := <-v.Frames:
			if !ok {
				return
			}
			conn.SetWriteDeadline(time.Now().Add(viewerWriteTimeout))
			if err := conn.WriteMessage(websocket.BinaryMessage, frame.Image); err != nil {
				return
			}
			if meta, err := json.Marshal(frame); err == nil {
				conn.SetWriteDeadline(time.Now().Add(viewerWriteTimeout))
				if err := conn.WriteMessage(websocket.TextMessage, meta); err != nil {
					return
				}
			}
		}
	}
}
