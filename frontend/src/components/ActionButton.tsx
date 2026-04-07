import { useRobotBusy } from '../context/RobotStateContext';

const BASE = 'font-bold shadow-lg select-none transition-all rounded-xl';
const IDLE = 'bg-gray-700 hover:bg-gray-600 text-gray-200';
const ACTIVE = 'bg-blue-500 text-white scale-95';
const ACTIVE_RED = 'bg-red-500 text-white scale-95';
const DISABLED = 'bg-gray-700 text-gray-500 opacity-40 cursor-not-allowed';

interface ActionButtonProps {
  label: React.ReactNode;
  onClick: () => void;
  isActive?: boolean;
  /** Invert busy-disable: button is disabled when robot is NOT busy (e.g. Stop button). */
  invertBusy?: boolean;
  /** Use red active color instead of blue (e.g. Stop button). */
  danger?: boolean;
  className?: string;
}

export function ActionButton({ label, onClick, isActive, invertBusy, danger, className = 'w-16 h-16 text-xl' }: ActionButtonProps) {
  const busy = useRobotBusy();
  const disabled = invertBusy ? !busy : busy;

  return (
    <button
      disabled={disabled}
      className={`${BASE} ${className} ${
        disabled
          ? DISABLED + (invertBusy && !busy ? ' bg-gray-700' : danger && busy ? ' bg-red-700 opacity-40' : '')
          : isActive
            ? danger ? ACTIVE_RED : ACTIVE
            : danger
              ? 'bg-red-700 hover:bg-red-600 text-white'
              : IDLE
      }`}
      onClick={onClick}
    >
      {label}
    </button>
  );
}
