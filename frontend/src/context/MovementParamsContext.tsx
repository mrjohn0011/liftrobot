import { createContext, useContext, useState, type ReactNode } from 'react';

interface MovementParamsState {
  speed: number;
  timeout: number;
  minDistance: number;
  minDistanceEnabled: boolean;
  setSpeed: (v: number) => void;
  setTimeout: (v: number) => void;
  setMinDistance: (v: number) => void;
  setMinDistanceEnabled: (v: boolean) => void;
}

const MovementParamsContext = createContext<MovementParamsState | null>(null);

export function MovementParamsProvider({ children }: { children: ReactNode }) {
  const [speed, setSpeed] = useState(45);
  const [timeout, setTimeout] = useState(600);
  const [minDistance, setMinDistance] = useState(200);
  const [minDistanceEnabled, setMinDistanceEnabled] = useState(false);

  return (
    <MovementParamsContext.Provider
      value={{
        speed, setSpeed,
        timeout, setTimeout,
        minDistance, setMinDistance,
        minDistanceEnabled, setMinDistanceEnabled,
      }}
    >
      {children}
    </MovementParamsContext.Provider>
  );
}

export function useMovementParams(): MovementParamsState {
  const ctx = useContext(MovementParamsContext);
  if (!ctx) throw new Error('useMovementParams must be inside MovementParamsProvider');
  return ctx;
}
