import { useEffect, useState } from 'react';
import { ws } from '../api/ws';
import type { RobotState } from '../api/types';

type RobotConnection = {
  online: boolean;
  state: RobotState | null;
};

export function useRobot(): RobotConnection {
  const [online, setOnline] = useState(false);
  const [state, setState] = useState<RobotState | null>(null);

  useEffect(() => {
    function onMessage(event: MessageEvent) {
      try {
        const msg = JSON.parse(event.data as string);
        if (msg.type === 'robot_status') {
          setOnline(msg.connected as boolean);
        } else if (msg.type === 'state') {
          setState(msg as RobotState);
        }
      } catch {
        // ignore malformed messages
      }
    }
    ws.addEventListener('message', onMessage);
    return () => ws.removeEventListener('message', onMessage);
  }, []);

  return { online, state };
}
