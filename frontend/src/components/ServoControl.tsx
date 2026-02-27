import { useState } from 'react';
import { useServo } from '../hooks/useServo';

export function ServoControl() {
  const [angle, setAngle] = useState(90);
  const servo = useServo();

  return (
    <div className="bg-gray-800 p-6 rounded-2xl shadow-lg">
      <h2 className="text-xl font-semibold text-white mb-4">Сервопривод</h2>
      <div className="space-y-4">
        <div className="flex items-center space-x-3">
          <label className="text-gray-300 text-sm w-16 shrink-0">Угол</label>
          <input
            type="range"
            min={0}
            max={180}
            value={angle}
            onChange={e => setAngle(Number(e.target.value))}
            className="flex-1 accent-blue-500"
          />
          <span className="text-white font-mono text-sm w-12 text-right">{angle}°</span>
        </div>
        <button
          onClick={() => servo.mutate(angle)}
          disabled={servo.isPending}
          className="w-full py-2 bg-blue-600 hover:bg-blue-700 disabled:opacity-50 text-white rounded-xl font-medium transition-colors"
        >
          Установить
        </button>
      </div>
    </div>
  );
}
