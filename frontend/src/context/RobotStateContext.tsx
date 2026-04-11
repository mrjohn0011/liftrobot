import { useEffect, useState } from 'react';
import constate from 'constate';
import { ws } from '../api/ws';
import type { RobotState } from '../api/types';

function useRobotContext() {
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

  const busy = state !== null && state.action !== 'idle';

  return { online, state, busy };
}

export const [RobotContextProvider, useRobotOnline, useRobotStateCtx, useRobotBusy] = constate(
  useRobotContext,
  v => v.online,
  v => v.state,
  v => v.busy,
);
