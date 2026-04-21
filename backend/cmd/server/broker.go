package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	brokerWriteTimeout  = 2 * time.Second
	uiClientChanBufSize = 8
	robotPingInterval   = 10 * time.Second
	robotPongTimeout    = 5 * time.Second
)

// robotStatusMsg is sent to UI clients when the robot connects or disconnects.
type robotStatusMsg struct {
	Type      string `json:"type"`
	Connected bool   `json:"connected"`
}

// uiClient wraps a single browser WebSocket connection with a dedicated write
// channel, so broadcasts never race with the initial-status write in UIHandler.
type uiClient struct {
	conn *websocket.Conn
	send chan []byte // serialized JSON messages; closed on disconnect
}

type robotSubscriber chan []byte

func newUIClient(conn *websocket.Conn) *uiClient {
	return &uiClient{
		conn: conn,
		send: make(chan []byte, uiClientChanBufSize),
	}
}

// writeLoop drains the send channel and writes each message to the WebSocket.
// It exits when the channel is closed or a write fails.
func (c *uiClient) writeLoop() {
	for msg := range c.send {
		c.conn.SetWriteDeadline(time.Now().Add(brokerWriteTimeout))
		if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
			break
		}
	}
	c.conn.Close()
}

// enqueue puts msg onto the send channel, dropping it if the buffer is full
// (a stale message is better than blocking the broadcaster).
func (c *uiClient) enqueue(msg []byte) {
	select {
	case c.send <- msg:
	default:
	}
}

// RobotBroker manages one robot connection and fan-out to UI clients.
type RobotBroker struct {
	robotConn    *websocket.Conn
	robotMu      sync.RWMutex
	robotWriteMu sync.Mutex // gorilla: only one concurrent writer per conn

	uiClients map[*websocket.Conn]*uiClient
	uiMu      sync.Mutex

	scriptSubs map[robotSubscriber]struct{}
	scripts *ScriptRunner

	upgrader websocket.Upgrader
}

func NewRobotBroker() *RobotBroker {
	return &RobotBroker{
		uiClients:  make(map[*websocket.Conn]*uiClient),
		scriptSubs: make(map[robotSubscriber]struct{}),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
	}
}

// Register a channel for messages from the robot
func (b *RobotBroker) subscribeRobot() robotSubscriber {
	ch := make(robotSubscriber, 8)
	b.uiMu.Lock()
	b.scriptSubs[ch] = struct{}{}
	b.uiMu.Unlock()
	return ch
}

// Unregister a robot subscriber
func (b *RobotBroker) unsubscribeRobot(ch robotSubscriber) {
	b.uiMu.Lock()
	delete(b.scriptSubs, ch)
	b.uiMu.Unlock()
	close(ch)
}

// Connects a script runner to the broker (used in main)
func (b *RobotBroker) SetScriptRunner(runner *ScriptRunner) {
	b.scripts = runner
}

// Command router. Scripts to handlers, Commands to robot
func (b *RobotBroker) handleUIMessage(msg []byte) {
	var envelope struct {
		Cmd string `json:"cmd"`
	}
	if err := json.Unmarshal(msg, &envelope); err != nil {
		fmt.Printf("UIHandler: failed to parse message: %v\n", err)
		return
	}

	if envelope.Cmd == "script" {
		if b.scripts == nil {
			fmt.Println("UIHandler: script command received but ScriptRunner is not configured")
			return
		}
		if err := b.scripts.Dispatch(msg); err != nil {
			fmt.Printf("UIHandler: script dispatch error: %v\n", err)
		}
		return
	}

	if envelope.Cmd == "stop" && b.scripts != nil {
		b.scripts.StopAll()
	}

	b.forwardToRobot(msg)
}

// broadcastUI sends msg to all connected UI clients and script subscribers.
func (b *RobotBroker) broadcastUI(msg []byte) {
	b.uiMu.Lock()
	defer b.uiMu.Unlock()
	for _, c := range b.uiClients {
		c.enqueue(msg)
	}
	for ch := range b.scriptSubs {
		select {
		case ch <- msg:
		default:
		}
	}
}

