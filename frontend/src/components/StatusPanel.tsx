import { useRobotState } from '../hooks/useRobotState';

export function StatusPanel() {
  const state = useRobotState();

  return (
    <div className="bg-gray-800 p-6 rounded-2xl shadow-lg h-full flex flex-col">
      <div className="flex justify-between items-center mb-4">
        <h2 className="text-xl font-semibold text-white">Статус (JSON)</h2>
      </div>
      <pre className="status-card bg-black p-4 rounded-xl text-green-500 text-xs overflow-auto flex-1 border border-gray-700 min-h-[300px] whitespace-pre-wrap">
        {state ? JSON.stringify(state, null, 2) : 'Ожидание данных...'}
      </pre>
    </div>
  );
}
