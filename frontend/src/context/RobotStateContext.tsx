import { createContext, useContext, type ReactNode } from 'react';
import { useRobotState } from '../hooks/useRobotState';
import type { RobotState } from '../api/types';

interface RobotStateContextValue {
  state: RobotState | null;
  busy: boolean;
}

const RobotStateContext = createContext<RobotStateContextValue | null>(null);

export function RobotStateProvider({ children }: { children: ReactNode }) {
  const state = useRobotState();
  const busy = state !== null && state.action !== 'idle';

  return (
    <RobotStateContext.Provider value={{ state, busy }}>
      {children}
    </RobotStateContext.Provider>
  );
}

export function useRobotBusy(): boolean {
  const ctx = useContext(RobotStateContext);
  return ctx?.busy ?? false;
}

export function useRobotStateCtx(): RobotState | null {
  const ctx = useContext(RobotStateContext);
  return ctx?.state ?? null;
}
