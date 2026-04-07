import { useEffect } from 'react';

type ArrowKey = 'ArrowUp' | 'ArrowDown' | 'ArrowLeft' | 'ArrowRight';

export type ArrowHandlers = Partial<Record<ArrowKey, () => void>>;

export function useArrowKeys(handlers: ArrowHandlers) {
  useEffect(() => {
    const handleKey = (e: KeyboardEvent) => {
      const handler = handlers[e.key as ArrowKey];
      if (handler) {
        e.preventDefault();
        handler();
      }
    };
    window.addEventListener('keydown', handleKey);
    return () => window.removeEventListener('keydown', handleKey);
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);
}
