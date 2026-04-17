package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// dialTestServer upgrades an httptest.Server URL to a WebSocket connection.
func dialTestServer(t *testing.T, srv *httptest.Server, path string) *websocket.Conn {
	t.Helper()
	url := "ws" + strings.TrimPrefix(srv.URL, "http") + path
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial %s: %v", url, err)
	}
	return conn
}

func TestRobotBroker_NewBrokerDefaults(t *testing.T) {
	b := NewRobotBroker()
	if b.uiClients == nil {
		t.Error("expected non-nil uiClients map")
	}
	if b.getRobotConn() != nil {
		t.Error("expected nil robotConn initially")
	}
}

func TestRobotBroker_BroadcastRobotStatus_Connected(t *testing.T) {
	b := NewRobotBroker()

	mux := http.NewServeMux()
	mux.HandleFunc("/ui", b.UIHandler)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	ui := dialTestServer(t, srv, "/ui")
	defer ui.Close()

	// Consume the initial status sent on connect.
	ui.SetReadDeadline(time.Now().Add(time.Second))
	_, raw, err := ui.ReadMessage()
	if err != nil {
		t.Fatalf("reading initial status: %v", err)
	}
	var initial robotStatusMsg
	if err := json.Unmarshal(raw, &initial); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if initial.Connected {
		t.Error("expected initial status connected=false (no robot yet)")
	}

	// Now broadcast a connected=true status.
	b.broadcastRobotStatus(true)

	ui.SetReadDeadline(time.Now().Add(time.Second))
	_, raw, err = ui.ReadMessage()
	if err != nil {
		t.Fatalf("reading broadcast: %v", err)
	}
	var msg robotStatusMsg
	if err := json.Unmarshal(raw, &msg); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if msg.Type != "robot_status" {
		t.Errorf("expected type=robot_status, got %q", msg.Type)
	}
	if !msg.Connected {
		t.Error("expected connected=true")
	}
}

func TestRobotBroker_UIHandler_ReceivesInitialRobotStatus(t *testing.T) {
	b := NewRobotBroker()

	// Simulate a robot already connected by setting a dummy conn pointer.
	// We use a separate httptest server just to get a valid *websocket.Conn.
	dummyMux := http.NewServeMux()
	dummyMux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
		conn, _ := upgrader.Upgrade(w, r, nil)
		// Hold the connection open so it stays valid.
		time.Sleep(200 * time.Millisecond)
		conn.Close()
	})
	dummySrv := httptest.NewServer(dummyMux)
	defer dummySrv.Close()

	dummyConn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(dummySrv.URL, "http")+"/ws", nil)
	if err != nil {
		t.Fatalf("dummy dial: %v", err)
	}
	defer dummyConn.Close()

	b.robotMu.Lock()
	b.robotConn = dummyConn
	b.robotMu.Unlock()

	mux := http.NewServeMux()
	mux.HandleFunc("/ui", b.UIHandler)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	ui := dialTestServer(t, srv, "/ui")
	defer ui.Close()

	ui.SetReadDeadline(time.Now().Add(time.Second))
	_, raw, err := ui.ReadMessage()
	if err != nil {
		t.Fatalf("reading initial status: %v", err)
	}
	var msg robotStatusMsg
	if err := json.Unmarshal(raw, &msg); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !msg.Connected {
		t.Error("expected initial status connected=true (robot is connected)")
	}
}

