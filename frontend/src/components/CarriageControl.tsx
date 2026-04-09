import { useCallback, useState } from 'react';
import { robotApi } from '../api/robot';
import { RobotAction } from '../api/types';
import { useCommand } from '../hooks/useCommand';
import { useKeyboard } from '../hooks/useKeyboard';
import { ActionButton, ButtonSize } from './ActionButton';
import { useRobotBusy, useRobotStateCtx } from '../context/RobotStateContext';

export function CarriageControl() {
  const [mm, setMm] = useState(10);
  const busy = useRobotBusy();
  const send = useCommand();
  const action = useRobotStateCtx()?.action;

  const carriageUp = useCallback(() => send(() => robotApi.carriageUp(mm)), [send, mm]);
  const carriageDown = useCallback(() => send(() => robotApi.carriageDown(mm)), [send, mm]);

  useKeyboard({ onCarriageUp: carriageUp, onCarriageDown: carriageDown });

  return (
    <div className="bg-gray-800 p-6 rounded-2xl shadow-lg">
      <h2 className="text-lg font-semibold text-white mb-4">Каретка (мм)</h2>
      <div className="flex space-x-2 mb-4">
        <input
          type="range"
          step={5}
          min={10}
          max={200}
          value={mm}
          onChange={e => setMm(Number(e.target.value))}
          className="flex-1 accent-blue-500"
        />
        <span className="text-white font-mono text-sm w-12 text-right">{mm}</span>
      </div>
      <div className="grid grid-cols-2 gap-2">
        <ActionButton disabled={busy} label="Вверх ↑" onClick={carriageUp} size={ButtonSize.Small} isActive={action === RobotAction.CarriageUp} />
        <ActionButton disabled={busy} label="Вниз ↓" onClick={carriageDown} size={ButtonSize.Small} isActive={action === RobotAction.CarriageDown} />
      </div>
    </div>
  );
}
