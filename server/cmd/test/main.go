package main

import (
	"fmt"
	"net/http"
)

func main() {
	server := http.NewServeMux()
	videoServer := NewVideoServer()

	server.HandleFunc("/cam/stream", videoServer.ViewerHandler)
	server.HandleFunc("/cam/ws", videoServer.CameraHandler)

	videoServer.StartTelemetryWorker()

	fmt.Println("Server is running on :8000")
	if err := http.ListenAndServe(":8000", server); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}
