import { useEffect } from 'react';
import type { Direction } from '../api/types';

const KEY_MAP: Record<string, Direction> = {
  w: 'w', ц: 'w',
  a: 'a', ф: 'a',
  s: 's', ы: 's',
  d: 'd', в: 'd',
};

interface Options {
  onMove: (dir: Direction) => void;
  onEmergencyStop: () => void;
}

export function useKeyboard({ onMove, onEmergencyStop }: Options) {
  useEffect(() => {
    const handleDown = (e: KeyboardEvent) => {
      if (e.repeat) return;
      if (e.key === ' ') { e.preventDefault(); onEmergencyStop(); return; }
      const dir = KEY_MAP[e.key.toLowerCase()];
      if (dir) onMove(dir);
    };
    window.addEventListener('keydown', handleDown);
    return () => window.removeEventListener('keydown', handleDown);
  }, [onMove, onEmergencyStop]);
}
