import { useEffect, useState } from 'react';
import { ws } from '../api/ws';
import type { RobotState } from '../api/types';

export function useRobotState() {
  const [state, setState] = useState<RobotState | null>(null);

  useEffect(() => {
    function onMessage(event: MessageEvent) {
      try {
        const msg = JSON.parse(event.data as string);
        if (msg.type === 'state') {
          setState(msg as RobotState);
        }
      } catch {
        // ignore malformed messages
      }
    }
    ws.addEventListener('message', onMessage);
    return () => ws.removeEventListener('message', onMessage);
  }, []);

  return state;
}
