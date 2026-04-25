// mock_robot connects to the broker as a robot client and simulates robot behavior.
// Mirrors web_server.h / motors.h / carriage.h logic.
//
// Usage: mock_robot [-host HOST] [-port PORT]
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type state struct {
	mu             sync.Mutex
	Action         string  `json:"action"`
	Speed          int     `json:"speed"`
	ServoAngle     int     `json:"servo_angle"`
	DistanceRightMM int    `json:"distance_right_mm"`
	DistanceLeftMM  int    `json:"distance_left_mm"`
	timer          *time.Timer
}

func newState() *state {
	return &state{
		Action:          "idle",
		Speed:           0,
		ServoAngle:      90,
		DistanceRightMM: 500,
		DistanceLeftMM:  500,
	}
}

func (s *state) isIdle() bool {
	return s.Action == "idle"
}

func (s *state) cancelTimer() {
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
}

func (s *state) scheduleTimeout(ms int, send func()) {
	s.cancelTimer()
	s.timer = time.AfterFunc(time.Duration(ms)*time.Millisecond, func() {
		s.mu.Lock()
		s.Action = "idle"
		s.Speed = 0
		s.timer = nil
		s.mu.Unlock()
		log.Printf("[timeout] reset to idle after %d ms", ms)
		send()
	})
}

func (s *state) snapshot() map[string]interface{} {
	return map[string]interface{}{
		"type":              "state",
		"action":            s.Action,
		"speed":             s.Speed,
		"servo_angle":       s.ServoAngle,
		"distance_right_mm": s.DistanceRightMM,
		"distance_left_mm":  s.DistanceLeftMM,
	}
}

// applyCommand processes a command and returns (sendState bool, errMsg string).
func applyCommand(s *state, msg map[string]interface{}, sendState func()) (bool, string) {
	cmd, _ := msg["cmd"].(string)
	ms := int(jsonInt(msg, "timeout"))

	switch cmd {
	case "get_state":
		return true, ""

	case "stop":
		s.cancelTimer()
		if s.isIdle() {
			return false, "Already stopped"
		}
		s.Action = "idle"
		s.Speed = 0
		return true, ""

	case "save_config":
		log.Printf("[config] ssid=%v srv_domain=%v", msg["ssid"], msg["srv_domain"])
		return false, "" // send ack ok=true directly

	default:
		if !s.isIdle() {
			return false, "Robot is busy"
		}
	}

	switch cmd {
	case "forward":
		s.Action = "forward"
		s.Speed = int(jsonIntOr(msg, "speed", 40))
		if ms > 0 {
			s.scheduleTimeout(ms, sendState)
		}
	case "backward":
		s.Action = "backward"
		s.Speed = int(jsonIntOr(msg, "speed", 40))
		if ms > 0 {
			s.scheduleTimeout(ms, sendState)
		}
	case "right":
		s.Action = "turning_right"
		s.Speed = int(jsonIntOr(msg, "speed", 40))
		if ms > 0 {
			s.scheduleTimeout(ms, sendState)
		}
	case "left":
		s.Action = "turning_left"
		s.Speed = int(jsonIntOr(msg, "speed", 40))
		if ms > 0 {
			s.scheduleTimeout(ms, sendState)
		}
	case "carriage_up":
		s.Action = "carriage_up"
		mm := clamp(int(jsonIntOr(msg, "mm", 200)), 1, 200)
		travel := mm * 25 * 700 * 2 / 1000
		s.scheduleTimeout(travel, sendState)
	case "carriage_down":
		s.Action = "carriage_down"
		mm := clamp(int(jsonIntOr(msg, "mm", 10)), 1, 200)
		travel := mm * 25 * 700 * 2 / 1000
		s.scheduleTimeout(travel, sendState)
	case "servo":
		angleVal, ok := msg["angle"]
		if !ok {
			return false, "Missing angle"
		}
		s.ServoAngle = clamp(int(toFloat64(angleVal)), 0, 180)
		s.Action = "servo"
		s.scheduleTimeout(10000, sendState)
	default:
		return false, fmt.Sprintf("Unknown command: %s", cmd)
	}
	return true, ""
}

func main() {
	host := flag.String("host", "localhost", "server host")
	port := flag.Int("port", 8000, "server port")
	flag.Parse()

	url := fmt.Sprintf("ws://%s:%d/robot", *host, *port)
	log.Printf("Connecting to %s ...", url)

	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		log.Fatal("dial:", err)
	}
	defer conn.Close()
	log.Println("Mock robot connected.")

	s := newState()

	sendState := func() {
		s.mu.Lock()
		payload, _ := json.Marshal(s.snapshot())
		s.mu.Unlock()
		if err := conn.WriteMessage(websocket.TextMessage, payload); err != nil {
			log.Println("write state:", err)
		}
		log.Printf("[state] %s", payload)
	}

	sendAck := func(ok bool, extra map[string]interface{}) {
		m := map[string]interface{}{"type": "ack", "ok": ok}
		for k, v := range extra {
			m[k] = v
		}
		b, _ := json.Marshal(m)
		conn.WriteMessage(websocket.TextMessage, b)
	}

	for {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			log.Println("read:", err)
			return
		}

		var msg map[string]interface{}
		if err := json.Unmarshal(raw, &msg); err != nil {
			log.Printf("[warn] invalid JSON: %s", raw)
			continue
		}
		log.Printf("[cmd] %s", raw)

		cmd, _ := msg["cmd"].(string)

		s.mu.Lock()
		if cmd == "save_config" {
			s.mu.Unlock()
			sendAck(true, nil)
			continue
		}
		wantState, errMsg := applyCommand(s, msg, sendState)
		s.mu.Unlock()

		if errMsg != "" {
			sendAck(false, map[string]interface{}{"error": errMsg})
		} else if wantState {
			sendState()
		}
	}
}

// ── helpers ───────────────────────────────────────────────────────────────────

func jsonInt(m map[string]interface{}, k string) float64 {
	v, _ := m[k]
	return toFloat64(v)
}

func jsonIntOr(m map[string]interface{}, k string, def float64) float64 {
	if v, ok := m[k]; ok {
		return toFloat64(v)
	}
	return def
}

func toFloat64(v interface{}) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case float32:
		return float64(x)
	case int:
		return float64(x)
	}
	return 0
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
