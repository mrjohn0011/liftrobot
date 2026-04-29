package script

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/mrjohn0011/liftrobot/cmd/server/vision"
)

// fakeDeps is a controllable ScriptDeps implementation for tests.
type fakeDeps struct {
	robotOnline  bool
	cameraOnline bool

	mu       sync.Mutex
	sentCmds []RobotCmd

	// onSendRobotCmd is called inside SendRobotCmd after recording (optional).
	onSendRobotCmd func(cmd RobotCmd)

	// robotMsgs feeds messages to WaitRobotStatus callers.
	robotMsgs chan []byte

	// frames feeds frames to WaitFrame callers.
	frames chan vision.Frame
}

func newFakeDeps() *fakeDeps {
	return &fakeDeps{
		robotOnline:  true,
		cameraOnline: true,
		robotMsgs:    make(chan []byte, 16),
		frames:       make(chan vision.Frame, 16),
	}
}

func (f *fakeDeps) IsRobotOnline() bool  { return f.robotOnline }
func (f *fakeDeps) IsCameraOnline() bool { return f.cameraOnline }

func (f *fakeDeps) SendRobotCmd(cmd RobotCmd) error {
	f.mu.Lock()
	f.sentCmds = append(f.sentCmds, cmd)
	hook := f.onSendRobotCmd
	f.mu.Unlock()
	if hook != nil {
		hook(cmd)
	}
	return nil
}

func (f *fakeDeps) WaitRobotStatus(ctx context.Context, matchFn func([]byte) bool) ([]byte, error) {
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case msg, ok := <-f.robotMsgs:
			if !ok {
				return nil, errors.New("robot subscriber channel closed")
			}
			if matchFn(msg) {
				return msg, nil
			}
		}
	}
}

func (f *fakeDeps) WaitFrame(ctx context.Context) (vision.Frame, error) {
	select {
	case <-ctx.Done():
		return vision.Frame{}, ctx.Err()
	case frame, ok := <-f.frames:
		if !ok {
			return vision.Frame{}, errors.New("frame subscriber channel closed")
		}
		return frame, nil
	}
}

// newRunnerWithDeps builds a Runner backed by fake deps.
func newRunnerWithDeps(d ScriptDeps) *Runner {
	ctx, cancel := context.WithCancel(context.Background())
	return &Runner{deps: d, ctx: ctx, cancel: cancel, onScriptChange: func(string) {}}
}

// runFindMarker runs FindMarkerScript synchronously using runner's context.
func runFindMarker(r *Runner, markerID int) error {
	params, _ := json.Marshal(findMarkerParams{MarkerID: markerID})
	r.mu.Lock()
	ctx := r.ctx
	r.mu.Unlock()
	return (&FindMarkerScript{}).Run(ctx, params, r.deps)
}

// dispatchFindMarker sends a find_marker command through Runner.Dispatch.
func dispatchFindMarker(r *Runner, markerID int) error {
	raw, _ := json.Marshal(map[string]any{
		"cmd": "script", "name": "find_marker", "marker_id": markerID,
	})
	return r.Dispatch(raw)
}

// --- Tests ---

// 1. Не выполняем скрипт, если камера оффлайн.
func TestRunner_Dispatch_RejectsWhenCameraOffline(t *testing.T) {
	d := newFakeDeps()
	d.cameraOnline = false
	r := newRunnerWithDeps(d)

	if err := dispatchFindMarker(r, 3); err == nil {
		t.Fatal("expected error when camera is offline, got nil")
	}
}

// 2. Не выполняем скрипт, если робот оффлайн.
func TestRunner_Dispatch_RejectsWhenRobotOffline(t *testing.T) {
	d := newFakeDeps()
	d.robotOnline = false
	r := newRunnerWithDeps(d)

	if err := dispatchFindMarker(r, 3); err == nil {
		t.Fatal("expected error when robot is offline, got nil")
	}
}

// 3. Команда stop с фронтенда полностью останавливает скрипт.
// Скрипт вызывает SendRobotCmd синхронно — хук немедленно отменяет runner ctx.
func TestRunner_StopAll_CancelsRunningScript(t *testing.T) {
	d := newFakeDeps()
	r := newRunnerWithDeps(d)

	stopped := make(chan struct{})
	var once sync.Once
	d.onSendRobotCmd = func(_ RobotCmd) {
		once.Do(func() {
			r.StopAll()
			close(stopped)
		})
	}

	errCh := make(chan error, 1)
	go func() { errCh <- runFindMarker(r, 3) }()

	select {
	case <-stopped:
	case <-time.After(time.Second):
		t.Fatal("StopAll was never triggered")
	}

	select {
	case err := <-errCh:
		if err == nil {
			t.Fatal("expected script to return an error after StopAll, got nil")
		}
	case <-time.After(time.Second):
		t.Fatal("script did not stop within 1s after StopAll")
	}
}

// 4. Потеря соединения с роботом во время выполнения скрипта останавливает его.
func TestRunner_RobotDisconnect_StopsScript(t *testing.T) {
	d := newFakeDeps()
	r := newRunnerWithDeps(d)
	close(d.robotMsgs)

	if err := runFindMarker(r, 3); err == nil {
		t.Fatal("expected error after robot disconnect, got nil")
	}
}

// 5. Потеря соединения с камерой во время WaitFrame останавливает скрипт.
// Одно idle-сообщение позволяет пройти WaitRobotStatus, затем frames закрыт.
func TestRunner_CameraDisconnect_DuringWaitFrame_StopsScript(t *testing.T) {
	d := newFakeDeps()
	r := newRunnerWithDeps(d)
	d.robotMsgs <- []byte(`{"action":"idle"}`)
	close(d.frames)

	if err := runFindMarker(r, 3); err == nil {
		t.Fatal("expected error after camera disconnect during WaitFrame, got nil")
	}
}
