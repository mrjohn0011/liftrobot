package broker

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeTimeout    = 2 * time.Second
	pingInterval    = 10 * time.Second
	pongTimeout     = 5 * time.Second
	uiSendBufSize   = 8
	robotSubBufSize = 8
)

// robotStatusMsg is sent to UI clients when the robot connects or disconnects.
type robotStatusMsg struct {
	Type      string `json:"type"`
	Connected bool   `json:"connected"`
}

// uiClient wraps a single browser WebSocket with a dedicated write channel,
// so broadcasts never race with the initial-status write in UIHandler.
type uiClient struct {
	conn *websocket.Conn
	send chan []byte
}

func newUIClient(conn *websocket.Conn) *uiClient {
	return &uiClient{conn: conn, send: make(chan []byte, uiSendBufSize)}
}

// writeLoop drains the send channel and writes messages to the WebSocket.
// Exits when the channel is closed or a write fails.
func (c *uiClient) writeLoop() {
	for msg := range c.send {
		c.conn.SetWriteDeadline(time.Now().Add(writeTimeout))
		if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
			break
		}
	}
	c.conn.Close()
}

// enqueue puts msg onto the send channel, dropping it silently if the buffer
// is full (a stale message is better than blocking the broadcaster).
func (c *uiClient) enqueue(msg []byte) {
	select {
	case c.send <- msg:
	default:
	}
}

// MessageSubscriber is a channel that receives raw JSON messages from the robot.
type MessageSubscriber chan []byte

// CommandRouter decides what to do with a UI message.
// Returning true means the message was handled and should NOT be forwarded to the robot.
type CommandRouter func(msg []byte) (handled bool)

// RobotBroker manages one robot connection and fans messages out to UI clients.
// It has no knowledge of scripts or video — callers wire those via SetCommandRouter.
type RobotBroker struct {
	robotConn    *websocket.Conn
	robotMu      sync.RWMutex
	robotWriteMu sync.Mutex // gorilla: only one concurrent writer per conn

	uiClients  map[*websocket.Conn]*uiClient
	scriptSubs map[MessageSubscriber]struct{}
	uiMu       sync.Mutex

	router   CommandRouter
	upgrader websocket.Upgrader
}

func NewRobotBroker() *RobotBroker {
	return &RobotBroker{
		uiClients:  make(map[*websocket.Conn]*uiClient),
		scriptSubs: make(map[MessageSubscriber]struct{}),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
	}
}

// SetCommandRouter installs a hook that is called for every message from a UI
// client before it is forwarded to the robot. If the hook returns true the
// message is considered handled and NOT forwarded.
func (b *RobotBroker) SetCommandRouter(fn CommandRouter) {
	b.router = fn
}

// SubscribeRobot returns a channel that receives every message the robot sends.
// Call UnsubscribeRobot when done to avoid a goroutine/channel leak.
func (b *RobotBroker) SubscribeRobot() MessageSubscriber {
	ch := make(MessageSubscriber, robotSubBufSize)
	b.uiMu.Lock()
	b.scriptSubs[ch] = struct{}{}
	b.uiMu.Unlock()
	return ch
}

// UnsubscribeRobot removes the subscriber and closes its channel.
func (b *RobotBroker) UnsubscribeRobot(ch MessageSubscriber) {
	b.uiMu.Lock()
	delete(b.scriptSubs, ch)
	b.uiMu.Unlock()
	close(ch)
}

// IsRobotConnected reports whether a robot WebSocket is currently registered.
func (b *RobotBroker) IsRobotConnected() bool {
	return b.getRobotConn() != nil
}

// SendToRobot writes msg to the robot if one is connected.
func (b *RobotBroker) SendToRobot(msg []byte) {
	conn := b.getRobotConn()
	if conn == nil {
		return
	}
	b.robotWriteMu.Lock()
	defer b.robotWriteMu.Unlock()
	conn.SetWriteDeadline(time.Now().Add(writeTimeout))
	if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
		log.Printf("broker: send to robot error: %v", err)
	}
}

// BroadcastUI sends msg to all connected UI clients and script subscribers.
func (b *RobotBroker) BroadcastUI(msg []byte) {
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

func (b *RobotBroker) broadcastRobotStatus(connected bool) {
	msg, _ := json.Marshal(robotStatusMsg{"robot_status", connected})
	b.BroadcastUI(msg)
}

func (b *RobotBroker) addUIClient(conn *websocket.Conn) (client *uiClient, robotConnected bool) {
	client = newUIClient(conn)

	b.uiMu.Lock()
	b.uiClients[conn] = client
	n := len(b.uiClients)
	b.uiMu.Unlock()

	b.robotMu.RLock()
	robotConnected = b.robotConn != nil
	b.robotMu.RUnlock()

	log.Printf("broker: UI client connected (%d total)", n)
	return client, robotConnected
}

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
	log.Printf("broker: UI client disconnected (%d remaining)", n)
}

func (b *RobotBroker) setRobotConn(conn *websocket.Conn) (old *websocket.Conn) {
	b.robotMu.Lock()
	old = b.robotConn
	b.robotConn = conn
	b.robotMu.Unlock()
	return old
}

func (b *RobotBroker) getRobotConn() *websocket.Conn {
	b.robotMu.RLock()
	defer b.robotMu.RUnlock()
	return b.robotConn
}

// RobotHandler is the HTTP handler for the robot WebSocket endpoint (/robot).
func (b *RobotBroker) RobotHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := b.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	if old := b.setRobotConn(conn); old != nil {
		old.Close()
	}
	log.Println("broker: robot connected")
	b.broadcastRobotStatus(true)

	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(pingInterval + pongTimeout))
		return nil
	})
	conn.SetReadDeadline(time.Now().Add(pingInterval + pongTimeout))

	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()
	go func() {
		for range ticker.C {
			b.robotWriteMu.Lock()
			conn.SetWriteDeadline(time.Now().Add(writeTimeout))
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
		b.BroadcastUI(msg)
	}

	// Clear the robot connection only if it is still ours.
	b.robotMu.Lock()
	if b.robotConn == conn {
		b.robotConn = nil
	}
	b.robotMu.Unlock()

	log.Println("broker: robot disconnected")
	b.broadcastRobotStatus(false)
}

// UIHandler is the HTTP handler for browser WebSocket connections (/ui).
func (b *RobotBroker) UIHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := b.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	client, robotConnected := b.addUIClient(conn)
	go client.writeLoop()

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

func (b *RobotBroker) handleUIMessage(msg []byte) {
	if b.router != nil && b.router(msg) {
		return
	}
	b.SendToRobot(msg)
}
