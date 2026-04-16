package main

type TelemetryResponse struct {
	ResponseType  string `json:"type"`
	CameraOnline  bool   `json:"camera_online,omitempty"`
	CameraIp      string `json:"camera_ip,omitempty"`
	CameraFps     int    `json:"camera_fps,omitempty"`
	ClientFps     int    `json:"client_fps,omitempty"`
	ClientDroppedFrames int64    `json:"client_dropped_frames,omitempty"`
}
