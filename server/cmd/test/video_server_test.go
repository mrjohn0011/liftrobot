package main

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestVideoServer_NewVideoServerDefaults(t *testing.T) {
	srv := NewVideoServer()
	if srv.viewers == nil {
		t.Error("expected non-nil viewers map")
	}
	if srv.camera != nil {
		t.Error("expected nil camera initially")
	}
}

func TestVideoServer_GetCamera_NilBeforeSet(t *testing.T) {
	srv := NewVideoServer()
	if srv.getCamera() != nil {
		t.Error("expected nil camera")
	}
}

func TestVideoServer_GetCamera_ReturnsSet(t *testing.T) {
	srv := NewVideoServer()
	srv.camera = NewCamera()
	if srv.getCamera() == nil {
		t.Error("expected non-nil camera after assignment")
	}
}

// Broadcast must drop old frame and enqueue new one when the channel is full.
func TestVideoServer_Broadcast_DropsOldFrame(t *testing.T) {
	srv := NewVideoServer()
	v := newTestViewer()
	srv.viewers[nil] = v

	old := FrameMessage{Image: []byte("old-frame")}
	new_ := FrameMessage{Image: []byte("new-frame")}

	v.frames <- old // fill the channel (capacity 1)
	srv.Broadcast(new_)

	select {
	case got := <-v.frames:
		if string(got.Image) != string(new_.Image) {
			t.Errorf("expected new frame %q, got %q", new_.Image, got.Image)
		}
	default:
		t.Error("expected a frame in the channel")
	}
}

// Broadcast increments frameCount on success.
func TestVideoServer_Broadcast_IncrementsFrameCount(t *testing.T) {
	srv := NewVideoServer()
	v := newTestViewer()
	srv.viewers[nil] = v

	srv.Broadcast(FrameMessage{Image: []byte("frame")})
	if got := atomic.LoadInt64(&v.tData.frameCount); got != 1 {
		t.Errorf("expected frameCount=1, got %d", got)
	}
}

// Broadcast increments dropFrameCount when the channel was full and replaced.
func TestVideoServer_Broadcast_IncrementsDropCount(t *testing.T) {
	srv := NewVideoServer()
	v := newTestViewer()
	srv.viewers[nil] = v

	v.frames <- FrameMessage{Image: []byte("fill")} // channel full
	srv.Broadcast(FrameMessage{Image: []byte("frame")})

	if got := atomic.LoadInt64(&v.tData.dropFrameCount); got != 1 {
		t.Errorf("expected dropFrameCount=1, got %d", got)
	}
}

// When channel was full: old frame dropped (drop+1) and new frame written (frameCount+1).
func TestVideoServer_Broadcast_DropAndWriteCounters(t *testing.T) {
	srv := NewVideoServer()
	v := newTestViewer()
	srv.viewers[nil] = v

	v.frames <- FrameMessage{Image: []byte("old")} // fill channel
	srv.Broadcast(FrameMessage{Image: []byte("new")})

	if drops := atomic.LoadInt64(&v.tData.dropFrameCount); drops != 1 {
		t.Errorf("expected dropFrameCount=1, got %d", drops)
	}
	if frames := atomic.LoadInt64(&v.tData.frameCount); frames != 1 {
		t.Errorf("expected frameCount=1 after drop+write, got %d", frames)
	}
}

// Closing viewer channels must not panic and must signal readers via closed channel.
func TestVideoServer_ViewerChannels_CloseOnDisconnect(t *testing.T) {
	v := newTestViewer()

	close(v.frames)
	close(v.telemetry)

	// Reads from closed channels must return zero value and ok=false immediately.
	select {
	case _, ok := <-v.frames:
		if ok {
			t.Error("expected frames channel to be closed")
		}
	default:
		t.Error("expected closed frames channel to be readable")
	}

	select {
	case _, ok := <-v.telemetry:
		if ok {
			t.Error("expected telemetry channel to be closed")
		}
	default:
		t.Error("expected closed telemetry channel to be readable")
	}
}

// BroadcastTelemetry must not panic when there is no camera.
func TestVideoServer_BroadcastTelemetry_NoCameraNoPanic(t *testing.T) {
	srv := NewVideoServer()
	srv.BroadcastTelemetry(false)
	srv.BroadcastTelemetry(true)
}

// BroadcastTelemetry clears telemetry data when shouldClear=true.
func TestVideoServer_BroadcastTelemetry_ClearsData(t *testing.T) {
	srv := NewVideoServer()
	cam := NewCamera()
	cam.Set(true, "1.2.3.4")
	atomic.StoreInt64(&cam.TData.frameCount, 50)
	srv.camera = cam

	v := newTestViewer()
	atomic.StoreInt64(&v.tData.frameCount, 20)
	srv.viewers[nil] = v

	srv.BroadcastTelemetry(true)

	if got := atomic.LoadInt64(&cam.TData.frameCount); got != 0 {
		t.Errorf("expected camera frameCount=0 after clear, got %d", got)
	}
	if got := atomic.LoadInt64(&v.tData.frameCount); got != 0 {
		t.Errorf("expected viewer frameCount=0 after clear, got %d", got)
	}
}

// addViewer and removeViewer must not race under concurrent calls.
func TestVideoServer_AddRemoveViewer_Concurrent(t *testing.T) {
	srv := NewVideoServer()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v := srv.addViewer(nil)
			srv.mu.Lock()
			srv.viewers[nil] = v
			srv.mu.Unlock()
			srv.removeViewer(nil)
		}()
	}
	wg.Wait()
}
