import cn from 'classnames';
import { useRobotOnline } from '../../context/RobotStateContext';
import { useEffect } from 'react';
import { useOverlay } from '../../context/OverlayContext';

export const ButtonSize = {
  Small: 'small',
  Large: 'large',
  Full: 'full',
} as const;
export type ButtonSize = (typeof ButtonSize)[keyof typeof ButtonSize];

export const ButtonColor = {
  Gray: 'gray',
  Red: 'red',
  Blue: 'blue',
} as const;
export type ButtonColor = (typeof ButtonColor)[keyof typeof ButtonColor];

interface ActionButtonProps {
  label: string;
  type?: 'button' | 'submit' | 'reset';
  keys?: Set<string>;
  onClick?: () => void;
  size?: ButtonSize;
  disabled?: boolean;
  color?: ButtonColor;
  isActive?: boolean;
}

const SIZE_CLASSES: Record<ButtonSize, string> = {
  [ButtonSize.Small]: 'py-2 px-3 text-base',
  [ButtonSize.Large]: 'w-16 h-16 text-xl',
  [ButtonSize.Full]: 'w-full py-2 text-base',
};

const IDLE_CLASSES: Record<ButtonColor, string> = {
  [ButtonColor.Gray]: 'bg-gray-700 hover:bg-gray-600 text-gray-200',
  [ButtonColor.Red]: 'bg-red-700 hover:bg-red-600 text-white',
  [ButtonColor.Blue]: 'bg-blue-700 hover:bg-blue-600 text-white',
};

const ACTIVE_CLASSES: Record<ButtonColor, string> = {
  [ButtonColor.Gray]: 'bg-blue-500 hover:bg-blue-400 text-white scale-95',
  [ButtonColor.Red]: 'bg-red-500 hover:bg-red-400 text-white scale-95',
  [ButtonColor.Blue]: 'bg-blue-500 hover:bg-blue-400 text-white scale-95',
};

const BASE = 'font-bold shadow-lg select-none transition-all rounded-xl';
const DISABLED = 'opacity-40 pointer-events-none';

const ActionButton: React.FC<ActionButtonProps> = ({
  label,
  onClick,
  keys,
  type = 'button',
  size = ButtonSize.Large,
  disabled = false,
  color = ButtonColor.Gray,
  isActive = false,
}) => {
  const isConnected = useRobotOnline();
  const { overlayVisible } = useOverlay();
  const shouldDisable = disabled || !isConnected;

  useEffect(() => {
    function onKeyDown(event: KeyboardEvent) {
      if (!keys || overlayVisible || !onClick) return;

      if (keys.has(event.key.toLowerCase())) {
        event.preventDefault();
        if (!shouldDisable && !event.repeat) {
          onClick();
        }
      }
    }
    if (keys && keys.size > 0) {
      window.addEventListener('keydown', onKeyDown);
    }
    return () => {
      if (keys && keys.size > 0) {
        window.removeEventListener('keydown', onKeyDown);
      }
    }
  }, [keys, onClick, shouldDisable, overlayVisible]);

  return (
    <button
      type={type}
      disabled={shouldDisable}
      className={cn(
        BASE,
        SIZE_CLASSES[size],
        isActive ? ACTIVE_CLASSES[color] : IDLE_CLASSES[color],
        { [DISABLED]: shouldDisable },
      )}
      onClick={onClick}
    >
      {label}
    </button>
  );
}

ActionButton.displayName = 'ActionButton';
export default ActionButton;