import { useState } from 'react';
import { useCarriage } from '../hooks/useCarriage';

export function CarriageControl() {
  const [mm, setMm] = useState(10);
  const { up, down } = useCarriage();
  const isPending = up.isPending || down.isPending;

  return (
    <div className="bg-gray-800 p-6 rounded-2xl shadow-lg">
      <h2 className="text-lg font-semibold text-white mb-4">Каретка (мм)</h2>
      <div className="flex space-x-2 mb-4">
        <input
          type="number"
          min={1}
          max={500}
          value={mm}
          onChange={e => setMm(Math.max(1, Number(e.target.value)))}
          className="flex-1 bg-gray-700 rounded-xl px-4 py-2 text-white focus:ring-2 focus:ring-blue-500 outline-none"
        />
      </div>
      <div className="grid grid-cols-2 gap-2">
        <button
          onClick={() => up.mutate(mm)}
          disabled={isPending}
          className="py-2 bg-blue-600 hover:bg-blue-700 disabled:opacity-50 text-white rounded-xl font-medium transition-colors"
        >
          Вверх
        </button>
        <button
          onClick={() => down.mutate(mm)}
          disabled={isPending}
          className="py-2 bg-blue-600 hover:bg-blue-700 disabled:opacity-50 text-white rounded-xl font-medium transition-colors"
        >
          Вниз
        </button>
      </div>
    </div>
  );
}
