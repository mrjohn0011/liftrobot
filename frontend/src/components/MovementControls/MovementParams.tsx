import { useMovementParams } from '../../context/MovementParamsContext';

function ToggleRow({
  id,
  label,
  enabled,
  onToggle,
  value,
  onChange,
  unit,
  min,
  max,
  step,
}: {
  id: string;
  label: string;
  enabled: boolean;
  onToggle: (v: boolean) => void;
  value: number;
  onChange: (v: number) => void;
  unit: string;
  min: number;
  max: number;
  step: number;
}) {
  return (
    <div className="flex items-center justify-between p-3 bg-gray-700 rounded-xl">
      <div>
        <label htmlFor={id} className="block text-sm font-medium text-white">
          {label}
        </label>
        <input
          id={id}
          type="number"
          value={value}
          min={min}
          max={max}
          step={step}
          disabled={!enabled}
          onChange={e => onChange(Number(e.target.value))}
          className={`bg-transparent focus:outline-none w-24 text-sm ${
            enabled ? 'text-white' : 'text-gray-400'
          }`}
        />
        <span className={`text-xs ml-1 ${enabled ? 'text-gray-300' : 'text-gray-500'}`}>{unit}</span>
      </div>
      {/* Toggle switch */}
      <label className="relative inline-flex items-center cursor-pointer">
        <input
          type="checkbox"
          className="sr-only peer"
          checked={enabled}
          onChange={e => onToggle(e.target.checked)}
        />
        <div className="w-11 h-6 bg-gray-600 rounded-full peer peer-checked:after:translate-x-full peer-checked:bg-blue-600 after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:rounded-full after:h-5 after:w-5 after:transition-all" />
      </label>
    </div>
  );
}

export function MovementParams() {
  const {
    speed, setSpeed,
    timeout, setTimeout,
    timeoutEnabled, setTimeoutEnabled,
    minDistance, setMinDistance,
    minDistanceEnabled, setMinDistanceEnabled,
  } = useMovementParams();

  return (
    <div className="space-y-3 mb-6">
      {/* Speed */}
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

      <ToggleRow
        id="timeout-input"
        label="Таймаут (мс)"
        enabled={timeoutEnabled}
        onToggle={setTimeoutEnabled}
        value={timeout}
        onChange={setTimeout}
        unit=""
        min={100}
        max={10000}
        step={100}
      />

      <ToggleRow
        id="mindist-input"
        label="Мин. дист (мм)"
        enabled={minDistanceEnabled}
        onToggle={setMinDistanceEnabled}
        value={minDistance}
        onChange={setMinDistance}
        unit=""
        min={50}
        max={2000}
        step={50}
      />
    </div>
  );
}
