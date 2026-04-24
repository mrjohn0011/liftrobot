package script

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/esp32ota/backend/cmd/server/broker"
	"github.com/esp32ota/backend/cmd/server/video"
	"github.com/esp32ota/backend/cmd/server/vision"
)

const scriptTimeout = 60 * time.Second

// Deps is the set of capabilities available to every script.
type Deps struct {
	Broker *broker.RobotBroker
	Video  *video.Server
}

// SendRobotCmd marshals cmd to JSON and forwards it to the robot.
func (d Deps) SendRobotCmd(cmd any) error {
	msg, err := json.Marshal(cmd)
	if err != nil {
		return fmt.Errorf("marshal robot cmd: %w", err)
	}
	d.Broker.SendToRobot(msg)
	return nil
}

// WaitRobotStatus blocks until a robot message satisfies matchFn or ctx is done.
func (d Deps) WaitRobotStatus(ctx context.Context, matchFn func([]byte) bool) ([]byte, error) {
	ch := d.Broker.SubscribeRobot()
	defer d.Broker.UnsubscribeRobot(ch)

	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case msg, ok := <-ch:
			if !ok {
				return nil, fmt.Errorf("robot subscriber channel closed")
			}
			if matchFn(msg) {
				return msg, nil
			}
		}
	}
}

// WaitFrame blocks until the next camera frame arrives or ctx is done.
func (d Deps) WaitFrame(ctx context.Context) (vision.Frame, error) {
	ch := d.Video.SubscribeFrames()
	defer d.Video.UnsubscribeFrames(ch)

	select {
	case <-ctx.Done():
		return vision.Frame{}, ctx.Err()
	case frame, ok := <-ch:
		if !ok {
			return vision.Frame{}, fmt.Errorf("frame subscriber channel closed")
		}
		return frame, nil
	}
}

// Script is the interface every automation script must implement.
type Script interface {
	Run(ctx context.Context, cmd Cmd, deps Deps) error
}

// Cmd carries the parsed script name and the original raw JSON payload.
type Cmd struct {
	Name      string
	RawParams json.RawMessage
}

func parseCmd(raw []byte) (Cmd, error) {
	var envelope struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return Cmd{}, fmt.Errorf("parse script cmd: %w", err)
	}
	if envelope.Name == "" {
		return Cmd{}, fmt.Errorf("script command missing 'name' field")
	}
	return Cmd{Name: envelope.Name, RawParams: json.RawMessage(raw)}, nil
}

// registry maps script names to their implementations.
var registry = map[string]Script{
	"find_marker": &FindMarkerScript{},
}

// Runner dispatches script commands and manages their lifecycle.
type Runner struct {
	deps   Deps
	mu     sync.Mutex
	ctx    context.Context
	cancel context.CancelFunc
}

func NewRunner(b *broker.RobotBroker, v *video.Server) *Runner {
	ctx, cancel := context.WithCancel(context.Background())
	return &Runner{
		deps:   Deps{Broker: b, Video: v},
		ctx:    ctx,
		cancel: cancel,
	}
}

// Dispatch parses a script command and launches the script in a goroutine.
func (r *Runner) Dispatch(raw []byte) error {
	cmd, err := parseCmd(raw)
	if err != nil {
		return err
	}
	script, ok := registry[cmd.Name]
	if !ok {
		return fmt.Errorf("unknown script: %q", cmd.Name)
	}

	r.mu.Lock()
	ctx := r.ctx
	r.mu.Unlock()

	go r.run(ctx, script, cmd)
	return nil
}

// StopAll cancels all running scripts and resets the context for future runs.
func (r *Runner) StopAll() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.cancel()
	r.ctx, r.cancel = context.WithCancel(context.Background())
}

func (r *Runner) run(ctx context.Context, script Script, cmd Cmd) {
	ctx, cancel := context.WithTimeout(ctx, scriptTimeout)
	defer cancel()

	if err := script.Run(ctx, cmd, r.deps); err != nil {
		log.Printf("script %q finished with error: %v", cmd.Name, err)
	} else {
		log.Printf("script %q finished successfully", cmd.Name)
	}
}
