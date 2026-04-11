import { useEffect, useRef, useState } from 'react';
import Panel from './common/Panel';
import Heading from './common/Heading';
import StatusButton from './common/StatusButton';
import IconButton from './common/IconButton';
import { SettingsIcon } from '../icons/SettingsIcon';
import cn from 'classnames';

export interface ArucoMarker {
  id: number;
  distance_mm: number;
  offset_x_mm: number;
  yaw_deg: number;
  corners: [number, number][];
}

function drawMarkerOverlay(ctx: CanvasRenderingContext2D, markers: ArucoMarker[]) {
  for (const m of markers) {
    const c = m.corners;

    // Bounding box
    ctx.beginPath();
    ctx.moveTo(c[0][0], c[0][1]);
    for (let i = 1; i < 4; i++) ctx.lineTo(c[i][0], c[i][1]);
    ctx.closePath();
    ctx.strokeStyle = '#00ff88';
    ctx.lineWidth = 2;
    ctx.stroke();

    // ID label above the marker
    const cx = (c[0][0] + c[1][0] + c[2][0] + c[3][0]) / 4;
    const top = Math.min(...c.map(p => p[1]));
    ctx.font = 'bold 12px monospace';
    ctx.textAlign = 'center';
    ctx.fillStyle = 'rgba(0,0,0,0.6)';
    const label = `ID:${m.id}`;
    const w = ctx.measureText(label).width + 8;
    ctx.fillRect(cx - w / 2, top - 18, w, 16);
    ctx.fillStyle = '#00ff88';
    ctx.fillText(label, cx, top - 5);
  }
}

interface Props {
  onMarkers?: (markers: ArucoMarker[]) => void;
}

export function CameraFeed({ onMarkers }: Props) {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const [connected, setConnected] = useState(false);
  const [camIp, setCamIp] = useState<string | null>(null);
  const markersRef = useRef<ArucoMarker[]>([]);
  const markerSeenAtRef = useRef<Map<number, number>>(new Map());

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
        } else if (msg.type === 'aruco_data') {
          const incoming: ArucoMarker[] = msg.markers ?? [];
          // Merge with existing: update known markers, keep unseen ones for up to 500ms
          const now = Date.now();
          const incomingById = new Map(incoming.map(m => [m.id, m]));
          // Update timestamps for seen markers
          incoming.forEach(m => markerSeenAtRef.current.set(m.id, now));
          // Drop markers not seen for >500ms
          for (const [id, ts] of markerSeenAtRef.current) {
            if (now - ts > 500) markerSeenAtRef.current.delete(id);
          }
          // Build deduplicated list: incoming data for active IDs
          const active = [...markerSeenAtRef.current.keys()];
          markersRef.current = active
            .map(id => incomingById.get(id) ?? markersRef.current.find(m => m.id === id)!)
            .filter(Boolean);
          onMarkers?.(markersRef.current);
        }
        return;
      }

      const canvas = canvasRef.current;
      if (!canvas) return;
      const bitmap = await createImageBitmap(e.data);
      canvas.width = bitmap.width;
      canvas.height = bitmap.height;
      const ctx = canvas.getContext('2d')!;
      ctx.drawImage(bitmap, 0, 0);
      bitmap.close();
      drawMarkerOverlay(ctx, markersRef.current);
    };

    return () => ws.close();
  }, []);

  return (
    <Panel className="flex-col gap-4 pb-6">
      <Heading level={2}>
        Камера
        <div className="flex gap-2 items-center ml-auto">
          <StatusButton size='small' isOnline={connected} />
          <IconButton
            onClick={() => window.open(`http://${camIp}`, '_blank')}
            title="Настройки камеры"
            icon={SettingsIcon}
            className="w-4 h-4"
            disabled={!connected || !camIp}
          />
        </div>
      </Heading>

      <Panel bgClassName="bg-black" className="self-center overflow-hidden w-full xl:w-[320px] relative">
        <canvas
          ref={canvasRef}
          className={cn({
            'block': connected,
            'hidden': !connected,
          }, "w-full h-auto max-w-[320px] mx-auto aspect-32/24")}
        />
        {!connected && (
          <div className="flex h-[240px] flex-1">
            <span className="text-gray-500 m-auto">Камера не подключена</span>
          </div>
        )}
      </Panel>
    </Panel>
  );
}
