import { useState } from 'react';
import constate from 'constate';

function useMovementParamsState() {
  const [speed, setSpeed] = useState(45);
  const [timeout, setTimeout] = useState(600);
  const [minDistance, setMinDistance] = useState(200);
  const [minDistanceEnabled, setMinDistanceEnabled] = useState(false);

  return { speed, setSpeed, timeout, setTimeout, minDistance, setMinDistance, minDistanceEnabled, setMinDistanceEnabled };
}

export const [MovementParamsProvider, useMovementParams] = constate(useMovementParamsState);
