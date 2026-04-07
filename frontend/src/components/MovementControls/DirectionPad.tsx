import { robotApi } from '../../api/robot';
import { useRobotStateCtx } from '../../context/RobotStateContext';
import { ActionButton } from '../ActionButton';
import type { Direction } from '../../api/types';

interface DirectionPadProps {
  onMove: (dir: Direction) => void;
}

const ACTION_TO_DIR: Record<string, Direction> = {
  forward:  'w',
  backward: 's',
  right:    'd',
  left:     'a',
};

export function DirectionPad({ onMove }: DirectionPadProps) {
  const state = useRobotStateCtx();
  const activeDir = state ? ACTION_TO_DIR[state.action] : undefined;

  return (
    <div className="flex flex-col items-center space-y-2">
      <ActionButton label="W" onClick={() => onMove('w')} isActive={activeDir === 'w'} />
      <div className="flex space-x-2">
        <ActionButton label="A" onClick={() => onMove('a')} isActive={activeDir === 'a'} />
        <ActionButton
          label={<><span>СТОП</span><span className="block text-xs opacity-75">␣</span></>}
          onClick={robotApi.stop}
          invertBusy
          danger
          className="w-16 h-16 text-sm flex flex-col items-center justify-center leading-tight"
        />
        <ActionButton label="D" onClick={() => onMove('d')} isActive={activeDir === 'd'} />
      </div>
      <ActionButton label="S" onClick={() => onMove('s')} isActive={activeDir === 's'} />
    </div>
  );
}
