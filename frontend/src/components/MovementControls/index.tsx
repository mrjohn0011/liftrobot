import { robotApi } from '../../api/robot';
import { RobotAction } from '../../api/types';
import { useMovementParams } from '../../context/MovementParamsContext';
import { useRobotStateCtx } from '../../context/RobotStateContext';
import { useCommand } from '../../hooks/useCommand';
import { useKeyboard } from '../../hooks/useKeyboard';
import { MovementParams } from './MovementParams';
import { DirectionPad } from './DirectionPad';
import type { Direction } from '../../api/types';

const ACTION_LABELS: Record<RobotAction, string> = {
  [RobotAction.Idle]: 'ожидает команду',
  [RobotAction.Forward]: 'едет вперед',
  [RobotAction.Backward]: 'едет назад',
  [RobotAction.TurningRight]: 'поворачивает направо',
  [RobotAction.TurningLeft]: 'поворачивает налево',
  [RobotAction.CarriageUp]: 'поднимает каретку',
  [RobotAction.CarriageDown]: 'опускает каретку',
  [RobotAction.CarriageBackoff]: 'достиг концевика и отводит каретку',
  [RobotAction.Servo]: 'двигает сервопривод',
};

export function MovementControls() {
  const send = useCommand();
  const params = useMovementParams();
  const state = useRobotStateCtx();
  const action = state?.action;
  const busy = action && action !== RobotAction.Idle;
  const stop = useCommand(busy);

  const p = {
    speed: params.speed,
    timeout: params.timeout,
    ...(params.minDistanceEnabled ? { minDistance: params.minDistance } : {})
  }

  const DIRECTION_HANDLERS: Record<Direction, () => void> = {
    w: () => send(() => robotApi.forward(p)),
    s: () => send(() => robotApi.backward(p)),
    d: () => send(() => robotApi.right(p)),
    a: () => send(() => robotApi.left(p)),
    space: () => stop(() => robotApi.stop())
  };

  const handleMove = (dir: Direction) => DIRECTION_HANDLERS[dir]();

  useKeyboard({
    onForward: DIRECTION_HANDLERS.w,
    onBackward: DIRECTION_HANDLERS.s,
    onLeft: DIRECTION_HANDLERS.a,
    onRight: DIRECTION_HANDLERS.d,
    onStop: DIRECTION_HANDLERS.space,
  });

  return (
    <div className="bg-gray-800 p-6 rounded-2xl h-full shadow-lg">
      <h2 className="text-xl font-semibold text-white mb-4">Управление движением</h2>
      <MovementParams />
      <DirectionPad onMove={handleMove} />
      <div className={`mt-3 text-center text-sm transition-opacity duration-200 ${busy ? 'text-yellow-400 opacity-100' : 'opacity-0'}`}>
        {busy ? `Робот ${ACTION_LABELS[action!] ?? action}` : '\u3000'}
      </div>
    </div>
  );
}
