import { apiGet, apiPost } from './client';
import type { MovementParams, Registry, RobotState } from './types';

export const robotApi = {
  state: () => apiGet<RobotState>('/robot/state'),
  registry: () => apiGet<Registry>('/registry'),

  forward:  (p: MovementParams) => apiPost('/robot/forward',  p),
  backward: (p: MovementParams) => apiPost('/robot/backward', p),
  right:    (p: MovementParams) => apiPost('/robot/right',    p),
  left:     (p: MovementParams) => apiPost('/robot/left',     p),
  stop:     ()                  => apiPost('/robot/stop'),

  carriageUp:   (mm: number) => apiPost('/robot/carriage/up',   { mm }),
  carriageDown: (mm: number) => apiPost('/robot/carriage/down', { mm }),
  servo:        (angle: number) => apiPost('/robot/servo',      { angle }),
};
