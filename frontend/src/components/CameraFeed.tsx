import { useEffect, useState } from 'react';

const GO2RTC_STREAM_URL = 'http://localhost:1984/stream.html?src=esp32_cam&media=video';

export function CameraFeed() {
  const [cameraIp, setCameraIp] = useState<string | null>(null);

  useEffect(() => {
    fetch('/camera-ip')
      .then((r) => r.json())
      .then((data: { ip: string | null }) => setCameraIp(data.ip))
      .catch(() => { });
  }, []);

  return (
    <div className="bg-gray-800 p-4 rounded-2xl shadow-lg">
      <div className="flex justify-between items-center mb-3">
        <h2 className="text-lg font-semibold text-white">Камера</h2>
        <span className="text-xs text-gray-400 font-mono">
          {cameraIp ?? '—'}
        </span>
      </div>

      <div className="relative w-full aspect-video bg-black rounded-xl overflow-hidden">
        {cameraIp ?
          <iframe
            src={GO2RTC_STREAM_URL}
            allow="autoplay"
            className="w-full h-full border-0"
          /> : (
            <div className="absolute inset-0 flex items-center justify-center">
              <span className="text-gray-500">Камера не подключена</span>
            </div>
          )}
      </div>
    </div>
  );
}
