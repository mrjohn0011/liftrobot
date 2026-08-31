package script

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/mrjohn0011/liftrobot/cmd/server/broker"
	"github.com/mrjohn0011/liftrobot/cmd/server/video"
	"github.com/mrjohn0011/liftrobot/cmd/server/vision"
)

const scriptTimeout = 60 * time.Second

// ScriptDeps is the set of capabilities available to every script.
type ScriptDeps interface {
	IsRobotOnline() bool
	IsCameraOnline() bool
	SendRobotCmd(cmd RobotCmd) error
	WaitRobotStatus(ctx context.Context, matchFn func([]byte) bool) ([]byte, error)
	WaitFrame(ctx context.Context) (vision.Frame, error)
}

// Script is the interface every automation script must implement.
// params is the raw JSON payload from the incoming command message.
type Script interface {
	Run(ctx context.Context, params json.RawMessage, deps ScriptDeps) error
}

// registry maps script names to their implementations.
var registry = map[string]Script{
	"find_marker": &FindMarkerScript{},
	"grab":        &GrabScript{},
	"deliver":     &DeliverScript{},
}

// Runner dispatches script commands and manages their lifecycle.
type Runner struct {
	deps            ScriptDeps
	mu              sync.Mutex
	ctx             context.Context
	cancel          context.CancelFunc
	onScriptChange  func(name string) // called with "" when no script is running
}

func NewRunner(b *broker.RobotBroker, v *video.Server) *Runner {
	ctx, cancel := context.WithCancel(context.Background())
	r := &Runner{deps: deps{b: b, v: v}, ctx: ctx, cancel: cancel}
	r.onScriptChange = func(name string) {
		msg, _ := json.Marshal(struct {
			Type   string  `json:"type"`
			Script *string `json:"script"`
		}{"script_state", nullableString(name)})
		b.BroadcastUI(msg)
	}
	return r
}

func nullableString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// Dispatch parses a script command and launches the script in a goroutine.
// Returns an error immediately if the robot or camera is offline.
func (r *Runner) Dispatch(raw []byte) error {
	if !r.deps.IsRobotOnline() {
		return fmt.Errorf("script: robot is offline")
	}
	if !r.deps.IsCameraOnline() {
		return fmt.Errorf("script: camera is offline")
	}

	var envelope struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return fmt.Errorf("parse script cmd: %w", err)
	}
	if envelope.Name == "" {
		return fmt.Errorf("script command missing 'name' field")
	}
	script, ok := registry[envelope.Name]
	if !ok {
		return fmt.Errorf("unknown script: %q", envelope.Name)
	}

	r.mu.Lock()
	ctx := r.ctx
	r.mu.Unlock()

	go r.run(ctx, envelope.Name, script, json.RawMessage(raw))
	return nil
}

// StopAll cancels all running scripts and resets the context for future runs.
func (r *Runner) StopAll() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.cancel()
	r.ctx, r.cancel = context.WithCancel(context.Background())
	r.onScriptChange("")
}

func (r *Runner) run(ctx context.Context, name string, script Script, params json.RawMessage) {
	ctx, cancel := context.WithTimeout(ctx, scriptTimeout)
	defer cancel()

	r.onScriptChange(name)
	defer r.onScriptChange("")

	if err := script.Run(ctx, params, r.deps); err != nil {
		log.Printf("script %q finished with error: %v", name, err)
	} else {
		log.Printf("script %q finished successfully", name)
	}
}
