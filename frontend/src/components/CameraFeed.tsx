import { useCameraStatus } from '../hooks/useCameraStatus';

export function CameraFeed() {
  const cameraOnline = useCameraStatus();

  return (
    <div className="bg-gray-800 p-4 rounded-2xl shadow-lg">
      <div className="flex justify-between items-center mb-3">
        <h2 className="text-lg font-semibold text-white">Camera</h2>
        <div className="flex items-center space-x-2">
          <span
            className={`w-2.5 h-2.5 rounded-full ${
              cameraOnline ? 'bg-green-500' : 'bg-red-500'
            }`}
          />
          <span
            className={`text-xs uppercase tracking-wider font-medium ${
              cameraOnline ? 'text-green-400' : 'text-red-400'
            }`}
          >
            {cameraOnline ? 'Live' : 'Offline'}
          </span>
        </div>
      </div>

      <div className="relative w-full aspect-video bg-black rounded-xl overflow-hidden">
        {cameraOnline ? (
          <img
            src="/stream"
            alt="Robot camera feed"
            className="w-full h-full object-contain"
          />
        ) : (
          <div className="absolute inset-0 flex flex-col items-center justify-center text-gray-500">
            <svg
              xmlns="http://www.w3.org/2000/svg"
              className="w-12 h-12 mb-3 text-gray-600"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
              strokeWidth={1.5}
            >
              <path
                strokeLinecap="round"
                strokeLinejoin="round"
                d="M15.75 10.5l4.72-4.72a.75.75 0 011.28.53v11.38a.75.75 0 01-1.28.53l-4.72-4.72M4.5 18.75h9a2.25 2.25 0 002.25-2.25v-9A2.25 2.25 0 0013.5 5.25h-9A2.25 2.25 0 002.25 7.5v9a2.25 2.25 0 002.25 2.25z"
              />
            </svg>
            <p className="text-sm font-medium">Camera offline</p>
          </div>
        )}
      </div>
    </div>
  );
}
