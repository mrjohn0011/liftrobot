package script

import (
	"context"
	"fmt"
)

// moveCarriage sends a carriage command (carriage_up/carriage_down) for the
// given number of millimeters and waits for the robot to report idle.
func moveCarriage(ctx context.Context, deps ScriptDeps, cmd string, mm int) error {
	if err := deps.SendRobotCmd(RobotCmd{Cmd: cmd, Mm: mm}); err != nil {
		return fmt.Errorf("script: send %s: %w", cmd, err)
	}
	if _, err := deps.WaitRobotStatus(ctx, isIdle); err != nil {
		return fmt.Errorf("script: waiting for idle after %s: %w", cmd, err)
	}
	return nil
}