// broadcastRobotStatus sends a robot_status message to all UI clients.
func (b *RobotBroker) broadcastRobotStatus(connected bool) {
	msg, _ := json.Marshal(robotStatusMsg{"robot_status", connected})
	b.broadcastUI(msg)
}

// addUIClient registers a new UI client and returns the current robot status.
func (b *RobotBroker) addUIClient(conn *websocket.Conn) (client *uiClient, robotConnected bool) {
	client = newUIClient(conn)

	b.uiMu.Lock()
	b.uiClients[conn] = client
	n := len(b.uiClients)
	b.uiMu.Unlock()

	b.robotMu.RLock()
	robotConnected = b.robotConn != nil
	b.robotMu.RUnlock()

	fmt.Printf("UI client connected (%d total)\n", n)
	return client, robotConnected
}

// removeUIClient unregisters a UI client and closes its send channel.
func (b *RobotBroker) removeUIClient(conn *websocket.Conn) {
	b.uiMu.Lock()
	client, ok := b.uiClients[conn]
	if ok {
		delete(b.uiClients, conn)
	}
	n := len(b.uiClients)
	b.uiMu.Unlock()

	if ok {
		close(client.send)
	}
	fmt.Printf("UI client disconnected (%d remaining)\n", n)
}

// setRobotConn atomically replaces the active robot connection.
// Returns the previous connection (may be nil).
func (b *RobotBroker) setRobotConn(conn *websocket.Conn) (old *websocket.Conn) {
	b.robotMu.Lock()
	old = b.robotConn
	b.robotConn = conn
	b.robotMu.Unlock()
	return old
}

// getRobotConn returns the current robot connection (may be nil).
func (b *RobotBroker) getRobotConn() *websocket.Conn {
	b.robotMu.RLock()
	defer b.robotMu.RUnlock()
	return b.robotConn
}

// forwardToRobot sends msg to the robot if one is connected.
func (b *RobotBroker) forwardToRobot(msg []byte) {
	conn := b.getRobotConn()
	if conn == nil {
		return
	}
	b.robotWriteMu.Lock()
	defer b.robotWriteMu.Unlock()
	conn.SetWriteDeadline(time.Now().Add(brokerWriteTimeout))
	if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
		fmt.Printf("Forward to robot error: %v\n", err)
	}
}

// RobotHandler handles the WebSocket connection from the physical robot at /robot.
func (b *RobotBroker) RobotHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := b.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	if old := b.setRobotConn(conn); old != nil {
		old.Close()
	}
	fmt.Println("Robot connected")
	b.broadcastRobotStatus(true)

	// Expect a pong within robotPongTimeout after each ping.
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(robotPingInterval + robotPongTimeout))
		return nil
	})
	conn.SetReadDeadline(time.Now().Add(robotPingInterval + robotPongTimeout))

	// Send pings on a ticker so we detect a dead connection quickly.
	ticker := time.NewTicker(robotPingInterval)
	defer ticker.Stop()
	go func() {
		for range ticker.C {
			b.robotWriteMu.Lock()
			conn.SetWriteDeadline(time.Now().Add(brokerWriteTimeout))
			err := conn.WriteMessage(websocket.PingMessage, nil)
			b.robotWriteMu.Unlock()
			if err != nil {
				conn.Close()
				return
			}
		}
	}()

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			break
		}
		b.broadcastUI(msg)
	}

	// Clear the robot connection only if it is still ours (not replaced by a new one).
	b.robotMu.Lock()
	if b.robotConn == conn {
		b.robotConn = nil
	}
	b.robotMu.Unlock()

	fmt.Println("Robot disconnected")
	b.broadcastRobotStatus(false)
}

// UIHandler handles a WebSocket connection from a browser client at /ui.
func (b *RobotBroker) UIHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := b.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	client, robotConnected := b.addUIClient(conn)
	go client.writeLoop()

	// Send current robot status to the newly connected client.
	initialStatus, _ := json.Marshal(robotStatusMsg{"robot_status", robotConnected})
	client.enqueue(initialStatus)

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			break
		}
		b.handleUIMessage(msg)
	}

	b.removeUIClient(conn)
}
