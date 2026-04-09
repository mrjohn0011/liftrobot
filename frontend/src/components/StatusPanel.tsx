import { useRobotState } from '../hooks/useRobotState';
import { robotApi } from '../api/robot';

export function StatusPanel() {
  const state = useRobotState();

  return (
    <div className="bg-gray-800 p-6 rounded-2xl shadow-lg h-full flex flex-col">
      <div className="flex justify-between items-center mb-4">
        <h2 className="text-xl font-semibold text-white">Статус (JSON)</h2>
        <button
          onClick={() => robotApi.getState()}
          title="Обновить статус"
          className="text-gray-400 hover:text-white transition-colors"
        >
          <svg xmlns="http://www.w3.org/2000/svg" className="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
            <path d="M21 2v6h-6"/>
            <path d="M3 12a9 9 0 0 1 15-6.7L21 8"/>
            <path d="M3 22v-6h6"/>
            <path d="M21 12a9 9 0 0 1-15 6.7L3 16"/>
          </svg>
        </button>
      </div>
      <pre className="status-card bg-black p-4 rounded-xl text-green-500 text-xs overflow-auto flex-1 border border-gray-700 min-h-[300px] whitespace-pre-wrap">
        {state ? JSON.stringify(state, null, 2) : 'Ожидание данных...'}
      </pre>
    </div>
  );
}
