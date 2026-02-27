import { useRegistry } from '../hooks/useRegistry';

export function Header() {
  const { data } = useRegistry();
  const esp32Ip = data?.['ESP32'];
  const camIp = data?.['ESP32CAM'];
  const isOnline = Boolean(esp32Ip);

  return (
    <header className="flex justify-between items-center mb-8 bg-gray-800 p-6 rounded-2xl shadow-xl">
      <div>
        <h1 className="text-2xl font-bold text-blue-400">Robot Control System</h1>
        <div className="mt-1 space-y-0.5">
          <p className="text-sm text-gray-400">
            ESP32:{' '}
            <span className={esp32Ip ? 'text-green-400' : 'text-red-400'}>
              {esp32Ip ?? 'offline'}
            </span>
          </p>
          <p className="text-sm text-gray-400">
            ESP32CAM:{' '}
            <span className={camIp ? 'text-green-400' : 'text-red-400'}>
              {camIp ?? 'offline'}
            </span>
          </p>
        </div>
      </div>
      <div className="flex items-center space-x-2">
        <span
          className={`w-3 h-3 rounded-full ${isOnline ? 'bg-green-500' : 'bg-red-500'}`}
        />
        <span className={`text-sm uppercase tracking-wider font-medium ${isOnline ? 'text-green-400' : 'text-red-400'}`}>
          {isOnline ? 'Online' : 'Offline'}
        </span>
      </div>
    </header>
  );
}
