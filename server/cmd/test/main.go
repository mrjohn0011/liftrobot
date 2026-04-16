package main

import (
	"log"
	"net/http"
)

func main(){
	server := http.NewServeMux()
	videoServer := NewVideoServer()

	server.HandleFunc("/cam/stream", videoServer.ViewerHandler)
	server.HandleFunc("/cam/ws", videoServer.CameraHandler)

	videoServer.StartTelemetryWorker()

	log.Println("Server is running on :8000")
	http.ListenAndServe(":8000", server)
}