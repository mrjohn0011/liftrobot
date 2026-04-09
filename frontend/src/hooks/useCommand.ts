import { useCallback } from 'react';
import { useRobotBusy } from '../context/RobotStateContext';

export function useCommand(customCondition?: boolean) {
  const busy = useRobotBusy();
  const canRun = customCondition ?? !busy;
  return useCallback((fn: () => void) => {
    if (canRun) fn();
  }, [canRun]);
}
