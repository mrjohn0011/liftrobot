// Package dlog provides a toggleable debug logger for tracing marker
// detection and script execution during field testing. It is separate from
// the standard log package, which remains used for always-on operational
// messages (connect/disconnect, script outcome).
package dlog

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sync"
	"time"
)

// flushInterval bounds how long a debug line can sit unwritten. The writer
// is buffered so a busy frame loop doesn't turn into one write() syscall per
// log line; this matters even on tmpfs (default log location, see Init) since
// it's still the RPi's CPU doing the syscalls, and matters a lot if
// ROBOT_DEBUG_LOG_FILE is ever pointed at the microSD-backed filesystem.
const flushInterval = 1 * time.Second

var (
	enabled = os.Getenv("ROBOT_DEBUG") == "1"
	mu      sync.Mutex
	file    *os.File
	buf     *bufio.Writer
)

// Init opens the debug log file if ROBOT_DEBUG is set and starts the
// periodic flush loop. The file path comes from ROBOT_DEBUG_LOG_FILE,
// defaulting to /dev/shm/robot-debug.log (tmpfs, RAM-backed) so routine
// debug logging never wears the microSD card; point ROBOT_DEBUG_LOG_FILE at
// a real path only when you deliberately want a persistent copy. It is a
// no-op if ROBOT_DEBUG is not set.
func Init() error {
	if !enabled {
		return nil
	}

	path := os.Getenv("ROBOT_DEBUG_LOG_FILE")
	if path == "" {
		path = "/dev/shm/robot-debug.log"
	}

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("dlog: open %s: %w", path, err)
	}

	mu.Lock()
	file = f
	buf = bufio.NewWriter(f)
	mu.Unlock()

	go flushLoop()

	log.Printf("dlog: debug logging enabled, writing to %s", path)
	return nil
}

func flushLoop() {
	ticker := time.NewTicker(flushInterval)
	defer ticker.Stop()
	for range ticker.C {
		mu.Lock()
		if buf != nil {
			buf.Flush()
		}
		mu.Unlock()
	}
}

// Debugf writes a debug line tagged with the calling function/goroutine name
// if debug logging is enabled, otherwise it is a no-op.
func Debugf(tag, format string, args ...any) {
	if !enabled {
		return
	}

	ts := time.Now().Format("2006-01-02 15:04:05.000")
	msg := fmt.Sprintf(format, args...)

	mu.Lock()
	if buf != nil {
		fmt.Fprintf(buf, "%s [%s] %s\n", ts, tag, msg)
	}
	mu.Unlock()
}
