import { useCallback, useState } from 'react';
import { robotApi } from '../api/robot';
import { useRobotStateCtx, useRobotBusy } from '../context/RobotStateContext';
import ActionButton, { ButtonSize } from './common/ActionButton';
import { RobotAction } from '../api/types';
import Panel from './common/Panel';
import Heading from './common/Heading';
import Slider from './common/Slider';

const SERVO_STEP = 30;

const ServoControl: React.FC = () => {
  const [angle, setAngle] = useState(90);
  const busy = useRobotBusy();
  const state = useRobotStateCtx();
  const currentAngle = state?.servo_angle || 0;

  const setServo = useCallback((newAngle: number) => {
    if (newAngle < 0 && currentAngle > 0) newAngle = 0;
    if (newAngle > 180 && currentAngle < 180) newAngle = 180;
    if (newAngle <= 0 && currentAngle === 0 || newAngle >= 180 && currentAngle === 180) return;
    robotApi.servo(newAngle);
  }, [angle, currentAngle]);

  return (
    <Panel className="flex-col gap-4 flex-1">
      <Heading level={2}>
        Сервопривод: {`${currentAngle}°`}
      </Heading>

      <Slider
        min={0}
        max={180}
        value={angle}
        onChange={setAngle}
        prefix='Угол'
        postfixFormat={a => `${a}°`}
      />

      <div className="flex flex-row gap-2">
        <ActionButton disabled={busy} keys={new Set(['arrowleft'])} label="←" onClick={() => setServo(currentAngle - SERVO_STEP)} size={ButtonSize.Small} />
        <ActionButton disabled={busy} label="Установить" onClick={() => setServo(angle)} isActive={state?.action === RobotAction.Servo} size={ButtonSize.Full} />
        <ActionButton disabled={busy} keys={new Set(['arrowright'])} label="→" onClick={() => setServo(currentAngle + SERVO_STEP)} size={ButtonSize.Small} />
      </div>
    </Panel>
  );
}

ServoControl.displayName = 'ServoControl';
export default ServoControl;
