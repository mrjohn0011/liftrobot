import { wsSend } from './ws';
import { RobotCmd } from './types';
import type { MovementParams, RobotConfig } from './types';

export const robotApi = {
  forward:      (p: MovementParams) => wsSend({ cmd: RobotCmd.Forward,      ...p }),
  backward:     (p: MovementParams) => wsSend({ cmd: RobotCmd.Backward,     ...p }),
  right:        (p: MovementParams) => wsSend({ cmd: RobotCmd.Right,        ...p }),
  left:         (p: MovementParams) => wsSend({ cmd: RobotCmd.Left,         ...p }),
  stop:         ()                  => wsSend({ cmd: RobotCmd.Stop }),
  carriageUp:   (mm: number)        => wsSend({ cmd: RobotCmd.CarriageUp,   mm }),
  carriageDown: (mm: number)        => wsSend({ cmd: RobotCmd.CarriageDown, mm }),
  servo:        (angle: number)     => wsSend({ cmd: RobotCmd.Servo,        angle }),
  getState:     ()                  => wsSend({ cmd: RobotCmd.GetState }),
  getConfig:    ()                  => wsSend({ cmd: RobotCmd.GetConfig }),
  saveConfig:   (cfg: RobotConfig)  => wsSend({ cmd: RobotCmd.SaveConfig, ...cfg }),
  findMarker:   (markerId: number)  => wsSend({ cmd: 'script', name: 'find_marker', marker_id: markerId }),
  grab:         (markerId: number)  => wsSend({ cmd: 'script', name: 'grab', marker_id: markerId }),
  deliver:      (markerId: number)  => wsSend({ cmd: 'script', name: 'deliver', marker_id: markerId }),
};
