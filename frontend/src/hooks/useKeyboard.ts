import { useEffect } from 'react';
import type { Direction } from '../api/types';

const KEY_MAP: Record<string, Direction> = {
  w: 'w', ц: 'w',
  a: 'a', ф: 'a',
  s: 's', ы: 's',
  d: 'd', в: 'd',
};

interface Options {
  onStart: (dir: Direction) => void;
  onStop: (dir: Direction) => void;
}

export function useKeyboard({ onStart, onStop }: Options) {
  useEffect(() => {
    const handleDown = (e: KeyboardEvent) => {
      const dir = KEY_MAP[e.key.toLowerCase()];
      if (dir) onStart(dir);
    };
    const handleUp = (e: KeyboardEvent) => {
      const dir = KEY_MAP[e.key.toLowerCase()];
      if (dir) onStop(dir);
    };
    window.addEventListener('keydown', handleDown);
    window.addEventListener('keyup', handleUp);
    return () => {
      window.removeEventListener('keydown', handleDown);
      window.removeEventListener('keyup', handleUp);
    };
  }, [onStart, onStop]);
}
