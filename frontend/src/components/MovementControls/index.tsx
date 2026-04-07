import { robotApi } from '../../api/robot';
import { useRobotStateCtx } from '../../context/RobotStateContext';
import { useMovement } from '../../hooks/useMovement';
import { useKeyboard } from '../../hooks/useKeyboard';
import { MovementParams } from './MovementParams';
import { DirectionPad } from './DirectionPad';

const ACTION_LABELS: Record<string, string> = {
  forward:       'вперёд',
  backward:      'назад',
  right:         'вправо',
  left:          'влево',
  carriage_up:   'каретка вверх',
  carriage_down: 'каретка вниз',
  servo:         'сервопривод',
};

export function MovementControls() {
  const { handleMove } = useMovement();
  const state = useRobotStateCtx();
  const action = state?.action;
  const busy = action && action !== 'idle';

  useKeyboard({ onMove: handleMove, onEmergencyStop: robotApi.stop });

  return (
    <div className="bg-gray-800 p-6 rounded-2xl shadow-lg">
      <h2 className="text-xl font-semibold text-white mb-4">Управление движением</h2>
      <MovementParams />
      <DirectionPad onMove={handleMove} />
      <div className={`mt-3 text-center text-sm transition-opacity duration-200 ${busy ? 'text-yellow-400 opacity-100' : 'opacity-0'}`}>
        {busy ? `Робот выполняет команду: ${ACTION_LABELS[action!] ?? action}` : '　'}
      </div>
    </div>
  );
}
