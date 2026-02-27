import { useCallback, useRef, useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { robotApi } from '../api/robot';
import { useMovementParams } from '../context/MovementParamsContext';
import { useToast } from '../context/ToastContext';
import type { Direction, MovementParams } from '../api/types';

const DIRECTION_FN: Record<Direction, (p: MovementParams) => Promise<unknown>> = {
  w: robotApi.forward,
  s: robotApi.backward,
  d: robotApi.right,
  a: robotApi.left,
};

export function useMovement() {
  const { showToast } = useToast();
  const params = useMovementParams();
  const queryClient = useQueryClient();
  const activeKeysRef = useRef<Set<Direction>>(new Set());
  const [pressedKeys, setPressedKeys] = useState<Set<Direction>>(new Set());

  const robotStopsItself = () => params.timeoutEnabled || params.minDistanceEnabled;

  const buildParams = (): MovementParams => ({
    speed: params.speed,
    ...(params.timeoutEnabled      ? { timeout:      params.timeout }      : {}),
    ...(params.minDistanceEnabled  ? { minDistance:  params.minDistance }  : {}),
  });

  const moveMutation = useMutation({
    mutationFn: ({ dir, p }: { dir: Direction; p: MovementParams }) =>
      DIRECTION_FN[dir](p),
    onError: (err: Error) => showToast(`Ошибка: ${err.message}`),
    onSettled: () => queryClient.invalidateQueries({ queryKey: ['robotState'] }),
  });

  const stopMutation = useMutation({
    mutationFn: robotApi.stop,
    onError: (err: Error) => {
      if (!err.message.includes('Already stopped')) {
        showToast(`Ошибка: ${err.message}`);
      }
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey: ['robotState'] }),
  });

  const handleMoveStart = useCallback((dir: Direction) => {
    if (activeKeysRef.current.has(dir)) return;
    activeKeysRef.current.add(dir);
    setPressedKeys(new Set(activeKeysRef.current));
    moveMutation.mutate({ dir, p: buildParams() });
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [params]);

  const handleMoveStop = useCallback((dir: Direction) => {
    activeKeysRef.current.delete(dir);
    setPressedKeys(new Set(activeKeysRef.current));
    if (!robotStopsItself()) {
      stopMutation.mutate();
    }
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [params]);

  return { handleMoveStart, handleMoveStop, pressedKeys };
}
