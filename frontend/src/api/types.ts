// Commands sent frontend → robot (mirrors dispatchCommand in web_server.h)
export const RobotCmd = {
  Forward:      'forward',
  Backward:     'backward',
  Right:        'right',
  Left:         'left',
  Stop:         'stop',
  CarriageUp:   'carriage_up',
  CarriageDown: 'carriage_down',
  Servo:        'servo',
  GetState:     'get_state',
  SaveConfig:   'save_config',
} as const;
export type RobotCmd = typeof RobotCmd[keyof typeof RobotCmd];

// Robot actions reported in state pushes (mirrors RobotAction enum + actionToString in robot_state.h)
export const RobotAction = {
  Idle:            'idle',
  Forward:         'forward',
  Backward:        'backward',
  TurningRight:    'turning_right',
  TurningLeft:     'turning_left',
  CarriageUp:      'carriage_up',
  CarriageDown:    'carriage_down',
  CarriageBackoff: 'carriage_backoff',
  Servo:           'servo',
} as const;
export type RobotAction = typeof RobotAction[keyof typeof RobotAction];

export interface MovementParams {
  speed: number;
  timeout?: number;
  minDistance?: number;
}

export interface RobotState {
  action: RobotAction;
  speed: number;
  servo_angle: number;
  distance_right_mm: number;
  distance_left_mm: number;
}

export interface ScriptState {
  script: string | null;
}

export interface CameraTelemetry {
  camera_online: boolean;
  camera_ip: string | null;
  camera_fps: number;
  client_fps: number;
  client_dropped_frames: number;
}

export interface RobotConfig {
  ssid: string;
  pass: string;
  gh_token: string;
  gh_url: string;
  srv_domain: string;
}