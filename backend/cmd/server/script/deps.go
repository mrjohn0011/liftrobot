package script

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/mrjohn0011/liftrobot/cmd/server/broker"
	"github.com/mrjohn0011/liftrobot/cmd/server/dlog"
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
	start := time.Now()
	dlog.Debugf("script.deps", "WaitRobotStatus: subscribed, waiting for match")
	for {
		select {
		case <-ctx.Done():
			dlog.Debugf("script.deps", "WaitRobotStatus: context done after %s: %v", time.Since(start), ctx.Err())
			return nil, ctx.Err()
		case msg, ok := <-ch:
			if !ok {
				dlog.Debugf("script.deps", "WaitRobotStatus: subscriber channel closed after %s", time.Since(start))
				return nil, fmt.Errorf("robot subscriber channel closed")
			}
			if matchFn(msg) {
				dlog.Debugf("script.deps", "WaitRobotStatus: matched after %s", time.Since(start))
				return msg, nil
			}
		}
	}
}

func (d deps) WaitFrame(ctx context.Context) (vision.Frame, error) {
	ch := d.v.SubscribeFrames()
	defer d.v.UnsubscribeFrames(ch)
	start := time.Now()
	select {
	case <-ctx.Done():
		dlog.Debugf("script.deps", "WaitFrame: context done after %s: %v", time.Since(start), ctx.Err())
		return vision.Frame{}, ctx.Err()
	case frame, ok := <-ch:
		if !ok {
			dlog.Debugf("script.deps", "WaitFrame: subscriber channel closed after %s", time.Since(start))
			return vision.Frame{}, fmt.Errorf("frame subscriber channel closed")
		}
		dlog.Debugf("script.deps", "WaitFrame: received frame after %s (%d markers)", time.Since(start), len(frame.Markers))
		return frame, nil
	}
}
