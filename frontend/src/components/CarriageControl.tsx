import { useRef, useState } from 'react';
import { useCarriage } from '../hooks/useCarriage';
import { ActionButton, ButtonSize } from './ActionButton';

export function CarriageControl() {
  const [mm, setMm] = useState(10);
  const mmRef = useRef(mm);
  mmRef.current = mm;
  const { up, down } = useCarriage(mmRef);

  return (
    <div className="bg-gray-800 p-6 rounded-2xl shadow-lg">
      <h2 className="text-lg font-semibold text-white mb-4">Каретка (мм)</h2>
      <div className="flex space-x-2 mb-4">
        <input
          type="range"
          step={5}
          min={10}
          max={200}
          value={mm}
          onChange={e => setMm(Number(e.target.value))}
          className="flex-1 accent-blue-500"
        />
        <span className="text-white font-mono text-sm w-12 text-right">{mm}</span>
      </div>
      <div className="grid grid-cols-2 gap-2">
        <ActionButton label="Вверх ↑" onClick={up.mutate} size={ButtonSize.Small} />
        <ActionButton label="Вниз ↓" onClick={down.mutate} size={ButtonSize.Small} />
      </div>
    </div>
  );
}
