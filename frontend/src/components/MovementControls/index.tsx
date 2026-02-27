import { useMovement } from '../../hooks/useMovement';
import { useKeyboard } from '../../hooks/useKeyboard';
import { MovementParams } from './MovementParams';
import { DirectionPad } from './DirectionPad';

export function MovementControls() {
  const { handleMoveStart, handleMoveStop, pressedKeys } = useMovement();

  useKeyboard({ onStart: handleMoveStart, onStop: handleMoveStop });

  return (
    <div className="bg-gray-800 p-6 rounded-2xl shadow-lg">
      <h2 className="text-xl font-semibold text-white mb-4">Управление движением</h2>
      <MovementParams />
      <DirectionPad
        pressedKeys={pressedKeys}
        onMoveStart={handleMoveStart}
        onMoveStop={handleMoveStop}
      />
    </div>
  );
}
