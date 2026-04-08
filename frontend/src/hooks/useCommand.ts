import { useCallback } from 'react';
import { useRobotBusy } from '../context/RobotStateContext';

export function useCommand() {
  const busy = useRobotBusy();
  return useCallback((fn: () => void) => {
    if (!busy) fn();
  }, [busy]);
}
