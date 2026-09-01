// mock_robot connects to the broker as a robot client and simulates robot behavior.
// Mirrors web_server.h / motors.h / carriage.h logic.
//
// Usage: mock_robot [-host HOST] [-port PORT] [-interactive] [-servo-port PORT]
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"go.bug.st/serial"
)

// confirmable commands wait for a manual Enter keypress in -interactive mode
// instead of auto-returning to idle on a timer.
var confirmableCmds = map[string]bool{
	"forward":      true,
	"backward":     true,
	"left":         true,
	"right":        true,
	"carriage_up":  true,
	"carriage_down": true,
}

type state struct {
	mu              sync.Mutex
	Action          string `json:"action"`
	Speed           int    `json:"speed"`
	ServoAngle      int    `json:"servo_angle"`
	DistanceRightMM int    `json:"distance_right_mm"`
	DistanceLeftMM  int    `json:"distance_left_mm"`

	timer *time.Timer

	// cancel, if non-nil, aborts whatever pending completion (timer or
	// interactive confirmation) is currently in flight.
	cancel func()
	// gen is bumped every time a new action starts, so a stray Enter
	// press left over from a canceled confirmation is discarded when it
	// finally arrives.
	gen int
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
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
	s.gen++
}

func (s *state) scheduleTimeout(ms int, send func()) {
	s.cancelTimer()
	t := time.AfterFunc(time.Duration(ms)*time.Millisecond, func() {
		s.mu.Lock()
		s.Action = "idle"
		s.Speed = 0
		s.timer = nil
		s.cancel = nil
		s.mu.Unlock()
		log.Printf("[timeout] reset to idle after %d ms", ms)
		send()
	})
	s.timer = t
	s.cancel = func() { t.Stop() }
}

// awaitConfirm prints a prompt describing the pending action and blocks in a
// background goroutine until Enter is pressed on stdin, then resets to idle
// and pushes state. A stop command (via cancelTimer) bumps s.gen so the
// eventual Scan() result is discarded rather than acted on.
//
// Callers must already hold s.mu (this runs from applyCommand's startAction
// callback, invoked under the caller's lock) — it only touches state fields
// here synchronously, then unlocks before printing/blocking so the socket
// read loop isn't held up waiting on stdin.
func awaitConfirm(s *state, scanner *bufio.Scanner, prompt string, send func()) {
	myGen := s.gen
	s.cancel = func() { /* nothing to actively interrupt Scan(); gen bump on cancelTimer() handles it */ }

	fmt.Printf(">>> %s — press Enter when done...\n", prompt)

	go func() {
		ok := scanner.Scan()
		if !ok {
			// stdin closed/errored (e.g. not a real interactive terminal) —
			// this is not an operator confirmation, so don't resolve.
			log.Printf("[confirm] stdin closed while awaiting confirmation (err=%v); ignoring", scanner.Err())
			return
		}

		s.mu.Lock()
		if s.gen != myGen {
			// Superseded by a stop/new command; ignore this stray Enter.
			s.mu.Unlock()
			return
		}
		s.Action = "idle"
		s.Speed = 0
		s.cancel = nil
		s.mu.Unlock()

		log.Printf("[confirm] operator confirmed completion")
		send()
	}()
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
// startAction, if non-nil, is called instead of scheduleTimeout for the
// confirmable drive/carriage commands, so main() can route completion
// through either the timer path or the interactive-confirmation path.
func applyCommand(s *state, msg map[string]interface{}, sendState func(), startAction func(ms int)) (bool, string) {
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
		startAction(ms)
	case "backward":
		s.Action = "backward"
		s.Speed = int(jsonIntOr(msg, "speed", 40))
		startAction(ms)
	case "right":
		s.Action = "turning_right"
		s.Speed = int(jsonIntOr(msg, "speed", 40))
		startAction(ms)
	case "left":
		s.Action = "turning_left"
		s.Speed = int(jsonIntOr(msg, "speed", 40))
		startAction(ms)
	case "carriage_up":
		s.Action = "carriage_up"
		mm := clamp(int(jsonIntOr(msg, "mm", 200)), 1, 200)
		travel := mm * 25 * 700 * 2 / 1000
		startAction(travel)
	case "carriage_down":
		s.Action = "carriage_down"
		mm := clamp(int(jsonIntOr(msg, "mm", 10)), 1, 200)
		travel := mm * 25 * 700 * 2 / 1000
		startAction(travel)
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
	interactive := flag.Bool("interactive", false, "wait for manual Enter confirmation on drive/carriage commands instead of auto-idle timers")
	servoPort := flag.String("servo-port", "", "serial port of an Arduino Uno driving a real servo (e.g. /dev/tty.usbmodemXXXX); empty disables passthrough")
	flag.Parse()

	url := fmt.Sprintf("ws://%s:%d/robot", *host, *port)
	log.Printf("Connecting to %s ...", url)

	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		log.Fatal("dial:", err)
	}
	defer conn.Close()
	log.Println("Mock robot connected.")

	var servoConn serial.Port
	if *servoPort != "" {
		p, err := serial.Open(*servoPort, &serial.Mode{BaudRate: 9600})
		if err != nil {
			log.Printf("[warn] servo passthrough disabled, could not open %s: %v", *servoPort, err)
		} else {
			servoConn = p
			log.Printf("Servo passthrough connected on %s", *servoPort)
			// Arduino Uno resets when the serial port opens (DTR toggle);
			// give the sketch time to boot before sending anything.
			time.Sleep(2 * time.Second)
		}
	}

	scanner := bufio.NewScanner(os.Stdin)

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

		startAction := func(ms int) {
			if *interactive && confirmableCmds[cmd] {
				prompt := describeCmd(cmd, msg, ms)
				awaitConfirm(s, scanner, prompt, sendState)
				return
			}
			if ms > 0 {
				s.scheduleTimeout(ms, sendState)
			}
		}

		wantState, errMsg := applyCommand(s, msg, sendState, startAction)

		if cmd == "servo" && errMsg == "" && servoConn != nil {
			angle := s.ServoAngle
			if _, err := servoConn.Write([]byte(fmt.Sprintf("%d\n", angle))); err != nil {
				log.Printf("[warn] servo write failed: %v", err)
			}
		}
		s.mu.Unlock()

		if errMsg != "" {
			sendAck(false, map[string]interface{}{"error": errMsg})
		} else if wantState {
			sendState()
		}
	}
}

// describeCmd formats a human-readable summary of a pending confirmable
// command for the interactive console prompt.
func describeCmd(cmd string, msg map[string]interface{}, ms int) string {
	switch cmd {
	case "forward", "backward", "left", "right":
		speed := int(jsonIntOr(msg, "speed", 40))
		if ms > 0 {
			return fmt.Sprintf("ROBOT: %s speed=%d timeout=%dms", cmd, speed, ms)
		}
		return fmt.Sprintf("ROBOT: %s speed=%d (no timeout)", cmd, speed)
	case "carriage_up", "carriage_down":
		mm := int(jsonIntOr(msg, "mm", 0))
		return fmt.Sprintf("ROBOT: %s mm=%d", cmd, mm)
	default:
		return fmt.Sprintf("ROBOT: %s", cmd)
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
