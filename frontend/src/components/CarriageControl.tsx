import { useState } from 'react';
import { robotApi } from '../api/robot';
import { RobotAction } from '../api/types';
import ActionButton, { ButtonSize } from './common/ActionButton';
import { useRobotBusy, useRobotStateCtx } from '../context/RobotStateContext';
import Panel from './common/Panel';
import Heading from './common/Heading';
import Slider from './common/Slider';

const CarriageControl: React.FC = () => {
  const [mm, setMm] = useState(10);
  const busy = useRobotBusy();
  const action = useRobotStateCtx()?.action;

  return (
    <Panel className="flex-col gap-4 flex-1">
      <Heading level={2}>Каретка</Heading>
      <Slider
        min={10}
        max={200}
        step={5}
        value={mm}
        onChange={setMm}
        disabled={busy}
        postfixFormat={v => `${v} мм`}
      />

      <div className="flex flex-row gap-2">
        <ActionButton disabled={busy} keys={new Set(['arrowup'])} label="Вверх ↑" onClick={() => robotApi.carriageUp(mm)} size={ButtonSize.Full} isActive={action === RobotAction.CarriageUp} />
        <ActionButton disabled={busy} keys={new Set(['arrowdown'])} label="Вниз ↓" onClick={() => robotApi.carriageDown(mm)} size={ButtonSize.Full} isActive={action === RobotAction.CarriageDown} />
      </div>
    </Panel>
  );
}

CarriageControl.displayName = 'CarriageControl';
export default CarriageControl;
