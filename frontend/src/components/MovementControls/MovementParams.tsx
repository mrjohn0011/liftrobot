import { useMovementParams } from '../../context/MovementParamsContext';

export function MovementParams() {
  const {
    speed, setSpeed,
    timeout, setTimeout,
    minDistance, setMinDistance,
    minDistanceEnabled, setMinDistanceEnabled,
  } = useMovementParams();

  return (
    <div className="space-y-3 mb-6">
      <div className="flex items-center space-x-3">
        <label className="text-gray-300 text-sm w-20 shrink-0">Скорость</label>
        <input
          type="range"
          min={0}
          max={100}
          value={speed}
          onChange={e => setSpeed(Number(e.target.value))}
          className="flex-1 accent-blue-500"
        />
        <span className="text-white font-mono text-sm w-10 text-right">{speed}%</span>
      </div>

      <div className="flex items-center space-x-3">
        <label className="text-gray-300 text-sm w-20 shrink-0">Таймаут</label>
        <input
          type="range"
          min={100}
          max={2000}
          step={100}
          value={timeout}
          onChange={e => setTimeout(Number(e.target.value))}
          className="flex-1 accent-blue-500"
        />
        <span className="text-white font-mono text-sm w-14 text-right">{timeout / 1000} c</span>
      </div>

      <div className="flex items-center space-x-3 flex-1 mr-4">
        <label className="text-gray-300 text-sm w-20 shrink-0">Мин. дист.</label>
        <input
          type="range"
          min={20}
          max={500}
          step={10}
          value={minDistance}
          disabled={!minDistanceEnabled}
          onChange={e => setMinDistance(Number(e.target.value))}
          className="flex-1 accent-blue-500 disabled:opacity-40"
        />
        <label className="relative inline-flex items-center cursor-pointer shrink-0">
          <input
            type="checkbox"
            className="sr-only peer"
            checked={minDistanceEnabled}
            onChange={e => setMinDistanceEnabled(e.target.checked)}
          />
          <div className="w-11 h-6 bg-gray-600 rounded-full peer peer-checked:after:translate-x-full peer-checked:bg-blue-600 after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:rounded-full after:h-5 after:w-5 after:transition-all" />
        </label>
        <span className={`font-mono text-sm w-14 text-right ${minDistanceEnabled ? 'text-white' : 'text-gray-500'}`}>
          {minDistance} мм
        </span>
      </div>

    </div>
  );
}
