package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/mrjohn0011/liftrobot/cmd/server/broker"
	"github.com/mrjohn0011/liftrobot/cmd/server/dlog"
	"github.com/mrjohn0011/liftrobot/cmd/server/script"
	"github.com/mrjohn0011/liftrobot/cmd/server/video"
)

func main() {
	addr := flag.String("addr", ":8000", "listen address")
	frontendDir := flag.String("frontend", envOr("FRONTEND_DIR", "../frontend"), "path to frontend dir")
	flag.Parse()

	if err := dlog.Init(); err != nil {
		log.Fatal(err)
	}

	distDir := filepath.Join(*frontendDir, "dist")
	assetsDir := filepath.Join(distDir, "assets")

	mux := http.NewServeMux()

	videoServer := video.NewServer()
	mux.HandleFunc("/cam/stream", videoServer.ViewerHandler)
	mux.HandleFunc("/cam/ws", videoServer.CameraHandler)
	videoServer.StartTelemetryWorker()

	robotBroker := broker.NewRobotBroker()
	scriptRunner := script.NewRunner(robotBroker, videoServer)
	robotBroker.SetCommandRouter(buildCommandRouter(scriptRunner))
	mux.HandleFunc("/robot", robotBroker.RobotHandler)
	mux.HandleFunc("/ui", robotBroker.UIHandler)

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"ok":true}`))
	})

	if _, err := os.Stat(assetsDir); err == nil {
		mux.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir(assetsDir))))
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(distDir, "index.html"))
	})

	log.Printf("Listening on %s, frontend: %s", *addr, distDir)
	if err := http.ListenAndServe(*addr, mux); err != nil {
		log.Fatal(err)
	}
}

// buildCommandRouter returns a CommandRouter that intercepts "script" and "stop"
// commands before they reach the robot, forwarding everything else.
func buildCommandRouter(runner *script.Runner) broker.CommandRouter {
	return func(msg []byte) (handled bool) {
		var envelope struct {
			Cmd string `json:"cmd"`
		}
		if err := json.Unmarshal(msg, &envelope); err != nil {
			return false
		}
		switch envelope.Cmd {
		case "script":
			if err := runner.Dispatch(msg); err != nil {
				log.Printf("script dispatch error: %v", err)
			}
			return true
		case "stop":
			runner.StopAll()
			return false // also forward "stop" to the robot
		}
		return false
	}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
