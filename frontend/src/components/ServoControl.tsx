import { useCallback, useState } from 'react';
import { robotApi } from '../api/robot';
import { useCommand } from '../hooks/useCommand';
import { useKeyboard } from '../hooks/useKeyboard';
import { useRobotStateCtx, useRobotBusy } from '../context/RobotStateContext';
import { ActionButton, ButtonSize } from './ActionButton';
import { RobotAction } from '../api/types';

const SERVO_STEP = 30;

export function ServoControl() {
  const [angle, setAngle] = useState(90);
  const send = useCommand();
  const busy = useRobotBusy();
  const state = useRobotStateCtx();
  const currentAngle = state?.servo_angle || 0;

  const sendServo = useCallback((a: number) => send(() => robotApi.servo(a)), [send]);

  const moveBy = useCallback((delta: number) => {
    setAngle(prev => {
      const next = Math.min(180, Math.max(0, prev + delta));
      return next;
    });
    send(() => robotApi.servo(Math.min(180, Math.max(0, angle + delta))));
  }, [send, angle]);

  const servoLeft = useCallback(() => moveBy(-SERVO_STEP), [moveBy]);
  const servoRight = useCallback(() => moveBy(+SERVO_STEP), [moveBy]);

  useKeyboard({ onServoLeft: servoLeft, onServoRight: servoRight });

  return (
    <div className="bg-gray-800 p-6 rounded-2xl shadow-lg">
      <h2 className="text-xl font-semibold text-white mb-4">
        Сервопривод{currentAngle !== undefined ? `: ${currentAngle}°` : ''}
      </h2>
      <div className="space-y-4">
        <div className="flex items-center space-x-3">
          <label className="text-gray-300 text-sm w-16 shrink-0">Угол</label>
          <input
            type="range"
            min={0}
            max={180}
            value={angle}
            onChange={e => setAngle(Number(e.target.value))}
            className="flex-1 accent-blue-500"
          />
          <span className="text-white font-mono text-sm w-12 text-right">{angle}°</span>
        </div>
        <div className="flex gap-2">
          <ActionButton disabled={busy} label="←" onClick={servoLeft} size={ButtonSize.Small} isActive={state?.action === RobotAction.Servo && angle < currentAngle} />
          <ActionButton disabled={busy} label="Установить" onClick={() => angle !== currentAngle && sendServo(angle)} size={ButtonSize.Full} />
          <ActionButton disabled={busy} label="→" onClick={servoRight} size={ButtonSize.Small} isActive={state?.action === RobotAction.Servo && angle > currentAngle} />
        </div>
      </div>
    </div>
  );
}
