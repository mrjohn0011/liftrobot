import { useEffect, useState } from 'react';
import { ws } from '../api/ws';

export function useWsConnection() {
  const [robotOnline, setRobotOnline] = useState(false);

  useEffect(() => {
    function onMessage(event: MessageEvent) {
      try {
        const msg = JSON.parse(event.data as string);
        if (msg.type === 'robot_status') {
          setRobotOnline(msg.connected as boolean);
        }
      } catch {
        // ignore
      }
    }
    ws.addEventListener('message', onMessage);
    return () => ws.removeEventListener('message', onMessage);
  }, []);

  return robotOnline;
}
