import { robotApi } from '../../api/robot';
import { useRobotStateCtx, useRobotBusy } from '../../context/RobotStateContext';
import { ActionButton, ButtonColor, ButtonSize } from '../ActionButton';
import { RobotAction } from '../../api/types';
import type { Direction } from '../../api/types';

interface DirectionPadProps {
  onMove: (dir: Direction) => void;
}

export function DirectionPad({ onMove }: DirectionPadProps) {
  const state = useRobotStateCtx();
  const busy = useRobotBusy();
  const action = state?.action;

  return (<div className="flex flex-col items-center">
    <div className="flex flex-col items-center space-y-2 w-fit">
      <ActionButton disabled={busy} label="W" onClick={() => onMove('w')} isActive={action === RobotAction.Forward} />
      <div className="flex space-x-2">
        <ActionButton disabled={busy} label="A" onClick={() => onMove('a')} isActive={action === RobotAction.TurningLeft} />
        <ActionButton disabled={busy} label="S" onClick={() => onMove('s')} isActive={action === RobotAction.Backward} />
        <ActionButton disabled={busy} label="D" onClick={() => onMove('d')} isActive={action === RobotAction.TurningRight} />
      </div>

      <ActionButton
        label="СТОП"
        onClick={robotApi.stop}
        disabled={!busy}
        color={ButtonColor.Red}
        size={ButtonSize.Full}
      />
    </div>
  </div>
  );
}
