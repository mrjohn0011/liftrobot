import { useEffect, useState } from 'react';
import { ws } from '../api/ws';

export function useCameraStatus(): boolean {
  const [cameraOnline, setCameraOnline] = useState(false);

  useEffect(() => {
    function onMessage(event: MessageEvent) {
      try {
        const msg = JSON.parse(event.data as string);
        if (msg.type === 'camera_status') {
          setCameraOnline(msg.connected as boolean);
        }
      } catch {
        // ignore malformed messages
      }
    }
    ws.addEventListener('message', onMessage);
    return () => ws.removeEventListener('message', onMessage);
  }, []);

  return cameraOnline;
}
