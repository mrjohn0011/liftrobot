package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

func main() {
	addr := flag.String("addr", ":8000", "listen address")
	frontendDir := flag.String("frontend", envOr("FRONTEND_DIR", "../frontend"), "path to frontend dir")
	flag.Parse()

	distDir := filepath.Join(*frontendDir, "dist")
	assetsDir := filepath.Join(distDir, "assets")

	mux := http.NewServeMux()

	videoServer := NewVideoServer()
	mux.HandleFunc("/cam/stream", videoServer.ViewerHandler)
	mux.HandleFunc("/cam/ws", videoServer.CameraHandler)
	videoServer.StartTelemetryWorker()

	robotBroker := NewRobotBroker()
	scriptRunner := NewScriptRunner(robotBroker, videoServer)
	robotBroker.SetScriptRunner(scriptRunner)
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

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
