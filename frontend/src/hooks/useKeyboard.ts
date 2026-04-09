import { useEffect } from 'react';
import { useOverlay } from '../context/OverlayContext';

export interface KeyboardHandlers {
  onForward?: () => void;
  onBackward?: () => void;
  onLeft?: () => void;
  onRight?: () => void;
  onStop?: () => void;
  onCarriageUp?: () => void;
  onCarriageDown?: () => void;
  onServoLeft?: () => void;
  onServoRight?: () => void;
}

export function useKeyboard(handlers: KeyboardHandlers) {
  const { overlayVisible } = useOverlay();

  useEffect(() => {
    const handleDown = (e: KeyboardEvent) => {
      if (e.repeat) return;
      if (overlayVisible) return;
      switch (e.key.toLowerCase()) {
        case 'w': case 'ц':    handlers.onForward?.();    break;
        case 's': case 'ы':    handlers.onBackward?.();   break;
        case 'a': case 'ф':    handlers.onLeft?.();       break;
        case 'd': case 'в':    handlers.onRight?.();      break;
        case ' ':              e.preventDefault(); handlers.onStop?.(); break;
        case 'arrowup':        e.preventDefault(); handlers.onCarriageUp?.();   break;
        case 'arrowdown':      e.preventDefault(); handlers.onCarriageDown?.(); break;
        case 'arrowleft':      e.preventDefault(); handlers.onServoLeft?.();    break;
        case 'arrowright':     e.preventDefault(); handlers.onServoRight?.();   break;
      }
    };
    window.addEventListener('keydown', handleDown);
    return () => window.removeEventListener('keydown', handleDown);
  }, [handlers, overlayVisible]);
}
