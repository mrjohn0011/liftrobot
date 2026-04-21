package main

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

const scriptTimeout = 60 * time.Second

type ScriptRunner struct {
	deps ScriptDeps

	mu     sync.Mutex
	ctx    context.Context
	cancel context.CancelFunc
}

func NewScriptRunner(broker *RobotBroker, video *VideoServer) *ScriptRunner {
	ctx, cancel := context.WithCancel(context.Background())
	return &ScriptRunner{
		deps:   ScriptDeps{Broker: broker, Video: video},
		ctx:    ctx,
		cancel: cancel,
	}
}

// Dispatch parses a script command and launches the script in a goroutine.
// Returns immediately; the script runs in the background.
func (r *ScriptRunner) Dispatch(raw []byte) error {
	cmd, err := parseScriptCmd(raw)
	if err != nil {
		return err
	}

	script, ok := scriptRegistry[cmd.Name]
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
func (r *ScriptRunner) StopAll() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.cancel()
	r.ctx, r.cancel = context.WithCancel(context.Background())
}

func (r *ScriptRunner) run(ctx context.Context, script Script, cmd ScriptCmd) {
	ctx, cancel := context.WithTimeout(ctx, scriptTimeout)
	defer cancel()

	if err := script.Run(ctx, cmd, r.deps); err != nil {
		fmt.Printf("Script %q finished with error: %v\n", cmd.Name, err)
	} else {
		fmt.Printf("Script %q finished successfully\n", cmd.Name)
	}
}

// — Helper methods available to scripts via ScriptDeps —

// SendRobotCmd serialises cmd to JSON and forwards it to the robot.
func (deps ScriptDeps) SendRobotCmd(cmd any) error {
	msg, err := json.Marshal(cmd)
	if err != nil {
		return fmt.Errorf("marshal robot cmd: %w", err)
	}
	deps.Broker.forwardToRobot(msg)
	return nil
}

// WaitRobotStatus blocks until a robot message satisfies matchFn or ctx is done.
func (deps ScriptDeps) WaitRobotStatus(ctx context.Context, matchFn func(msg []byte) bool) ([]byte, error) {
	ch := deps.Broker.subscribeRobot()
	defer deps.Broker.unsubscribeRobot(ch)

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

// WaitFrameMessage blocks until the next camera frame arrives or ctx is done.
func (deps ScriptDeps) WaitFrameMessage(ctx context.Context) (FrameMessage, error) {
	ch := deps.Video.subscribeFrames()
	defer deps.Video.unsubscribeFrames(ch)

	select {
	case <-ctx.Done():
		return FrameMessage{}, ctx.Err()
	case frame, ok := <-ch:
		if !ok {
			return FrameMessage{}, fmt.Errorf("frame subscriber channel closed")
		}
		return frame, nil
	}
}
