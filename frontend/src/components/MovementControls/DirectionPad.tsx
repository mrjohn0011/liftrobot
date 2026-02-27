import type { Direction } from '../../api/types';

interface DirectionPadProps {
  pressedKeys: Set<Direction>;
  onMoveStart: (dir: Direction) => void;
  onMoveStop: (dir: Direction) => void;
}

interface DirButtonProps {
  dir: Direction;
  label: string;
  pressedKeys: Set<Direction>;
  onMoveStart: (dir: Direction) => void;
  onMoveStop: (dir: Direction) => void;
}

function DirButton({ dir, label, pressedKeys, onMoveStart, onMoveStop }: DirButtonProps) {
  const isActive = pressedKeys.has(dir);
  return (
    <button
      className={`control-btn w-16 h-16 rounded-xl font-bold text-xl shadow-lg select-none ${
        isActive
          ? 'bg-blue-500 text-white scale-95'
          : 'bg-gray-700 hover:bg-gray-600 text-gray-200'
      }`}
      onMouseDown={() => onMoveStart(dir)}
      onMouseUp={() => onMoveStop(dir)}
      onMouseLeave={() => { if (isActive) onMoveStop(dir); }}
      onTouchStart={e => { e.preventDefault(); onMoveStart(dir); }}
      onTouchEnd={() => onMoveStop(dir)}
    >
      {label}
    </button>
  );
}

export function DirectionPad({ pressedKeys, onMoveStart, onMoveStop }: DirectionPadProps) {
  return (
    <div className="flex flex-col items-center space-y-2">
      <DirButton dir="w" label="W" pressedKeys={pressedKeys} onMoveStart={onMoveStart} onMoveStop={onMoveStop} />
      <div className="flex space-x-2">
        <DirButton dir="a" label="A" pressedKeys={pressedKeys} onMoveStart={onMoveStart} onMoveStop={onMoveStop} />
        <DirButton dir="s" label="S" pressedKeys={pressedKeys} onMoveStart={onMoveStart} onMoveStop={onMoveStop} />
        <DirButton dir="d" label="D" pressedKeys={pressedKeys} onMoveStart={onMoveStart} onMoveStop={onMoveStop} />
      </div>
    </div>
  );
}
