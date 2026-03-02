export interface MovementParams {
  speed: number;
  timeout?: number;
  minDistance?: number;
}

export interface RobotState {
  action: string;
  speed: number;
  servo_angle: number;
  distance_right_mm: number;
  distance_left_mm: number;
}

export type Registry = Record<string, string>;

export type Direction = 'w' | 'a' | 's' | 'd';

export interface CameraStatusMessage {
  type: 'camera_status';
  connected: boolean;
}
