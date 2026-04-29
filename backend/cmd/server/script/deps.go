package script

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mrjohn0011/liftrobot/cmd/server/broker"
	"github.com/mrjohn0011/liftrobot/cmd/server/video"
	"github.com/mrjohn0011/liftrobot/cmd/server/vision"
)

type deps struct {
	b *broker.RobotBroker
	v *video.Server
}


func (d deps) IsRobotOnline() bool  { return d.b.IsRobotConnected() }
func (d deps) IsCameraOnline() bool { return d.v.IsCameraConnected() }

func (d deps) SendRobotCmd(cmd RobotCmd) error {
	msg, err := json.Marshal(cmd)
	if err != nil {
		return fmt.Errorf("marshal robot cmd: %w", err)
	}
	d.b.SendToRobot(msg)
	return nil
}

func (d deps) WaitRobotStatus(ctx context.Context, matchFn func([]byte) bool) ([]byte, error) {
	ch := d.b.SubscribeRobot()
	defer d.b.UnsubscribeRobot(ch)
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case msg, ok := <-ch:
			if !ok {
				return nil, fmt.Errorf("robot subscriber channel closed")
			}
			if matchFn(msg) {
				return msg, nil
			}
		}
	}
}

func (d deps) WaitFrame(ctx context.Context) (vision.Frame, error) {
	ch := d.v.SubscribeFrames()
	defer d.v.UnsubscribeFrames(ch)
	select {
	case <-ctx.Done():
		return vision.Frame{}, ctx.Err()
	case frame, ok := <-ch:
		if !ok {
			return vision.Frame{}, fmt.Errorf("frame subscriber channel closed")
		}
		return frame, nil
	}
}
