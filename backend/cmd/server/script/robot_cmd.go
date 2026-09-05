package script

// RobotCmd is a robot command message sent over WebSocket.
// Angle has no omitempty — 0° is a valid servo position.
// Speed, Timeout, Mm, and MinDistance are zero for commands that don't need them.
type RobotCmd struct {
	Cmd         string `json:"cmd"`
	Angle       int    `json:"angle"`
	Speed       int    `json:"speed,omitempty"`
	Timeout     int    `json:"timeout,omitempty"`
	Mm          int    `json:"mm,omitempty"`
	MinDistance int    `json:"minDistance,omitempty"`
}
