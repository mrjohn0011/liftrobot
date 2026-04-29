package script

// RobotCmd is a robot command message sent over WebSocket.
// Fields are omitted from JSON when zero so the wire format stays minimal.
type RobotCmd struct {
	Cmd     string `json:"cmd"`
	Angle   int    `json:"angle,omitempty"`
	Speed   int    `json:"speed,omitempty"`
	Timeout int    `json:"timeout,omitempty"`
}
