import { useRobotState } from '../hooks/useRobotState';

export function StatusPanel() {
  const query = useRobotState();

  return (
    <div className="bg-gray-800 p-6 rounded-2xl shadow-lg h-full flex flex-col">
      <div className="flex justify-between items-center mb-4">
        <h2 className="text-xl font-semibold text-white">Статус (JSON)</h2>
        <button
          onClick={() => query.refetch()}
          className="p-2 hover:bg-gray-700 rounded-full text-blue-400 transition-colors"
          title="Обновить"
        >
          <svg
            xmlns="http://www.w3.org/2000/svg"
            className={`w-5 h-5 ${query.isFetching ? 'animate-spin' : ''}`}
            fill="none"
            viewBox="0 0 24 24"
            stroke="currentColor"
          >
            <path
              strokeLinecap="round"
              strokeLinejoin="round"
              strokeWidth={2}
              d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"
            />
          </svg>
        </button>
      </div>
      <pre className="status-card bg-black p-4 rounded-xl text-green-500 text-xs overflow-auto flex-1 border border-gray-700 min-h-[300px] whitespace-pre-wrap">
        {query.isLoading && 'Загрузка...'}
        {query.isError && `Ошибка: ${(query.error as Error).message}`}
        {query.data && JSON.stringify(query.data, null, 2)}
      </pre>
    </div>
  );
}
