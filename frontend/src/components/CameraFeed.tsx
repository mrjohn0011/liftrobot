import { useEffect, useRef, useState } from 'react';

export function CameraFeed() {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const [connected, setConnected] = useState(false);
  const [camIp, setCamIp] = useState<string | null>(null);

  useEffect(() => {
    const protocol = window.location.protocol === 'https:' ? 'wss' : 'ws';
    const ws = new WebSocket(`${protocol}://${window.location.host}/cam/stream`);
    ws.binaryType = 'blob';
    ws.onclose = () => { setConnected(false); setCamIp(null); };
    ws.onmessage = async (e: MessageEvent<Blob | string>) => {
      if (typeof e.data === 'string') {
        const msg = JSON.parse(e.data);
        if (msg.type === 'cam_status') {
          setConnected(msg.connected);
          setCamIp(msg.ip ?? null);
        }
        return;
      }
      const canvas = canvasRef.current;
      if (!canvas) return;
      const bitmap = await createImageBitmap(e.data);
      canvas.width = bitmap.width;
      canvas.height = bitmap.height;
      canvas.getContext('2d')!.drawImage(bitmap, 0, 0);
      bitmap.close();
    };
    return () => ws.close();
  }, []);

  return (
    <div className="bg-gray-800 p-4 rounded-2xl shadow-lg">
      <div className="flex justify-between items-center mb-3">
        <h2 className="text-lg font-semibold text-white">Камера</h2>
        <div className="flex items-center gap-3">
          <span className={`text-xs font-mono ${connected ? 'text-green-400' : 'text-gray-500'}`}>
            {connected ? 'online' : 'offline'}
          </span>
          {camIp && (
            <button
              onClick={() => window.open(`http://${camIp}`, '_blank')}
              title="Настройки камеры"
              className="text-gray-400 hover:text-white transition-colors leading-none"
            >
              <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <circle cx="12" cy="12" r="3"/>
                <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83-2.83l.06-.06A1.65 1.65 0 0 0 4.68 15a1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 2.83-2.83l.06.06A1.65 1.65 0 0 0 9 4.68a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 2.83l-.06.06A1.65 1.65 0 0 0 19.4 9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"/>
              </svg>
            </button>
          )}
          {connected && (
            <button
              onClick={() => window.open('/cam/view', '_blank')}
              title="Развернуть"
              className="text-gray-400 hover:text-white transition-colors leading-none"
            >
              <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <polyline points="15 3 21 3 21 9"/>
                <polyline points="9 21 3 21 3 15"/>
                <line x1="21" y1="3" x2="14" y2="10"/>
                <line x1="3" y1="21" x2="10" y2="14"/>
              </svg>
            </button>
          )}
        </div>
      </div>

      <div className="relative w-full aspect-video bg-black rounded-xl overflow-hidden">
        <canvas
          ref={canvasRef}
          className="w-full h-full object-contain"
          style={{ display: connected ? 'block' : 'none' }}
        />
        {!connected && (
          <div className="absolute inset-0 flex items-center justify-center">
            <span className="text-gray-500">Камера не подключена</span>
          </div>
        )}
      </div>
    </div>
  );
}
