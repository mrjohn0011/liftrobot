import { useCallback, useEffect, useRef } from 'react';
import { robotApi } from '../api/robot';
import { ws } from '../api/ws';
import { useMovementParams } from '../context/MovementParamsContext';
import { useRobotBusy } from '../context/RobotStateContext';
import { useToast } from '../context/ToastContext';
import type { Direction, MovementParams } from '../api/types';

const DIRECTION_FN: Record<Direction, (p: MovementParams) => void> = {
  w: robotApi.forward,
  s: robotApi.backward,
  d: robotApi.right,
  a: robotApi.left,
};

export function useMovement() {
  const { showToast } = useToast();
  const params = useMovementParams();
  const busy = useRobotBusy();
  const busyRef = useRef(busy);
  busyRef.current = busy;

  useEffect(() => {
    function onMessage(event: MessageEvent) {
      try {
        const msg = JSON.parse(event.data as string);
        if (msg.type === 'ack' && !msg.ok) {
          showToast(`Ошибка: ${msg.error}`);
        }
      } catch {
        // ignore
      }
    }
    ws.addEventListener('message', onMessage);
    return () => ws.removeEventListener('message', onMessage);
  }, [showToast]);

  const buildParams = (): MovementParams => ({
    speed: params.speed,
    timeout: params.timeout,
    ...(params.minDistanceEnabled ? { minDistance: params.minDistance } : {}),
  });

  const handleMove = useCallback((dir: Direction) => {
    if (busyRef.current) return;
    DIRECTION_FN[dir](buildParams());
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [params]);

  return { handleMove };
}
