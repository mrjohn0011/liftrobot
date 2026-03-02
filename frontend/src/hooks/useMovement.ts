import { useCallback, useEffect, useRef, useState } from 'react';
import { robotApi } from '../api/robot';
import { ws } from '../api/ws';
import { useMovementParams } from '../context/MovementParamsContext';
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
  const activeKeysRef = useRef<Set<Direction>>(new Set());
  const [pressedKeys, setPressedKeys] = useState<Set<Direction>>(new Set());

  // Listen for ack errors from robot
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

  const robotStopsItself = () => params.timeoutEnabled || params.minDistanceEnabled;

  const buildParams = (): MovementParams => ({
    speed: params.speed,
    ...(params.timeoutEnabled     ? { timeout:     params.timeout }     : {}),
    ...(params.minDistanceEnabled ? { minDistance: params.minDistance } : {}),
  });

  const handleMoveStart = useCallback((dir: Direction) => {
    if (activeKeysRef.current.has(dir)) return;
    activeKeysRef.current.add(dir);
    setPressedKeys(new Set(activeKeysRef.current));
    DIRECTION_FN[dir](buildParams());
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [params]);

  const handleMoveStop = useCallback((dir: Direction) => {
    activeKeysRef.current.delete(dir);
    setPressedKeys(new Set(activeKeysRef.current));
    if (!robotStopsItself()) {
      robotApi.stop();
    }
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [params]);

  return { handleMoveStart, handleMoveStop, pressedKeys };
}
