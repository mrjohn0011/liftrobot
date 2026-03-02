import { useWsConnection } from '../hooks/useWsConnection';

export function Header() {
  const connected = useWsConnection();

  return (
    <header className="flex justify-between items-center mb-8 bg-gray-800 p-6 rounded-2xl shadow-xl">
      <div>
        <h1 className="text-2xl font-bold text-blue-400">Robot Control System</h1>
      </div>
      <div className="flex items-center space-x-2">
        <span
          className={`w-3 h-3 rounded-full ${connected ? 'bg-green-500' : 'bg-red-500'}`}
        />
        <span className={`text-sm uppercase tracking-wider font-medium ${connected ? 'text-green-400' : 'text-red-400'}`}>
          {connected ? 'Online' : 'Offline'}
        </span>
      </div>
    </header>
  );
}