func TestRobotBroker_RobotHandler_BroadcastsToUI(t *testing.T) {
	b := NewRobotBroker()

	mux := http.NewServeMux()
	mux.HandleFunc("/robot", b.RobotHandler)
	mux.HandleFunc("/ui", b.UIHandler)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	ui := dialTestServer(t, srv, "/ui")
	defer ui.Close()

	// Drain initial robot_status (connected=false).
	ui.SetReadDeadline(time.Now().Add(time.Second))
	ui.ReadMessage()

	robot := dialTestServer(t, srv, "/robot")
	defer robot.Close()

	// UI should receive robot_status connected=true.
	ui.SetReadDeadline(time.Now().Add(time.Second))
	_, raw, err := ui.ReadMessage()
	if err != nil {
		t.Fatalf("reading robot-connect status: %v", err)
	}
	var status robotStatusMsg
	json.Unmarshal(raw, &status)
	if !status.Connected {
		t.Error("expected connected=true after robot connects")
	}

	// Robot sends a telemetry message; UI must receive it.
	payload := `{"type":"state","speed":50}`
	robot.WriteMessage(websocket.TextMessage, []byte(payload))

	ui.SetReadDeadline(time.Now().Add(time.Second))
	_, received, err := ui.ReadMessage()
	if err != nil {
		t.Fatalf("reading state from UI: %v", err)
	}
	if string(received) != payload {
		t.Errorf("expected %q, got %q", payload, received)
	}
}

func TestRobotBroker_UIHandler_ForwardsToRobot(t *testing.T) {
	b := NewRobotBroker()

	mux := http.NewServeMux()
	mux.HandleFunc("/robot", b.RobotHandler)
	mux.HandleFunc("/ui", b.UIHandler)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	robot := dialTestServer(t, srv, "/robot")
	defer robot.Close()

	ui := dialTestServer(t, srv, "/ui")
	defer ui.Close()

	// Drain initial statuses.
	ui.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	ui.ReadMessage() // initial robot_status=false or true
	ui.ReadMessage() // possible second status after robot connects (race)

	cmd := `{"cmd":"forward","speed":100}`
	ui.WriteMessage(websocket.TextMessage, []byte(cmd))

	robot.SetReadDeadline(time.Now().Add(time.Second))
	_, received, err := robot.ReadMessage()
	if err != nil {
		t.Fatalf("robot reading command: %v", err)
	}
	if string(received) != cmd {
		t.Errorf("expected %q, got %q", cmd, received)
	}
}

func TestRobotBroker_RobotHandler_DisconnectBroadcastsOffline(t *testing.T) {
	b := NewRobotBroker()

	mux := http.NewServeMux()
	mux.HandleFunc("/robot", b.RobotHandler)
	mux.HandleFunc("/ui", b.UIHandler)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	ui := dialTestServer(t, srv, "/ui")
	defer ui.Close()

	ui.SetReadDeadline(time.Now().Add(time.Second))
	ui.ReadMessage() // initial robot_status=false

	robot := dialTestServer(t, srv, "/robot")

	ui.SetReadDeadline(time.Now().Add(time.Second))
	_, raw, _ := ui.ReadMessage() // robot_status=true
	var on robotStatusMsg
	json.Unmarshal(raw, &on)
	if !on.Connected {
		t.Error("expected connected=true when robot connects")
	}

	// Disconnect the robot cleanly.
	robot.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
	robot.Close()

	ui.SetReadDeadline(time.Now().Add(time.Second))
	_, raw, err := ui.ReadMessage()
	if err != nil {
		t.Fatalf("reading disconnect status: %v", err)
	}
	var off robotStatusMsg
	json.Unmarshal(raw, &off)
	if off.Connected {
		t.Error("expected connected=false after robot disconnects")
	}
}

// broadcastUI must not race under concurrent sends and client removals.
func TestRobotBroker_BroadcastUI_Concurrent(t *testing.T) {
	b := NewRobotBroker()

	mux := http.NewServeMux()
	mux.HandleFunc("/ui", b.UIHandler)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	const numClients = 5
	clients := make([]*websocket.Conn, numClients)
	for i := range clients {
		clients[i] = dialTestServer(t, srv, "/ui")
		// Drain initial status.
		clients[i].SetReadDeadline(time.Now().Add(500 * time.Millisecond))
		clients[i].ReadMessage()
	}

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b.broadcastRobotStatus(true)
		}()
	}
	wg.Wait()

	for _, c := range clients {
		c.Close()
	}
}
