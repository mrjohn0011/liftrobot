import { wsSend } from './ws';
import type { MovementParams } from './types';

export const robotApi = {
  forward:     (p: MovementParams) => wsSend({ cmd: 'forward',      ...p }),
  backward:    (p: MovementParams) => wsSend({ cmd: 'backward',     ...p }),
  right:       (p: MovementParams) => wsSend({ cmd: 'right',        ...p }),
  left:        (p: MovementParams) => wsSend({ cmd: 'left',         ...p }),
  stop:        ()                  => wsSend({ cmd: 'stop' }),
  carriageUp:  (mm: number)        => wsSend({ cmd: 'carriage_up',   mm }),
  carriageDown:(mm: number)        => wsSend({ cmd: 'carriage_down', mm }),
  servo:       (angle: number)     => wsSend({ cmd: 'servo', angle }),
};
