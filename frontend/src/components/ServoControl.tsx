import { useRef, useState } from 'react';
import { useServo } from '../hooks/useServo';
import { ActionButton } from './ActionButton';

export function ServoControl() {
  const [angle, setAngle] = useState(90);
  const angleRef = useRef(angle);
  angleRef.current = angle;
  const servo = useServo(angleRef, setAngle);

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
        <div className="flex gap-2">
          <ActionButton label="←" onClick={() => servo.moveBy(-30)} className="py-2 px-3 text-base" />
          <ActionButton label="Установить" onClick={() => servo.mutate(angle)} className="flex-1 py-2 text-base" />
          <ActionButton label="→" onClick={() => servo.moveBy(+30)} className="py-2 px-3 text-base" />
        </div>
      </div>
    </div>
  );
}
