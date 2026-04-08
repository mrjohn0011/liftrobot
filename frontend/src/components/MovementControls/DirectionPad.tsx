import { robotApi } from '../../api/robot';
import { useRobotStateCtx, useRobotBusy } from '../../context/RobotStateContext';
import { ActionButton, ButtonColor, ButtonSize } from '../ActionButton';
import type { Direction } from '../../api/types';

interface DirectionPadProps {
  onMove: (dir: Direction) => void;
}

const ACTION_TO_DIR: Record<string, Direction> = {
  forward: 'w',
  backward: 's',
  right: 'd',
  left: 'a',
};

export function DirectionPad({ onMove }: DirectionPadProps) {
  const state = useRobotStateCtx();
  const busy = useRobotBusy();
  const activeDir = state ? ACTION_TO_DIR[state.action] : undefined;

  return (<div className="flex flex-col items-center">
    <div className="flex flex-col items-center space-y-2 w-fit">
      <ActionButton label="W" onClick={() => onMove('w')} isActive={activeDir === 'w'} />
      <div className="flex space-x-2">
        <ActionButton label="A" onClick={() => onMove('a')} isActive={activeDir === 'a'} />
        <ActionButton label="S" onClick={() => onMove('s')} isActive={activeDir === 's'} />
        <ActionButton label="D" onClick={() => onMove('d')} isActive={activeDir === 'd'} />
      </div>

      <ActionButton
        label="СТОП ␣"
        onClick={robotApi.stop}
        disabled={!busy}
        color={ButtonColor.Red}
        size={ButtonSize.Full}
      />
    </div>
  </div>
  );
}
