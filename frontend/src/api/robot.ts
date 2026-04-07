import { wsSend } from './ws';
import type { MovementParams } from './types';
 
export const robotApi = {
  forward:     (p: MovementParams) => wsSend({ cmd: 'forward' as const,      ...p }),
  backward:    (p: MovementParams) => wsSend({ cmd: 'backward' as const,     ...p }),
  right:       (p: MovementParams) => wsSend({ cmd: 'right' as const,        ...p }),
  left:        (p: MovementParams) => wsSend({ cmd: 'left' as const,         ...p }),
  stop:        ()                  => wsSend({ cmd: 'stop' as const }),
  carriageUp:  (mm: number)        => {
    const payload = { cmd: 'carriage_up' as const, mm };
    return wsSend(payload); 
  },
  carriageDown:(mm: number)        => {
    const payload = { cmd: 'carriage_down' as const, mm };
    return wsSend(payload);
  },
  servo:       (angle: number)     => {
    const payload = { cmd: 'servo' as const, angle };
    return wsSend(payload);
  },
};
