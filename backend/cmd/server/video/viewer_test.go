package video

import (
	"encoding/json"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mrjohn0011/liftrobot/cmd/server/vision"
)

func TestViewer_SendTelemetry_EnqueuesJSON(t *testing.T) {
	v := newViewer()
	snap := newTelemetrySnapshot()
	snap.CameraOnline = true
	snap.CameraFps = 30

	if err := v.SendTelemetry(snap); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	select {
	case data := <-v.Telemetry:
		var got TelemetrySnapshot
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatalf("invalid JSON: %v", err)
		}
		if !got.CameraOnline {
			t.Error("expected CameraOnline=true in JSON")
		}
		if got.CameraFps != 30 {
			t.Errorf("expected CameraFps=30, got %d", got.CameraFps)
		}
	default:
		t.Error("expected message in telemetry channel")
	}
}

func TestViewer_SendTelemetry_NonBlocking(t *testing.T) {
	v := newViewer()
	snap := newTelemetrySnapshot()

	_ = v.SendTelemetry(snap) // fill the channel (capacity 1)
	done := make(chan struct{})
	go func() {
		_ = v.SendTelemetry(snap)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Millisecond):
		t.Error("SendTelemetry blocked on full channel")
	}
}

func TestViewer_CollectTelemetry(t *testing.T) {
	base := time.Date(2022, 5, 1, 12, 0, 0, 0, time.UTC)
	v := newViewer()
	v.tData.Clock = mockClock{now: base}
	atomic.StoreInt64(&v.tData.startTime, base.Add(-4*time.Second).UnixNano())
	atomic.StoreInt64(&v.tData.frameCount, 40)
	atomic.StoreInt64(&v.tData.dropFrameCount, 5)

	snap := newTelemetrySnapshot()
	v.collectTelemetry(snap)

	if snap.ClientFps != 10 {
		t.Errorf("expected ClientFps=10, got %d", snap.ClientFps)
	}
	if snap.ClientDroppedFrames != 5 {
		t.Errorf("expected ClientDroppedFrames=5, got %d", snap.ClientDroppedFrames)
	}
}

func TestViewer_Channels_CloseOnDisconnect(t *testing.T) {
	v := newViewer()
	close(v.Frames)
	close(v.Telemetry)

	select {
	case _, ok := <-v.Frames:
		if ok {
			t.Error("expected Frames channel to be closed")
		}
	default:
		t.Error("expected closed Frames channel to be readable")
	}

	select {
	case _, ok := <-v.Telemetry:
		if ok {
			t.Error("expected Telemetry channel to be closed")
		}
	default:
		t.Error("expected closed Telemetry channel to be readable")
	}
}

func TestVideoServer_NewServerDefaults(t *testing.T) {
	srv := NewServer()
	if srv.viewers == nil {
		t.Error("expected non-nil viewers map")
	}
	if srv.camera != nil {
		t.Error("expected nil camera initially")
	}
}

func TestVideoServer_GetCamera_NilBeforeSet(t *testing.T) {
	srv := NewServer()
	if srv.getCamera() != nil {
		t.Error("expected nil camera")
	}
}

func TestVideoServer_GetCamera_ReturnsSet(t *testing.T) {
	srv := NewServer()
	srv.camera = NewCamera()
	if srv.getCamera() == nil {
		t.Error("expected non-nil camera after assignment")
	}
}

func TestVideoServer_Broadcast_DropsOldFrame(t *testing.T) {
	srv := NewServer()
	v := newViewer()
	srv.viewers[nil] = v

	old := vision.Frame{Image: []byte("old-frame")}
	new_ := vision.Frame{Image: []byte("new-frame")}

	v.Frames <- old // fill the channel (capacity 1)
	srv.Broadcast(new_)

	select {
	case got := <-v.Frames:
		if string(got.Image) != string(new_.Image) {
			t.Errorf("expected new frame %q, got %q", new_.Image, got.Image)
		}
	default:
		t.Error("expected a frame in the channel")
	}
}

func TestVideoServer_Broadcast_IncrementsFrameCount(t *testing.T) {
	srv := NewServer()
	v := newViewer()
	srv.viewers[nil] = v

	srv.Broadcast(vision.Frame{Image: []byte("frame")})
	if got := atomic.LoadInt64(&v.tData.frameCount); got != 1 {
		t.Errorf("expected frameCount=1, got %d", got)
	}
}

func TestVideoServer_Broadcast_IncrementsDropCount(t *testing.T) {
	srv := NewServer()
	v := newViewer()
	srv.viewers[nil] = v

	v.Frames <- vision.Frame{Image: []byte("fill")} // channel full
	srv.Broadcast(vision.Frame{Image: []byte("frame")})

	if got := atomic.LoadInt64(&v.tData.dropFrameCount); got != 1 {
		t.Errorf("expected dropFrameCount=1, got %d", got)
	}
}

func TestVideoServer_Broadcast_DropAndWriteCounters(t *testing.T) {
	srv := NewServer()
	v := newViewer()
	srv.viewers[nil] = v

	v.Frames <- vision.Frame{Image: []byte("old")} // fill channel
	srv.Broadcast(vision.Frame{Image: []byte("new")})

	if drops := atomic.LoadInt64(&v.tData.dropFrameCount); drops != 1 {
		t.Errorf("expected dropFrameCount=1, got %d", drops)
	}
	if frames := atomic.LoadInt64(&v.tData.frameCount); frames != 1 {
		t.Errorf("expected frameCount=1, got %d", frames)
	}
}

func TestVideoServer_BroadcastTelemetry_NoCameraNoPanic(t *testing.T) {
	srv := NewServer()
	srv.BroadcastTelemetry(false)
	srv.BroadcastTelemetry(true)
}

func TestVideoServer_BroadcastTelemetry_ClearsData(t *testing.T) {
	srv := NewServer()
	cam := NewCamera()
	cam.Set(true, "1.2.3.4")
	atomic.StoreInt64(&cam.TData.frameCount, 50)
	srv.camera = cam

	v := newViewer()
	atomic.StoreInt64(&v.tData.frameCount, 20)
	srv.viewers[nil] = v

	srv.BroadcastTelemetry(true)

	if got := atomic.LoadInt64(&cam.TData.frameCount); got != 0 {
		t.Errorf("expected camera frameCount=0, got %d", got)
	}
	if got := atomic.LoadInt64(&v.tData.frameCount); got != 0 {
		t.Errorf("expected viewer frameCount=0, got %d", got)
	}
}
